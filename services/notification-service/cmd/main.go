package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type TransactionEvent struct {
	Type       string    `json:"type"`
	FromUserId int       `json:"from_user_id,omitempty"`
	ToUserId   int       `json:"to_user_id"`
	Amount     int64     `json:"amount"`
	Timestamp  time.Time `json:"timestamp"`
}

func getEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("environment variable %s wajib diisi", key)
	}
	return val
}

func main() {
	rabbitURL := getEnv("RABBITMQ_URL")
	conn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("gagal terhubung ke RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("gagal membuka channel RabbitMQ: %v", err)
	}
	defer ch.Close()

	// memastikan queue wallet_events ada (tidak error jika sudah pernah dibuat)
	q, err := ch.QueueDeclare("wallet_events", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("gagal declare queue: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("gagal mendaftarkan consumer: %v", err)
	}

	log.Println("notification-service berjalan dan menunggu event di queue wallet_events")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for d := range msgs {
			var event TransactionEvent
			if err := json.Unmarshal(d.Body, &event); err != nil {
				log.Printf("gagal parse event JSON: %v | raw: %s", err, string(d.Body))
				_ = d.Nack(false, false) // buang pesan rusak agar tidak loop selamanya
				continue
			}

			switch event.Type {
			case "TOPUP":
				log.Printf("[NOTIFIKASI - TOPUP] USER #%d berhasil top-up sebesar Rp%d (%s)",
					event.ToUserId, event.Amount, event.Timestamp.Format("2006-01-02 15:04:05"))
			case "TRANSFER":
				log.Printf("[NOTIFIKASI - TRANSFER] User #%d mengirim Rp%d ke User #%d (%s)",
					event.FromUserId, event.Amount, event.ToUserId, event.Timestamp.Format("2006-01-02 15:04:05"))
			default:
				log.Printf("[NOTIFIKASI - LAINNYA] %+v", event)
			}

			_ = d.Ack(false)
		}
	}()

	<-quit
	log.Println("notification-service dimatikan")
}
