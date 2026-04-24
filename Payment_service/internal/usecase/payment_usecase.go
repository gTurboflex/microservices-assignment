package usecase

import (
	"fmt"
	"payment-service/internal/domain"
	"time"
)

type PaymentUseCase struct {
	repo domain.PaymentRepository
}

func NewPaymentUseCase(r domain.PaymentRepository) *PaymentUseCase {
	return &PaymentUseCase{repo: r}
}

func (u *PaymentUseCase) ProcessPayment(orderID string, amount int64) (*domain.Payment, error) {
	status := "Authorized"
	if amount > 100000 {
		status = "Declined"
	}

	payment := &domain.Payment{
		OrderID:       orderID,
		Amount:        amount,
		Status:        status,
		TransactionID: fmt.Sprintf("tx-%d", time.Now().UnixNano()),
	}

	id, err := u.repo.Create(payment)
	if err != nil {
		return nil, err
	}
	payment.ID = id

	return payment, nil
}
