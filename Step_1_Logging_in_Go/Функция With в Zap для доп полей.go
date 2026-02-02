package main

import (
	"go.uber.org/zap"
)

func main() {
	// Создаём конфигурацию для логгера
	logger, err := zap.NewProduction()
	if err != nil {
		return
	}
	defer logger.Sync()

	// Добавляем поля
	logger.With(zap.String("user", "JohnDoe"), zap.Int("age", 30)).
		Info("User login")

	// Другой пример с полями
	logger.With(zap.String("city", "New York"), zap.Float64("temperature", 78.5)).
		Warn("Weather update")

	// Логируем, не добавляя поля
	logger.Info("Simple log message")
}
