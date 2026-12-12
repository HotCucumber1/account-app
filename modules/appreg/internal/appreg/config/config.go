package config

import (
	"errors"
	"time"
)

type Env struct {
	App      App           `envconfig:"app"`
	GRPC     GRPC          `envconfig:"grpc"`
	HTTP     HTTP          `envconfig:"http"`
	Registry Registry      `envconfig:"registry"`
	Observ   Observability `envconfig:"observability"`
}

type App struct {
	Debug        bool          `envconfig:"debug"`
	GraceTimeout time.Duration `envconfig:"grace_timeout" default:"30s"`
}

type GRPC struct {
	Address string `envconfig:"address" default:":8081"`
}

type HTTP struct {
	Address string `envconfig:"address" default:":8082"`
}

type Registry struct {
	Path string `envconfig:"path" default:"config/products.yaml"`
}

type Observability struct {
	MetricsEnabled bool `envconfig:"metrics_enabled" default:"true"`
}

func (c Env) Validate() error {
	if c.App.GraceTimeout <= 0 {
		return errors.New("timeouts must be positive")
	}
	if c.HTTP.Address == "" || c.GRPC.Address == "" || c.Registry.Path == "" {
		return errors.New("registry path and server configuration must not be empty")
	}
	return nil
}
