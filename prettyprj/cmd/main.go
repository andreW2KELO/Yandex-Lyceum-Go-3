package main

import (
	"context"
	"os"
	"os/signal"
	"prettyprj/internal/app"
	"prettyprj/internal/config"
	"prettyprj/internal/logger"
	"syscall"
)

func main() {
	logger.Info("reading config...")
	conf, err := config.LoadFromEnv()
	if err != nil {
		logger.Error("failed to read config")
		os.Exit(1)
	}

	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	appServer, err := app.New(conf)
	if err != nil {
		logger.Error("failed to read app")
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	go func() {
		appServer.GracefulStop(serverCtx, sig, serverStopCtx)
	}()

	err = appServer.Run()
	if err != nil {
		logger.Error("failed to run app")
		os.Exit(1)
	}
	<-serverCtx.Done()
}
