package internal

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(broker string) *Producer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        "payment.processed",
		Balancer:     &kafka.LeastBytes{},
		WriteTimeout: 10 * time.Second,
	}

	return &Producer{writer: writer}
}

func (p *Producer) SendPaymentProcessed(event PaymentProcessedEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:   []byte(event.OrderID),
		Value: payload,
	}

	err = p.writer.WriteMessages(context.Background(), msg)
	if err != nil {
		log.Printf("failed to produce payment.processed event: %v", err)
		return err
	}

	log.Printf("payment.processed event sent for order %s", event.OrderID)
	return nil
}

func (p *Producer) Close() {
	p.writer.Close()
}
