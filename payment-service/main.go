package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"payment-service/internal"
)

func main() {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}

	consumer := internal.NewConsumer(broker)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go consumer.Start()

	<-quit
	log.Println("Shutting down payment service")
	consumer.Stop()
}
