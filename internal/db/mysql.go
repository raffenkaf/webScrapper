package db

import (
	"database/sql"
	_ "github.com/go-sql-driver/mysql"
	"time"
)

type Config struct {
	DSN                            string
	MaxOpenConnections             int
	MaxIdleConnections             int
	MaxConnectionLifeTimeInMinutes int
}

var DB *sql.DB

func Connect(config Config) (*sql.DB, error) {
	if DB != nil {
		return DB, nil
	}
	m, err := sql.Open("mysql", config.DSN)
	if err != nil {
		return nil, err
	}

	m.SetMaxOpenConns(config.MaxOpenConnections)
	m.SetMaxIdleConns(config.MaxIdleConnections)
	m.SetConnMaxLifetime(time.Duration(config.MaxConnectionLifeTimeInMinutes) * time.Minute)

	if err := m.Ping(); err != nil {
		return nil, err
	}
	DB = m
	return DB, nil
}

func CloseDbConnection() {
	if DB == nil {
		return
	}

	err := DB.Close()

	if err != nil {
		panic(err)
	}
}
