package main

import (
	"database/sql"
	"log"
	"payment-service/internal/repository"
	"payment-service/internal/transport/http"
	"payment-service/internal/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "postgres://postgres:3we5df@localhost:5432/payments_db?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewPostgresPaymentRepository(db)
	useCase := usecase.NewPaymentUseCase(repo)
	handler := http.NewPaymentHandler(useCase)

	r := gin.Default()
	r.POST("/payments", handler.HandlePayment)

	log.Println("Payment Service (Clean Architecture) started on :8081")
	r.Run(":8081")
}
