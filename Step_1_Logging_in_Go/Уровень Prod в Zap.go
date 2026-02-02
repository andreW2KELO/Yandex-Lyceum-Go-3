package main

import (
	"log"

	"go.uber.org/zap"
)

// Для продакшна мы рекомендуем использовать конфигурацию логгера Production.
// Она оптимизирована, чтобы быть максимально производительной и безопасной.

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Hello, world!")

}
