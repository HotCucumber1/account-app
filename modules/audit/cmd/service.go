package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/urfave/cli/v3"

	"github.com/distributed-programming-2026/lib/observability/metrics"
	"github.com/distributed-programming-2026/lib/runtime/http"

	domainevent "github.com/distributed-programming-2026/lib/event"

	"audit/internal/audit/config"
)

func (a *application) serviceCmd() *cli.Command {
	return &cli.Command{
		Name: "service",
		Action: func(ctx context.Context, _ *cli.Command) error {
			return service(ctx, a.logger, a.conf)
		},
	}
}

func service(ctx context.Context, logger *slog.Logger, conf config.Env) (err error) {
	db, err := openDatabase(ctx, logger, conf)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, db.Close())
	}()

	obs := newObservability(appID)
	if conf.Observ.MetricsEnabled {
		obs.metrics.MustRegister(metrics.NewDBPoolCollector(appID, db.db))
	}

	handler, err := newMessageHandler(logger, conf, db, obs)
	if err != nil {
		return err
	}

	consumerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	connection := newConnection(logger, conf)
	defer func() {
		err = errors.Join(err, connection.Stop())
	}()

	consumer := connection.Consumer(
		consumerCtx,
		handler,
		domainevent.DomainExchange(),
		eventQueue(conf),
		eventBinding(conf),
		&amqp.QoSConfig{
			PrefetchCount: conf.AMQP.PrefetchCount,
		},
	)
	defer func() {
		cancel()
		closeCtx, closeCancel := context.WithTimeout(context.Background(), conf.App.GraceTimeout)
		defer closeCancel()

		err = errors.Join(err, consumer.Close(closeCtx))
	}()

	err = connection.Start()
	if err != nil {
		return err
	}

	server, err := http.NewServer(http.Config{
		Address:      conf.HTTP.Address,
		GraceTimeout: conf.App.GraceTimeout,
	}, obs.metrics.RegisterEndpoint())
	if err != nil {
		return err
	}
	return server.Serve(ctx)
}
