package domain

import "time"

type Order struct {
	ID         int // В БД SERIAL (int)
	CustomerID int // В коде используем int, как в твоем примере
	ItemName   string
	Amount     int64
	Status     string // "Pending", "Paid", "Failed", "Cancelled"
	CreatedAt  time.Time
}

// Интерфейс для работы с БД (Repository)
// Мы описываем ЧТО мы хотим делать, а не КАК
type OrderRepository interface {
	Create(order *Order) (int, error)
	UpdateStatus(id int, status string) error
	GetByID(id int) (*Order, error)
}
