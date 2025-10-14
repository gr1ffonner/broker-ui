package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	_ "broker-ui/api" // Import Swagger docs
	"broker-ui/internal/handlers"
	"broker-ui/internal/services/broker"
	"broker-ui/pkg/config"
	"broker-ui/pkg/logger"
	"broker-ui/pkg/server"
)

// @title			Go Platform
// @version		1.0
// @description	Go Platform API
func main() {
	// Load config first
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		panic(err)
	}
	slog.Info("Config loaded", "config", cfg)

	// Initialize unified logger
	logger.InitLogger(cfg.Logger)
	log := slog.Default()

	slog.Info("Config and logger initialized")

	// Create main context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// connectionService := connection.NewConnectionService(natsClient, rabbitmqClient, kafkaClient)
	// producerService := producer.NewProducerService(natsClient, rabbitmqProducer, kafkaProducer)
	// consumerService := consumer.NewConsumerService(rabbitmqClient, natsClient, kafkaClient)
	brokerService := broker.NewBrokerService()

	// Initialize handlers
	handler := handlers.NewHandler(brokerService)

	// Create unified server first to get metrics
	srv, err := server.NewServer(cfg, nil)
	if err != nil {
		log.Error("Failed to create server", "error", err)
		panic(err)
	}

	// Initialize router with metrics
	router := handlers.InitRouter(handler)

	// Update server with the router
	srv.HTTP.Handler = router

	// Setup signal handling
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Start server
	if err := srv.Start(ctx); err != nil {
		log.Error("Failed to start server", "error", err)
		panic(err)
	}

	log.Info("All servers are ready to handle requests")

	// Wait for shutdown signal
	select {
	case <-stop:
		log.Info("Shutdown signal received")
	case <-ctx.Done():
		log.Info("Context canceled")
	}

	// Graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server shutdown error", "error", err)
	}
}
