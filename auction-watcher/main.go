package main

import (
	"auction-watcher/watcher"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rabbitmq/amqp091-go"
	"log"
	"net/http"
	"time"
)

func connectRabbitMQ() *amqp091.Connection {
	var conn *amqp091.Connection
	var err error

	for i := 0; i < 10; i++ {
		conn, err = amqp091.Dial("amqp://guest:guest@rabbitmq:5672/")
		if err == nil {
			log.Println("Successfully connected to RabbitMQ")
			return conn
		}
		log.Println("RabbitMQ not ready, retrying in 4s:", err)
		time.Sleep(4 * time.Second)
	}
	log.Fatal("Failed to connect to RabbitMQ after retries:", err)
	return nil
}

var monitoredAuctions = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "watched_auctions_total",
		Help: "Total number of auctions monitored.",
	})

func main() {
	prometheus.MustRegister(monitoredAuctions)
	conn := connectRabbitMQ()

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("📊 Metrics available at http://localhost:2113/metrics")
		if err := http.ListenAndServe(":2113", nil); err != nil {
			log.Fatalf("failed to start metrics server: %v", err)
		}
	}()

	watcher.StartReadModelListener(conn)
	sender := watcher.NewCommandSender(conn)

	watcher.StartAuctionMonitor(func(id string) {
		monitoredAuctions.Inc()
		err := sender.SendCloseCommand(id)
		if err != nil {
			log.Println("failed to send close command:", err)
		}
	})

	select {}
}
