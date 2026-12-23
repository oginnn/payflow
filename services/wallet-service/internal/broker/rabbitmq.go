package broker

import (
	"encoding/json"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"payflow/wallet-service/internal/model"
)

type Publisher struct {
	ch *amqp.Channel
}

func InitRabbitMQ(url string) *Publisher {
	var conn *amqp.Connection
	var err error

	for i := 1; i <= 10; i++ {
		conn, err = amqp.Dial(url)
		if err == nil {
			break
		}
		log.Printf("RabbitMQ not ready (attempt %d/10): %v. Retrying in 2 seconds...", i, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Printf("warning: failed to connect to rabbitmq after 10 attempts (%v) - service running without events", err)
		return &Publisher{ch: nil}
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("warning: failed to open rabbitmq channel: %v", err)
		return &Publisher{ch: nil}
	}

	_, err = ch.QueueDeclare("wallet_events", true, false, false, false, nil)
	if err != nil {
		log.Printf("warning: failed to declare queue: %v", err)
		return &Publisher{ch: nil}
	}

	log.Println("RabbitMQ connected & wallet_events queue is ready.")
	return &Publisher{ch: ch}
}

func (p *Publisher) PublishEvent(event model.TransactionEvent) {
	if p == nil || p.ch == nil {
		return
	}

	body, err := json.Marshal(event)
	if err != nil {
		return
	}

	_ = p.ch.Publish("", "wallet_events", false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}
