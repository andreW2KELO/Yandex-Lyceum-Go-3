package main

import (
	"fmt"
	"log"
	"net/http"
)

// Order представляет информацию о заказе.
type Order struct {
	OrderNumber  int
	CustomerName string
	OrderAmount  float64
}

// OrderLogger представляет журнал заказов и хранит записи о заказах.
type OrderLogger struct{}

// NewOrderLogger создает новый экземпляр OrderLogger.
func NewOrderLogger() *OrderLogger {
	return &OrderLogger{}
}

func (logger *OrderLogger) AddOrder(order Order) {
	fmt.Printf(
		"Добавлен заказ #%d, Имя клиента: %s, Сумма заказа: $%.2f\n",
		order.OrderNumber, order.CustomerName, order.OrderAmount,
	)
}

func main() {
	orderLogger := NewOrderLogger()
	orderLogger.AddOrder(Order{OrderNumber: 101,
		CustomerName: "Анна",
		OrderAmount:  123.45,
	})
}
func PanicMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic: %v", err)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
