package main

import (
	_ "analytics-service/docs"
	"analytics-service/internal"
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	echoSwagger "github.com/swaggo/echo-swagger"
	"os"
	"time"
)

// @title Analytics Service API
// @version 1.0
// @description This is a simple analytics service API.
// @host localhost:8086
// @BasePath /
var (
	httpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests.",
		},
		[]string{"method", "route"},
	)

	httpErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_errors_total",
			Help: "Total number of HTTP errors.",
		},
		[]string{"method", "route", "status"},
	)

	httpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "route"},
	)
)

func init() {
	prometheus.MustRegister(httpRequests, httpErrors, httpDuration)
}

func main() {
	e := echo.New()

	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			duration := time.Since(start).Seconds()
			method := c.Request().Method
			route := c.Path()
			status := c.Response().Status

			httpRequests.WithLabelValues(method, route).Inc()
			httpDuration.WithLabelValues(method, route).Observe(duration)

			if status >= 500 {
				httpErrors.WithLabelValues(method, route, fmt.Sprintf("%d", status)).Inc()
			}

			return err
		}
	})

	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	// Swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	productServiceURL := os.Getenv("PRODUCT_SERVICE_URL")
	svc := internal.NewAuctionService(productServiceURL)
	h := internal.NewAuctionHandler(svc)

	e.GET("/analyze", h.Analyze)

	e.Logger.Fatal(e.Start(":8086"))
}
