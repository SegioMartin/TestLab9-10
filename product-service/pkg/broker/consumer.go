package broker

import (
	"encoding/json"
	"github.com/rabbitmq/amqp091-go"
	"log"
	"product-service/internal/command"
	"product-service/internal/service"
)

func StartConsumer(conn *amqp091.Connection, svc *service.AuctionService) {
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	// Объявляем exchange (если еще не существует)
	err = ch.ExchangeDeclare(
		"exchange1", // имя
		"direct",    // тип
		true,        // durable
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	// Объявляем очередь
	q, err := ch.QueueDeclare(
		"auction.close",
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Привязываем очередь к exchange
	err = ch.QueueBind(
		q.Name,          // имя очереди
		"auction.close", // routing key
		"exchange1",     // exchange
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to bind queue: %v", err)
	}

	// Подписываемся на очередь
	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		for d := range msgs {
			var cmd command.CloseAuctionCommand
			if err := json.Unmarshal(d.Body, &cmd); err != nil {
				log.Println("failed to unmarshal command:", err)
				continue
			}
			log.Println("get close message from watcher-service")
			if err := svc.HandleCloseAuction(cmd); err != nil {
				log.Println("failed to close auction:", err)
			}
		}
	}()
}
