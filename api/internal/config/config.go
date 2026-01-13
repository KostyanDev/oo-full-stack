package config

import (
	"time"
)

type Config struct {
	App        App
	HTTPServer HTTPServer `envPrefix:"HTTP_"`
	Postgres   Postgres   `envPrefix:"DB_"`
}

type App struct {
	Name string `env:"APP_NAME" envDefault:"app"`
}

type HTTPServer struct {
	Host         string        `env:"SERVER_HOST" envDefault:"0.0.0.0"`
	Port         int           `env:"SERVER_PORT" envDefault:"8080"`
	WriteTimeout time.Duration `env:"WRITE_TIMEOUT" envDefault:"15s"`
	ReadTimeout  time.Duration `env:"READ_TIMEOUT" envDefault:"15s"`
}

type Postgres struct {
	Host     string `env:"HOST" envDefault:"localhost"`
	Port     int    `env:"PORT" envDefault:"5432"`
	User     string `env:"USER" envDefault:"oo"`
	Password string `env:"PASSWORD" envDefault:"oo"`
	DBName   string `env:"NAME" envDefault:"postgres"`
	SSLMode  string `env:"SSL_MODE" envDefault:"disable"`
}
