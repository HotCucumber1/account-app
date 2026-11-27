package main

import (
	"context"
	"log/slog"
	"net/http"

	appservice "cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
	"cinemareg/internal/cinemareg/config"
	domainservice "cinemareg/internal/cinemareg/domain/service"
	infraevent "cinemareg/internal/cinemareg/infra/event"
	"cinemareg/internal/cinemareg/infra/metadata"
	"cinemareg/internal/cinemareg/infra/mysql/query"
)

type services struct {
	service      *appservice.Service
	queryService appquery.MovieQueryService
}

func newServices(db *database, conf config.Env, logger *slog.Logger, factory *infraevent.DispatcherFactory) *services {
	return &services{
		service:      appservice.NewService(db.unit, &dispatcherFactory{factory: factory}, newMetadataProvider(conf, logger)),
		queryService: query.NewMovieQueryService(db.unit),
	}
}

func newMetadataProvider(conf config.Env, logger *slog.Logger) domainservice.MetadataProvider {
	if conf.Metadata.Provider != "tmdb" {
		return nil
	}
	provider := metadata.NewTMDBProvider(metadata.Config{
		APIKey:        conf.Metadata.APIKey,
		BaseURL:       conf.Metadata.BaseURL,
		Timeout:       conf.Metadata.Timeout,
		CacheTTL:      conf.Metadata.CacheTTL,
		RatePerSecond: conf.Metadata.RatePerSecond,
	}, &http.Client{Timeout: conf.Metadata.Timeout}, metadataLogger{logger: logger})
	if provider == nil {
		logger.WarnContext(context.Background(), "metadata provider disabled: API key is not set; only manual input is available")
	}
	return provider
}

type metadataLogger struct {
	logger *slog.Logger
}

func (l metadataLogger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.logger.WarnContext(ctx, msg, args...)
}

type dispatcherFactory struct {
	factory *infraevent.DispatcherFactory
}

func (f *dispatcherFactory) NewEventDispatcher(_ context.Context) domainservice.EventDispatcher {
	return infraevent.NewDispatcher(f.factory)
}

var _ appservice.DispatcherFactory = (*dispatcherFactory)(nil)
