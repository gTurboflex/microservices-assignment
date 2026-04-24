package usecase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"order-service/internal/domain"
	"time"
)

type OrderUseCase struct {
	repo domain.OrderRepository
}

func NewOrderUseCase(r domain.OrderRepository) *OrderUseCase {
	return &OrderUseCase{repo: r}
}

func (u *OrderUseCase) CreateOrder(customerID int, item string, amount int64) (*domain.Order, error) {

	order := &domain.Order{
		CustomerID: customerID,
		ItemName:   item,
		Amount:     amount,
		Status:     "Pending",
	}

	id, err := u.repo.Create(order)
	if err != nil {
		return nil, err
	}
	order.ID = id

	go u.processPayment(order)

	return order, nil
}

// Вспомогательный метод для оплаты
func (u *OrderUseCase) processPayment(order *domain.Order) {
	client := &http.Client{Timeout: 2 * time.Second}

	body, _ := json.Marshal(map[string]interface{}{
		"order_id": fmt.Sprintf("%d", order.ID),
		"amount":   order.Amount,
	})

	resp, err := client.Post("http://localhost:8081/payments", "application/json", bytes.NewBuffer(body))

	status := "Failed"
	if err == nil && resp.StatusCode == http.StatusOK {
		var pResp struct {
			Status string `json:"status"`
		}
		json.NewDecoder(resp.Body).Decode(&pResp)
		if pResp.Status == "Authorized" {
			status = "Paid"
		}
	}

	u.repo.UpdateStatus(order.ID, status)
}
