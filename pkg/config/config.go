package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	AppPort   string `envconfig:"APP_PORT" default:"8080"`

	MySQL struct {
		DSN             string        `envconfig:"MYSQL_DSN"`
		MaxOpenConns    int           `envconfig:"MYSQL_MAX_OPEN_CONNS" default:"25"`
		MaxIdleConns    int           `envconfig:"MYSQL_MAX_IDLE_CONNS" default:"25"`
		ConnMaxLifetime time.Duration `envconfig:"MYSQL_CONN_MAX_LIFETIME" default:"5m"`
	}

	Redis struct {
		Addr     string `envconfig:"REDIS_ADDR"`
		Stream   string `envconfig:"REDIS_STREAM" default:"todos"`
		MaxLen   int64  `envconfig:"REDIS_STREAM_MAX_LEN" default:"1000"`
		Approx   bool   `envconfig:"REDIS_STREAM_APPROX" default:"true"`
	}

	S3 struct {
		Endpoint     string   `envconfig:"S3_ENDPOINT"`
		Region       string   `envconfig:"S3_REGION"`
		Bucket       string   `envconfig:"S3_BUCKET"`
		MaxSizeBytes int64    `envconfig:"S3_MAX_SIZE_BYTES" default:"10485760"`
		AllowedTypes []string `envconfig:"S3_ALLOWED_TYPES" default:"image/png,image/jpeg,text/plain"`
	}
}

func Load() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	return cfg, nil
}
