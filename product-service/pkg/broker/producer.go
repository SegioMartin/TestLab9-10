package broker

import (
	"encoding/json"
	"github.com/rabbitmq/amqp091-go"
	"log"
	"product-service/internal/model"
)

func PublishAuctions(conn *amqp091.Connection, auctions []model.Auction) error {
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("auction.read", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = ch.ExchangeDeclare(
		"exchange2",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return err
	}

	err = ch.QueueBind(
		q.Name,
		q.Name,
		"exchange2",
		false,
		nil,
	)
	if err != nil {
		return err
	}

	for _, auction := range auctions {
		body, err := json.Marshal(auction)
		if err != nil {
			log.Println("failed to marshal auction:", err)
			continue
		}

		err = ch.Publish("exchange2", q.Name, false, false, amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
		if err != nil {
			log.Println("failed to publish auction:", err)
		}
	}

	return nil
}
