package main

import (
	"time"

	"go.uber.org/zap"
)

// В Zap есть два основных API для ведения логов:

// Logger — низкоуровневый тип. Обеспечивает структурированный способ написания сообщений.
// Поддерживает только строго типизированные контекстные поля.
// Подходит, если вам нужна высокая производительность программы
// SugaredLogger — тип высокого уровня. Затратнее по ресурсам, чем Logger

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync() // flushes buffer, if any
	// Вызываем SugaredLogger
	sugar := logger.Sugar()
	sugar.Infow("failed to fetch URL",
		// Можем прокидывать любые типы и не указывать их
		"url", "какой-то url",
		"attempt", 3,
		"backoff", time.Second,
	)
	sugar.Infof("Failed to fetch URL: %s", "какой-то url")
}
