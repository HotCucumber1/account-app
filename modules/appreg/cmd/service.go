package main

import (
	"context"
	"log/slog"

	"github.com/urfave/cli/v3"
	"golang.org/x/sync/errgroup"

	appquery "appreg/internal/appreg/app/query"
	"appreg/internal/appreg/config"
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

	queryService := appquery.NewProductQueryService(registry)

	obs := newObservability(appID)

	httpServer, err := newHTTPServer(logger, conf, queryService, obs)
	if err != nil {
		return err
	}

	grpcServer, err := newGRPCServer(logger, conf, queryService, obs)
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
