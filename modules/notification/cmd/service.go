package main

import (
	"context"
	"errors"
	"log/slog"

	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	"github.com/distributed-programming-2026/lib/observability/metrics"

	"notification/internal/notification/config"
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

	s, conns, err := newServices(conf, db)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, conns.Close())
	}()

	httpServer, err := newHTTPServer(logger, conf, obs, s.service)
	if err != nil {
		return err
	}

	grpcServer, err := newGRPCServer(logger, conf, obs, s.service)
	if err != nil {
		return err
	}

	errGroup, egCtx := errgroup.WithContext(ctx)
	errGroup.Go(func() error {
		return httpServer.Serve(egCtx)
	})
	errGroup.Go(func() error {
		return grpcServer.Serve(egCtx)
	})
	return errGroup.Wait()
}
