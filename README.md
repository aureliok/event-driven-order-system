# event-driven-order-system

> ⚠️ This project was built for **study purposes** to explore event-driven architecture, Apache Kafka, and polyglot microservices. It is not intended for production use.

A polyglot event-driven microservices system built with Kafka, demonstrating how independent services written in different languages can communicate exclusively through a message broker. Each service is intentionally simple — the focus is on the messaging patterns, not the business logic.

## Architecture

```
POST /orders
     │
     ▼
┌─────────────────┐        ┌─────────────────────────────┐
│  Order Service  │──────▶ │  Kafka: order.created       │
│  (NestJS / TS)  │        └─────────────────────────────┘
└─────────────────┘                       │
                                          ▼
                           ┌─────────────────────────────┐
                           │  Payment Service (Go)        │
                           │  Consumes: order.created     │
                           │  Produces: payment.processed │
                           └─────────────────────────────┘
                                          │
                                          ▼
                           ┌─────────────────────────────┐
                           │  Notification Service        │
                           │  (Python)                    │
                           │  Consumes: payment.processed │
                           └─────────────────────────────┘
```

## Services

### Order Service (NestJS / TypeScript)
Exposes a REST API that accepts orders and publishes `order.created` events to Kafka.

### Payment Service (Go)
Consumes `order.created` events, simulates payment processing, and publishes `payment.processed` events.

### Notification Service (Python)
Consumes `payment.processed` events and logs payment notifications.

## Kafka Topics

| Topic | Producer | Consumer |
|-------|----------|----------|
| `order.created` | Order Service | Payment Service |
| `payment.processed` | Payment Service | Notification Service |

## Event Schemas

### order.created
```json
{
  "orderId": "uuid",
  "customerId": "uuid",
  "items": [
    {
      "productId": "string",
      "quantity": "number",
      "price": "number"
    }
  ],
  "totalAmount": "number",
  "createdAt": "ISO date string"
}
```

### payment.processed
```json
{
  "paymentId": "uuid",
  "orderId": "uuid",
  "customerId": "uuid",
  "totalAmount": "number",
  "status": "APPROVED | DECLINED",
  "processedAt": "ISO date string"
}
```

## Tech Stack

| Service | Language | Framework | Kafka Client |
|---------|----------|-----------|--------------|
| Order Service | TypeScript | NestJS | kafkajs |
| Payment Service | Go | — | segmentio/kafka-go |
| Notification Service | Python | — | confluent-kafka |

## Prerequisites

- Docker
- Docker Compose

## Running Locally

Clone the repo and start all services with one command:

```bash
docker compose up --build
```

This will start:
- Kafka broker (KRaft mode — no Zookeeper)
- Kafka topic initialization (creates all topics automatically)
- Order Service on port 3000
- Payment Service
- Notification Service

## Testing the Flow

Send an order:

```bash
curl -X POST http://localhost:3000/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customerId": "550e8400-e29b-41d4-a716-446655440000",
    "items": [
      {
        "productId": "prod-1",
        "quantity": 2,
        "price": 29.99
      }
    ]
  }'
```

Watch the logs:

```bash
docker logs payment-service -f
docker logs notification-service -f
```

Inspect Kafka topics directly:

```bash
# Connect to the Kafka container
docker exec -it kafka bash

# List all topics
kafka-topics --bootstrap-server localhost:9092 --list

# Consume from a topic
kafka-console-consumer --bootstrap-server localhost:9092 --topic order.created --from-beginning
kafka-console-consumer --bootstrap-server localhost:9092 --topic payment.processed --from-beginning
```

## Project Structure

```
/order-processing
  /order-service          # NestJS REST API + Kafka producer
  /payment-service        # Go Kafka consumer + producer
  /notification-service   # Python Kafka consumer
  docker-compose.yml      # Local orchestration
  README.md
```
