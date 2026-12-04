package main

import (
	"context"
	"log/slog"
	"net/http"

	"uuid"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	appservice "cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
	"cinemareg/internal/cinemareg/config"
	domainservice "cinemareg/internal/cinemareg/domain/service"
	infraaccount "cinemareg/internal/cinemareg/infra/account"
	infraevent "cinemareg/internal/cinemareg/infra/event"
	"cinemareg/internal/cinemareg/infra/metadata"
	"cinemareg/internal/cinemareg/infra/mysql/query"
)

type services struct {
	service      *appservice.Service
	queryService appquery.MovieQueryService
}

func newServices(conf config.Env, db *database, logger *slog.Logger, factory *infraevent.DispatcherFactory) (*services, grpcx.Connections, error) {
	var conns grpcx.Connections
	accountConn, err := conns.Dial(conf.Account.GRPCAddress)
	if err != nil {
		return nil, nil, err
	}
	accounts := infraaccount.NewClient(accountConn, conf.Account.Timeout)
	return &services{
		service:      appservice.NewService(db.unit, &dispatcherFactory{factory: factory}, newMetadataProvider(conf, logger), accountProvider{inner: accounts}),
		queryService: query.NewMovieQueryService(db.unit),
	}, conns, nil
}

type accountProvider struct {
	inner infraaccount.Provider
}

func (p accountProvider) GetInfo(ctx context.Context, accountID uuid.UUID) (appservice.AccountInfo, error) {
	info, err := p.inner.GetInfo(ctx, accountID)
	if err != nil {
		return appservice.AccountInfo{}, err
	}
	return appservice.AccountInfo{Email: info.Email, Name: info.Name}, nil
}

func newMetadataProvider(conf config.Env, logger *slog.Logger) appservice.MetadataProvider {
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
