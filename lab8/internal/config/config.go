package config

import (
	"os"
)

type Config struct {
	Port     string
	DBDriver string
	DBDSN    string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	driver := os.Getenv("DB_DRIVER")
	if driver == "" {
		driver = "sqlite"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		if driver == "postgres" {
			dsn = "postgres://postgres:postgres@localhost:5432/users_db?sslmode=disable"
		} else {
			dsn = "./users.db"
		}
	}

	return &Config{
		Port:     port,
		DBDriver: driver,
		DBDSN:    dsn,
	}
}
