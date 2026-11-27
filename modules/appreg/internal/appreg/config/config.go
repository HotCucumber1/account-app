package config

import (
	"errors"
	"time"
)

type Env struct {
	App      App      `envconfig:"app"`
	GRPC     GRPC     `envconfig:"grpc"`
	HTTP     HTTP     `envconfig:"http"`
	AMQP     AMQP     `envconfig:"amqp"`
	Registry Registry `envconfig:"registry"`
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

type AMQP struct {
	URL            string        `envconfig:"url" default:"amqp://local:local@localhost:5672/"`
	ConnectTimeout time.Duration `envconfig:"connect_timeout" default:"5s"`
}

type Registry struct {
	Path         string        `envconfig:"path" default:"config/products.yaml"`
	SyncInterval time.Duration `envconfig:"sync_interval" default:"5s"`
}

func (c Env) Validate() error {
	if c.App.GraceTimeout <= 0 || c.AMQP.ConnectTimeout <= 0 || c.Registry.SyncInterval <= 0 {
		return errors.New("timeouts and registry sync interval must be positive")
	}
	if c.HTTP.Address == "" || c.GRPC.Address == "" || c.AMQP.URL == "" || c.Registry.Path == "" {
		return errors.New("registry path, broker and server configuration must not be empty")
	}
	return nil
}
