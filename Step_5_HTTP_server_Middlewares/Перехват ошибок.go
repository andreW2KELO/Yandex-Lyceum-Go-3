package main

import (
	"fmt"
	"log"
	"net/http"
)

// Вот пример middleware на Go, который ловит паники и возвращает ошибку 500:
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

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	panic("something bad happened")
	fmt.Fprintf(w, "Hello, World!")

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", HomeHandler)

	// Добавляем middleware для перехвата паник
	handler := PanicMiddleware(mux)

	http.ListenAndServe(":8000", handler)
}
