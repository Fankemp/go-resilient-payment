package config

import (
	"log"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string `env:"ENV" env-default:"local"`
	Port     string `env:"PORT" env-default:"8080"`
	Postgres PostgresConfig
	Redis    RedisConfig
	Bank     BankConfig
}

type PostgresConfig struct {
	Host     string `env:"PG_HOST" env-required:"true"`
	Port     string `env:"PG_PORT" env-default:"5432"`
	DBName   string `env:"PG_NAME" env-required:"true"`
	Username string `env:"PG_USER" env-required:"true"`
	Password string `env:"PG_PASS" env-required:"true"`
	SSLMode  string `env:"PG_SSL_MODE" env-default:"disable"`
}

type RedisConfig struct {
	Addr     string `env:"REDIS_ADDR" env-default:"localhost:6379"`
	Password string `env:"REDIS_PASSWORD" env-default:""`
}

type BankConfig struct {
	URL     string `env:"BANK_URL" env-default:"http://localhost:9090"`
	Timeout int    `env:"BANK_TIMEOUT" env-default:"10"`
}

var (
	instance *Config
	once     sync.Once
)

func MustLoad() *Config {
	once.Do(func() {
		instance = &Config{}

		// 1. Читаем .env файл
		if err := cleanenv.ReadConfig(".env", instance); err != nil {
			log.Printf("Note: .env file not read: %v", err)
		}

		if err := cleanenv.ReadEnv(instance); err != nil {
			log.Fatalf("Fatal: failed to read env variables: %v", err)
		}
	})
	return instance
}
