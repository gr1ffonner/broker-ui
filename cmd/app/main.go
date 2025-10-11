package main

import (
	_ "broker-ui/api" // Import Swagger docs
	"broker-ui/internal/handlers"
	kafkaProducer "broker-ui/internal/producers/kafka"
	rabbitmqProducer "broker-ui/internal/producers/rabbitmq"
	"broker-ui/internal/services/connection"
	"broker-ui/internal/services/consumer"
	"broker-ui/internal/services/producer"
	kafkaBroker "broker-ui/pkg/broker/kafka/broker"
	natsBroker "broker-ui/pkg/broker/nats"
	rabbitmqBroker "broker-ui/pkg/broker/rabbitmq"
	"broker-ui/pkg/config"
	"broker-ui/pkg/logger"
	"broker-ui/pkg/server"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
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

	// ======== Clients initialization =======

	// Initialize nats client
	natsClient, err := natsBroker.NewNATS(ctx, cfg.NATS)
	if err != nil {
		log.Error("Failed to connect to NATS", "error", err)
		panic(err)
	}
	defer natsClient.Close()

	slog.Info("Nats client connected successfully")

	// Initialize rabbitmq client
	rabbitmqClient, err := rabbitmqBroker.NewRabbitMQClient(cfg.RabbitMQDSN)
	if err != nil {
		log.Error("Failed to create RabbitMQ client", "error", err)
		panic(err)
	}
	defer rabbitmqClient.Close()

	slog.Info("Rabbitmq client connected successfully")

	// Initialize Kafka client
	kafkaClient := kafkaBroker.NewBroker([]string{cfg.KafkaDSN})
	defer kafkaClient.Close()

	slog.Info("Kafka client connected successfully")

	// ======= Producers initialization =======

	kafkaProducer := kafkaProducer.NewProducer(ctx, kafkaClient)
	defer kafkaProducer.Close()

	rabbitmqProducer, err := rabbitmqProducer.NewProducer(rabbitmqClient, "")
	if err != nil {
		log.Error("Failed to create RabbitMQ producer", "error", err)
		panic(err)
	}
	defer rabbitmqProducer.Close()

	connectionService := connection.NewConnectionService(natsClient, rabbitmqClient, kafkaClient)
	producerService := producer.NewProducerService(natsClient, rabbitmqProducer, kafkaProducer)
	consumerService := consumer.NewConsumerService(rabbitmqClient, natsClient, kafkaClient)

	// Initialize handlers
	handler := handlers.NewHandler(connectionService, producerService, consumerService)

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
