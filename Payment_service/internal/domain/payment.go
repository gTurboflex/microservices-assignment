package domain

type Payment struct {
	ID            int    `json:"id"`
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
	Amount        int64  `json:"amount"`
	Status        string `json:"status"` // "Authorized", "Declined"
}

type PaymentRepository interface {
	Create(payment *Payment) (int, error)
}
