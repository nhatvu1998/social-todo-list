// Package config đọc cấu hình từ biến môi trường.
package config

import "os"

type Config struct {
	HTTPAddr  string
	DBDSN     string
	JWTSecret string
}

func Load() Config {
	return Config{
		HTTPAddr:  env("HTTP_ADDR", "127.0.0.1:8080"),
		DBDSN:     env("DB_DSN", "postgres://todo:todo_local@127.0.0.1:5432/todo?sslmode=disable"),
		JWTSecret: env("JWT_SECRET", "local-dev-only-change-me-32-bytes!!"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
