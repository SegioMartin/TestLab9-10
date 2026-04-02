package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rabbitmq/amqp091-go"
	echoSwagger "github.com/swaggo/echo-swagger"
	"log"
	"net/http"
	"os"
	"os/signal"
	_ "product-service/docs"
	"product-service/internal/handler"
	"product-service/internal/projector"
	"product-service/internal/repository"
	"product-service/internal/service"
	"product-service/pkg/broker"
	"product-service/pkg/cache"
	"product-service/pkg/database"
	"syscall"
	"time"
)

var (
	httpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "route"},
	)
)

var httpErrors = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "http_errors_total",
		Help: "Total number of HTTP errors.",
	},
	[]string{"method", "route", "status"},
)

func init() {
	prometheus.MustRegister(httpRequests, httpErrors)
}

func connectRabbitMQ() *amqp091.Connection {
	var conn *amqp091.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp091.Dial("amqp://guest:guest@rabbitmq:5672/")
		if err == nil {
			log.Println("✅ Successfully connected to RabbitMQ")
			return conn
		}
		log.Println("⏳ RabbitMQ not ready, retrying in 4s:", err)
		time.Sleep(4 * time.Second)
	}
	log.Fatal("❌ Failed to connect to RabbitMQ after retries:", err)
	return nil
}

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("ошибка подключения к БД: %v", err)
	}
	cache.InitRedisClient()

	conn := connectRabbitMQ()

	queryRepo := repository.NewQueryRepository(db)
	queryService := service.NewQueryService(queryRepo)
	queryHandler := handler.NewQueryHandler(queryService)

	eventRepo := repository.NewEventRepository(db)
	auctionProjector := projector.NewAuctionProjector(db)
	auctionService := service.NewAuctionService(eventRepo, auctionProjector, queryService)
	auctionHandler := handler.NewCommandHandler(auctionService)

	go broker.StartConsumer(conn, auctionService)

	go func() {
		for {
			auctions, err := queryService.GetAllAuctions()
			if err != nil {
				log.Println("failed to fetch auctions:", err)
				continue
			}
			if err := broker.PublishAuctions(conn, auctions); err != nil {
				log.Println("failed to publish auctions:", err)
			}
			time.Sleep(time.Minute)
			log.Println("send a message about auctions")
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("📊 Prometheus metrics available at http://localhost:2112/metrics")
		if err := http.ListenAndServe(":2112", nil); err != nil {
			log.Fatalf("❌ failed to start metrics server: %v", err)
		}
	}()

	e := echo.New()
	e.Use(middleware.CORS())

	// Middleware для подсчета HTTP запросов
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			err := next(c)

			method := c.Request().Method
			route := c.Path()
			status := c.Response().Status

			httpRequests.WithLabelValues(method, route).Inc()

			if status >= 400 {
				httpErrors.WithLabelValues(method, route, http.StatusText(status)).Inc()
			}

			return err
		}
	})

	// Роуты для работы с сервисами
	e.POST("/create-auction", auctionHandler.CreateAuction)
	e.POST("/place-bid/:id", auctionHandler.PlaceBid)
	e.POST("/close-auction", auctionHandler.CloseAuction)
	e.GET("/auctions/:id", queryHandler.GetAuctionByID)
	e.GET("/auctions", queryHandler.GetAllAuctions)
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	log.Println("Сервер запущен на http://localhost:8084")
	go func() {
		if err := e.Start(":8084"); err != nil {
			log.Fatalf("ошибка запуска сервера: %v", err)
		}
	}()

	<-stop
	log.Println("shutting down product-service")
}
