package main

import (
	"fmt"
	"log/slog"
	"net/http"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("incoming request", slog.String("method", r.Method), slog.String("path", r.URL.Path))
		next.ServeHTTP(w, r)
	})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, middleware!")
}

func main() {
	mux := http.NewServeMux()

	hello := http.HandlerFunc(helloHandler)

	mux.Handle("/", Logger(hello))

	http.ListenAndServe(":8080", mux)

}
