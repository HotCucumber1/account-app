package config

import (
	"errors"
	"time"
)

type Env struct {
	App     App     `envconfig:"app"`
	GRPC    GRPC    `envconfig:"grpc"`
	HTTP    HTTP    `envconfig:"http"`
	MySQL   MySQL   `envconfig:"mysql"`
	AMQP    AMQP    `envconfig:"amqp"`
	SMTP    SMTP    `envconfig:"smtp"`
	Account Account `envconfig:"account"`

	Observ Observability `envconfig:"observability"`
}

type Observability struct {
	MetricsEnabled bool `envconfig:"metrics_enabled" default:"true"`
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

type MySQL struct {
	Address               string        `envconfig:"address" default:"localhost:3306"`
	Database              string        `envconfig:"database" default:"notification"`
	User                  string        `envconfig:"user" default:"notification"`
	Password              string        `envconfig:"password" default:"notification"`
	MaxConnections        int           `envconfig:"max_connections" default:"10"`
	ConnectionMaxLifeTime time.Duration `envconfig:"connection_max_lifetime" default:"30m"`
	ConnectionMaxIdleTime time.Duration `envconfig:"connection_max_idle_time" default:"5m"`
	ConnectTimeout        time.Duration `envconfig:"connect_timeout" default:"5s"`
	ReadTimeout           time.Duration `envconfig:"read_timeout" default:"10s"`
	WriteTimeout          time.Duration `envconfig:"write_timeout" default:"10s"`
}

type AMQP struct {
	URL            string        `envconfig:"url" default:"amqp://local:local@localhost:5672/"`
	Queue          string        `envconfig:"queue" default:"notification.events"`
	ConnectTimeout time.Duration `envconfig:"connect_timeout" default:"5s"`
	PrefetchCount  int           `envconfig:"prefetch_count" default:"10"`
}

type SMTP struct {
	Host     string        `envconfig:"host" default:"localhost"`
	Port     int           `envconfig:"port" default:"1025"`
	From     string        `envconfig:"from" default:"noreply@notification.local"`
	Username string        `envconfig:"username"`
	Password string        `envconfig:"password"`
	Timeout  time.Duration `envconfig:"timeout" default:"10s"`
}

type Account struct {
	GRPCAddress string        `envconfig:"grpc_address" default:"account-service:8081"`
	Timeout     time.Duration `envconfig:"timeout" default:"5s"`
}

func (c Env) Validate() error {
	if c.App.GraceTimeout <= 0 || c.AMQP.ConnectTimeout <= 0 || c.SMTP.Timeout <= 0 || c.Account.Timeout <= 0 {
		return errors.New("timeouts must be positive")
	}
	if c.MySQL.ConnectTimeout <= 0 || c.MySQL.ReadTimeout <= 0 || c.MySQL.WriteTimeout <= 0 || c.MySQL.ConnectionMaxLifeTime < 0 || c.MySQL.ConnectionMaxIdleTime < 0 {
		return errors.New("MySQL timeouts must be positive; connection lifetimes must not be negative")
	}
	if c.MySQL.MaxConnections <= 0 || c.AMQP.PrefetchCount <= 0 || c.SMTP.Port <= 0 {
		return errors.New("connection, prefetch and port values must be positive")
	}
	if c.MySQL.Address == "" || c.MySQL.Database == "" || c.MySQL.User == "" || c.AMQP.URL == "" || c.AMQP.Queue == "" ||
		c.HTTP.Address == "" || c.GRPC.Address == "" || c.SMTP.Host == "" || c.SMTP.From == "" || c.Account.GRPCAddress == "" {
		return errors.New("database, broker, SMTP, account and server configuration must not be empty")
	}
	return nil
}
