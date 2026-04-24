package repository

import (
	"database/sql"
	"payment-service/internal/domain"
)

type postgresPaymentRepo struct {
	db *sql.DB
}

func NewPostgresPaymentRepository(db *sql.DB) domain.PaymentRepository {
	return &postgresPaymentRepo{db: db}
}

func (r *postgresPaymentRepo) Create(p *domain.Payment) (int, error) {
	var id int
	query := `INSERT INTO payments (order_id, transaction_id, amount, status) 
              VALUES ($1, $2, $3, $4) RETURNING id`
	err := r.db.QueryRow(query, p.OrderID, p.TransactionID, p.Amount, p.Status).Scan(&id)
	return id, err
}
