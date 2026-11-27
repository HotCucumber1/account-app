package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/logging"
	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	domainevent "github.com/distributed-programming-2026/lib/event"

	"appreg/internal/appreg/app"
	appquery "appreg/internal/appreg/app/query"
	"appreg/internal/appreg/config"
	eventinfra "appreg/internal/appreg/infra/event"
	registrypkg "appreg/internal/appreg/registry"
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
	registry, err := registrypkg.Load(conf.Registry.Path)
	if err != nil {
		return err
	}
	logger.Info("product registry loaded", slog.Int("products", len(registry.List())))

	connection := newConnection(logger, conf)
	defer func() {
		err = errors.Join(err, connection.Stop())
	}()

	err = connection.Start()
	if err != nil {
		return err
	}

	transport, err := eventamqp.NewDispatcher(connection.Producer(domainevent.DomainExchange(), nil, nil))
	if err != nil {
		return err
	}
	dispatcher := eventinfra.NewDispatcher(appID, transport)
	svc := app.NewService(registry, dispatcher)
	queryService := appquery.NewProductQueryService(registry)

	httpServer, err := newHTTPServer(logger, conf, queryService)
	if err != nil {
		return err
	}

	grpcServer, err := newGRPCServer(logger, conf, queryService)
	if err != nil {
		return err
	}

	errGroup, egCtx := errgroup.WithContext(ctx)
	errGroup.Go(func() error {
		return syncProducts(egCtx, logger, svc, conf.Registry.SyncInterval)
	})
	errGroup.Go(func() error {
		return httpServer.Serve(egCtx)
	})
	errGroup.Go(func() error {
		return grpcServer.Serve(egCtx)
	})
	return errGroup.Wait()
}

func syncProducts(ctx context.Context, logger *slog.Logger, svc *app.Service, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		err := svc.PublishSnapshot(ctx)
		if err == nil {
			logger.Info("product snapshot published")
			return nil
		}
		if ctx.Err() != nil {
			return nil
		}
		logger.Error("product snapshot publication failed; will retry", logging.Error(err))

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
