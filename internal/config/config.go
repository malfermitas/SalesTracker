package config

import (
	"fmt"
	"time"

	cleanenvport "github.com/wb-go/wbf/config/cleanenv-port"
)

const defaultConfigPath = "configs/config.yaml"

type HTTPConfig struct {
	Addr                  string `yaml:"addr" env:"HTTP_ADDR" env-default:":8080" validate:"required"`
	ReadHeaderTimeoutSecs int    `yaml:"read_header_timeout_secs" env:"HTTP_READ_HEADER_TIMEOUT_SECS" env-default:"5" validate:"gte=1"`
	ShutdownTimeoutSecs   int    `yaml:"shutdown_timeout_secs" env:"HTTP_SHUTDOWN_TIMEOUT_SECS" env-default:"10" validate:"gte=1"`
	RequestTimeoutSecs    int    `yaml:"request_timeout_secs" env:"HTTP_REQUEST_TIMEOUT_SECS" env-default:"15" validate:"gte=1"`
	WriteTimeoutSecs      int    `yaml:"write_timeout_secs" env:"HTTP_WRITE_TIMEOUT_SECS" env-default:"15" validate:"gte=1"`
	IdleTimeoutSecs       int    `yaml:"idle_timeout_secs" env:"HTTP_IDLE_TIMEOUT_SECS" env-default:"30" validate:"gte=1"`
}

type PostgresConfig struct {
	DSN                  string `yaml:"dsn" env:"POSTGRES_DSN" validate:"required"`
	MaxPoolSize          int32  `yaml:"max_pool_size" env:"POSTGRES_MAX_POOL_SIZE" env-default:"10" validate:"gt=0"`
	ConnectionTimeoutSec int    `yaml:"connection_timeout_secs" env:"POSTGRES_CONNECTION_TIMEOUT_SECS" env-default:"5" validate:"gte=1"`
}

type Config struct {
	Name     string         `yaml:"name" env:"APP_NAME" env-default:"salestracker" validate:"required"`
	Env      string         `yaml:"env" env:"APP_ENV" env-default:"dev" validate:"required"`
	HTTP     HTTPConfig     `yaml:"http" validate:"required"`
	Postgres PostgresConfig `yaml:"postgres" validate:"required"`
}

type rootConfig struct {
	App Config `yaml:"app" validate:"required"`
}

func Load() (*Config, error) {
	var root rootConfig
	if err := cleanenvport.LoadPath(defaultConfigPath, &root); err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	return &root.App, nil
}

func (c HTTPConfig) ReadHeaderTimeout() time.Duration {
	return time.Duration(c.ReadHeaderTimeoutSecs) * time.Second
}

func (c HTTPConfig) ShutdownTimeout() time.Duration {
	return time.Duration(c.ShutdownTimeoutSecs) * time.Second
}

func (c HTTPConfig) RequestTimeout() time.Duration {
	return time.Duration(c.RequestTimeoutSecs) * time.Second
}

func (c HTTPConfig) WriteTimeout() time.Duration {
	return time.Duration(c.WriteTimeoutSecs) * time.Second
}

func (c HTTPConfig) IdleTimeout() time.Duration {
	return time.Duration(c.IdleTimeoutSecs) * time.Second
}

func (c PostgresConfig) ConnectionTimeout() time.Duration {
	return time.Duration(c.ConnectionTimeoutSec) * time.Second
}
