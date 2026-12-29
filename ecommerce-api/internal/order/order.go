package order

import (
	"errors"
	"time"
)

var (
	ErrCustomerRequired = errors.New("customer is mandatory")
	ErrNotFound         = errors.New("order not found")
	ErrInvalidQuantity  = errors.New("quantity must be greater than zero")
)

type Status string

const StatusPending Status = "pending"

// entity
type Order struct {
	ID         string      `json:"id"`
	Status     Status      `json:"status"`
	Items      []OrderItem `json:"items"`
	CustomerID string      `json:"customer_id"`
	CreatedAt  time.Time   `json:"created_at"`
}

type OrderItem struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	Quantity  int       `json:"quantity"`
	UnitPrice int       `json:"unit_price"` // preço no momento da compra, em centavos
	OrderID   string    `json:"order_id"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderItemInput struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type PlaceOrderRequest struct {
	CustomerID string           `json:"customer_id"`
	Items      []OrderItemInput `json:"items"`
}
