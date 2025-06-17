package config

import (
	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
	"log"
	_ "os"
)

type Config struct {
	AppEnv string `env:"APP_ENV" envDefault:"development"`

	MySQL struct {
		DSN                            string `env:"MYSQL_DSN,required"`
		MaxOpenConnections             int    `env:"MYSQL_POOL_SIZE" envDefault:"10"`
		MaxIdleConnections             int    `env:"MYSQL_MAX_IDLE_CONNS" envDefault:"5"`
		MaxConnectionLifeTimeInMinutes int    `env:"MYSQL_MAX_CONN_TIME_IN_MINUTES" envDefault:"60"`
	}

	Redis struct {
		Addr     string `env:"REDIS_ADDR"     envDefault:"localhost:6379"`
		Password string `env:"REDIS_PASSWORD" envDefault:""`
		DB       int    `env:"REDIS_DB"       envDefault:"0"`
		Protocol int    `env:"REDIS_PROTOCOL" envDefault:"2"`
	}
}

var Cfg Config

func Load() Config {
	_ = godotenv.Load()

	if err := env.Parse(&Cfg); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	return Cfg
}
