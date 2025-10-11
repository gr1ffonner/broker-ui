package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Server      ServerConfig
	NATS        NATSConfig
	RabbitMQDSN string `env:"RABBITMQ_DSN" env-default:"amqp://guest:guest@localhost:5672/"`
	KafkaDSN    string `env:"KAFKA_DSN"    env-default:"localhost:9093"`
	Logger      Logger
}

type ServerConfig struct {
	HTTPPort string `env:"SERVER_PORT" env-default:"8080"`
}

type Logger struct {
	Level string `env:"LOG_LEVEL" env-default:"info"`
}

type NATSConfig struct {
	URL        string `env:"NATS_URL"         env-default:"nats://localhost:4222"`
	ClientName string `env:"NATS_CLIENT_NAME" env-default:"nats-platform"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
