package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/distributed-programming-2026/lib/observability/metrics"

	"cinemareg/internal/cinemareg/config"
	eventinfra "cinemareg/internal/cinemareg/infra/event"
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

	connection := newConnection(logger, conf)
	defer func() {
		err = errors.Join(err, connection.Stop())
	}()

	dispatcher, relay, err := newDispatcher(logger, conf, db, connection, obs)
	if err != nil {
		return err
	}

	err = connection.Start()
	if err != nil {
		return err
	}

	dispatcherFactory := eventinfra.NewDispatcherFactory(appID, dispatcher)
	svc, conns, err := newServices(conf, db, logger, dispatcherFactory)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, conns.Close())
	}()
	httpServer, err := newHTTPServer(logger, conf, obs, svc)
	if err != nil {
		return err
	}

	grpcServer, err := newGRPCServer(logger, conf, obs, svc)
	if err != nil {
		return err
	}

	errGroup, egCtx := errgroup.WithContext(ctx)
	if conf.Observ.MetricsEnabled {
		watcher := metrics.NewOutboxWatcher(obs.metrics.Registry(), db.db, conf.Observ.OutboxWatchInterval, logger, appID)
		errGroup.Go(func() error {
			watcher.Run(egCtx)
			return nil
		})
	}
	errGroup.Go(func() error {
		return httpServer.Serve(egCtx)
	})
	errGroup.Go(func() error {
		return grpcServer.Serve(egCtx)
	})
	errGroup.Go(func() error {
		return runRelay(egCtx, logger, relay, conf.Relay, obs.relay)
	})
	return errGroup.Wait()
}
