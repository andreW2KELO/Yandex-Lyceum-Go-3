package main

import (
	"log"

	"go.uber.org/zap"
)

// Для разработки мы рекомендуем использовать конфигурацию логгера Development.

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Hello, world!")

}
