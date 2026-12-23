package consumer

import (
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"

	"payflow/notification-service/internal/model"
)

type EventConsumer struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewEventConsumer(rabbitURL string) *EventConsumer {
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("failed to open RabbitMQ channel: %v", err)
	}

	return &EventConsumer{
		conn: conn,
		ch:   ch,
	}
}

func (c *EventConsumer) Start() {
	q, err := c.ch.QueueDeclare("wallet_events", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("failed to declare queue: %v", err)
	}

	msgs, err := c.ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("failed to register consumer: %v", err)
	}

	log.Println("notification-service running and waiting for events on wallet_events queue")

	go func() {
		for d := range msgs {
			var event model.TransactionEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("failed to parse event JSON: %v | raw: %s", err, string(d.Body))
				_ = d.Nack(false, false)
				continue
			}

			switch event.Type {
			case "TOPUP":
				log.Printf("[NOTIFICATION - TOPUP] User #%d topped up Rp%d (%s)",
					event.ToUserId, event.Amount, event.Timestamp.Format("2006-01-02 15:04:05"))
			case "TRANSFER":
				log.Printf("[NOTIFICATION - TRANSFER] User #%d sent Rp%d to User #%d (%s)",
					event.FromUserId, event.Amount, event.ToUserId, event.Timestamp.Format("2006-01-02 15:04:05"))
			default:
				log.Printf("[NOTIFICATION - OTHER] %+v", event)
			}

			_ = d.Ack(false)
		}
	}()
}

func (c *EventConsumer) Close() {
	if c.ch != nil {
		_ = c.ch.Close()
	}
	if c.conn != nil {
		_ = c.conn.Close()
	}
}
