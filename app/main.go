package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/geooooo/termgate/internal/config"
	"github.com/geooooo/termgate/internal/logger"
	"github.com/geooooo/termgate/internal/mq_service"
	"github.com/geooooo/termgate/internal/term_sensor_service"
	"github.com/geooooo/termgate/internal/termgate_service"
)

func main() {
	logger := logger.NewLogger()
	config, err := config.NewConfig()
	if err != nil {
		logger.Error(err)
		os.Exit(1)
	}

	context, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	termgateService := termgate_service.NewTermgateService(
		context,
		config,
		logger,
		term_sensor_service.NewTermSensorService(),
		mq_service.NewMQService(
			config,
			logger,
		),
	)

	go termgateService.Run()
	<-context.Done()

	termgateService.Stop()
}
