package main

//TO RUN CODE
//go run cmd/order_service/main.go
//{
//   "customer_id": 1,
//   "item_name": "Test Item",
//   "amount": 50000
//}
import (
	"database/sql"
	"log"
	"order-service/internal/repository"
	"order-service/internal/transport/http"
	"order-service/internal/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// 1. Настройка БД
	db, err := sql.Open("postgres", "postgres://postgres:3we5df@localhost:5432/orders_db?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	// 2. Инициализация слоев (Снизу вверх)
	repo := repository.NewPostgresOrderRepository(db)
	useCase := usecase.NewOrderUseCase(repo)
	handler := http.NewOrderHandler(useCase)

	// 3. Настройка маршрутов
	r := gin.Default()
	r.POST("/orders", handler.CreateOrder)

	log.Println("Order Service (Clean Architecture) started on :8080")
	r.Run(":8080")
}
