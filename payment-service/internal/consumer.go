package internal

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader   *kafka.Reader
	producer *Producer
	ctx      context.Context
	cancel   context.CancelFunc
}

func NewConsumer(broker string) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		Topic:   "order.created",
		GroupID: "payment-service",
	})

	ctx, cancel := context.WithCancel(context.Background())

	return &Consumer{
		reader:   reader,
		producer: NewProducer(broker),
		ctx:      ctx,
		cancel:   cancel,
	}
}

func (c *Consumer) Start() {
	log.Println("Payment service listening for orders...")

	for {
		msg, err := c.reader.ReadMessage(c.ctx)
		if err != nil {
			if c.ctx.Err() != nil {
				return
			}
			log.Printf("error reading message: %v", err)
			continue
		}

		var order Order
		if err := json.Unmarshal(msg.Value, &order); err != nil {
			log.Printf("error unmarshalling order: %v", err)
			continue
		}

		log.Printf("received order %s for customer %s", order.OrderID, order.CustomerID)
		c.processPayment(order)
	}
}

func (c *Consumer) processPayment(order Order) {
	time.Sleep(500 * time.Millisecond)

	event := PaymentProcessedEvent{
		PaymentID:   uuid.NewString(),
		OrderID:     order.OrderID,
		CustomerID:  order.CustomerID,
		TotalAmount: order.TotalAmount,
		Status:      PaymentStatusApproved,
		ProcessedAt: time.Now(),
	}

	if err := c.producer.SendPaymentProcessed(event); err != nil {
		log.Printf("error sending payment event: %v", err)
	}
}

func (c *Consumer) Stop() {
	c.cancel()
	c.reader.Close()
	c.producer.Close()
}
