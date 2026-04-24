package repository

import (
	"database/sql"
	"order-service/internal/domain"
)

type postgresOrderRepo struct {
	db *sql.DB
}

func NewPostgresOrderRepository(db *sql.DB) domain.OrderRepository {
	return &postgresOrderRepo{db: db}
}

func (r *postgresOrderRepo) Create(o *domain.Order) (int, error) {
	var id int
	query := `INSERT INTO orders (customer_id, item_name, amount, status) 
              VALUES ($1, $2, $3, $4) RETURNING id`
	err := r.db.QueryRow(query, o.CustomerID, o.ItemName, o.Amount, o.Status).Scan(&id)
	return id, err
}

func (r *postgresOrderRepo) UpdateStatus(id int, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	_, err := r.db.Exec(query, status, id)
	return err
}

func (r *postgresOrderRepo) GetByID(id int) (*domain.Order, error) {
	// Реализуем позже, когда будем делать GET /orders/{id}
	return nil, nil
}
