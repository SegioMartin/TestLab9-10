package watcher

import (
	"encoding/json"
	"github.com/rabbitmq/amqp091-go"
	"log"
)

type CommandSender struct {
	channel *amqp091.Channel
}

func NewCommandSender(conn *amqp091.Connection) *CommandSender {
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal("failed to open channel:", err)
	}
	return &CommandSender{channel: ch}
}

func (s *CommandSender) SendCloseCommand(auctionID string) error {
	cmd := CloseAuctionCommand{AuctionID: auctionID}
	body, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	err = s.channel.ExchangeDeclare(
		"exchange1",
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

	return s.channel.Publish("exchange1", "auction.close", false, false, amqp091.Publishing{
		ContentType: "application/json",
		Body:        body,
	})

}
