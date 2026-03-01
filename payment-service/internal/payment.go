package internal

import "time"

type OrderItem struct {
	ProductID string  `json:"productId"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
}

type Order struct {
	OrderID     string      `json:"orderId"`
	CustomerID  string      `json:"customerId"`
	Items       []OrderItem `json:"items"`
	TotalAmount float64     `json:"totalAmount"`
	CreatedAt   time.Time   `json:"createdAt"`
}

type PaymentStatus string

const (
	PaymentStatusApproved PaymentStatus = "APPROVED"
	PaymentStatusDeclined PaymentStatus = "DECLINED"
)

type PaymentProcessedEvent struct {
	PaymentID   string        `json:"paymentId"`
	OrderID     string        `json:"orderId"`
	CustomerID  string        `json:"customerId"`
	TotalAmount float64       `json:"totalAmount"`
	Status      PaymentStatus `json:"status"`
	ProcessedAt time.Time     `json:"processedAt"`
}
