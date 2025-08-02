package config

import (
	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
	"log"
	_ "os"
)

type MySqlAdditionalConfig struct {
	Host         string `env:"MYSQL_HOST"`
	DatabaseName string `env:"MYSQL_DATABASE"`
	Username     string `env:"MYSQL_USERNAME"`
	Password     string `env:"MYSQL_PASSWORD"`
}
type RedisConfig struct {
	Addr     string `env:"REDIS_ADDR"     envDefault:"localhost:6379"`
	Password string `env:"REDIS_PASSWORD" envDefault:""`
	DB       int    `env:"REDIS_DB"       envDefault:"0"`
	Protocol int    `env:"REDIS_PROTOCOL" envDefault:"2"`
}
type MySQL struct {
	DSN                            string `env:"MYSQL_DSN"`
	MaxOpenConnections             int    `env:"MYSQL_POOL_SIZE" envDefault:"10"`
	MaxIdleConnections             int    `env:"MYSQL_MAX_IDLE_CONNS" envDefault:"5"`
	MaxConnectionLifeTimeInMinutes int    `env:"MYSQL_MAX_CONN_TIME_IN_MINUTES" envDefault:"60"`
}

type Config struct {
	AppEnv string `env:"APP_ENV" envDefault:"development"`
	MySQL
	MySqlAdditionalConfig
	RedisConfig
}

var Cfg Config

func Load() Config {
	_ = godotenv.Load()

	if err := env.Parse(&Cfg); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	Cfg.MySQL.DSN = formMySQLDSN(Cfg.MySqlAdditionalConfig)

	return Cfg
}

func formMySQLDSN(config MySqlAdditionalConfig) string {
	return config.Username + ":" + config.Password + "@tcp(" + config.Host + ")/" + config.DatabaseName + "?charset=utf8mb4"
}
