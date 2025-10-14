package config

import (
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Server ServerConfig
	Logger Logger
}

type ServerConfig struct {
	HTTPPort string `env:"REST_PORT" env-default:"8080"`
}

type Logger struct {
	Level string `env:"LOG_LEVEL" env-default:"info"`
}

func Load() (*Config, error) {
	cfg := &Config{}

	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
