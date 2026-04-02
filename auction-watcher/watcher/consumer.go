package watcher

import (
	"encoding/json"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

var Auctions = make(map[string]Auction)

func StartReadModelListener(conn *amqp091.Connection) {
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}

	q, _ := ch.QueueDeclare(
		"auction.read",
		true, false, false, false, nil,
	)

	msgs, _ := ch.Consume(
		q.Name, "", true, false, false, false, nil,
	)

	go func() {
		for msg := range msgs {
			var a Auction
			if err := json.Unmarshal(msg.Body, &a); err != nil {
				log.Println("failed to parse auction:", err)
				continue
			}
			Auctions[a.ID] = a
			log.Println("get auctions")
		}
	}()
}
