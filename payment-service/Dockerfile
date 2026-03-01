FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o payment-service .

FROM alpine:3.18 AS runner

WORKDIR /app

COPY --from=builder /app/payment-service .

CMD ["./payment-service"]