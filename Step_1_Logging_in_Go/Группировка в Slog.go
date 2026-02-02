package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

var logger *slog.Logger

func init() {
	// Инициализируем логгер при запуске программы
	logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
}

func main() {
	go func() {
		http.HandleFunc("/", handler)
		logger.Info("Starting server", slog.String("addr", ":8080"))
		err := http.ListenAndServe(":8000", nil)
		if err != nil {
			return
		}
	}()
	time.Sleep(20 * time.Second)
}

func handler(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// 1. Обработка запроса
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))

	// 2. Логирование результатов
	duration := time.Since(startTime)

	// ВАШ КОД: логирование с использованием r
	logger.Info("finished",
		slog.Group("req",
			slog.String("method", r.Method),
			slog.String("url", r.URL.String())),
		slog.Int("status", http.StatusOK),
		slog.Duration("duration", duration))
}
