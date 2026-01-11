package config

import "github.com/caarlos0/env/v10"

type Config struct {
	DBHost     string `env:"DB_HOST" envDefault:"localhost"`
	DBPort     int    `env:"DB_PORT" envDefault:"5432"`
	DBUser     string `env:"DB_USER" envDefault:"efuser"`
	DBPassword string `env:"DB_PASSWORD" envDefault:"efpass"`
	DBName     string `env:"DB_NAME" envDefault:"efdb"`
	ServerPort int    `env:"SERVER_PORT" envDefault:"8080"`
	LogLevel   string `env:"LOG_LEVEL" envDefault:"info"`
}

func Load() (*Config, error) {
	cfg := &Config{}
	return cfg, env.Parse(cfg)
}
