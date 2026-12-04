package main

import (
	"context"
	"log/slog"

	"github.com/distributed-programming-2026/lib/common/grpcx"

	appservice "explorer/internal/explorer/app"
	appquery "explorer/internal/explorer/app/query"
	"explorer/internal/explorer/config"
	domainservice "explorer/internal/explorer/domain/service"
	infraevent "explorer/internal/explorer/infra/event"
	"explorer/internal/explorer/infra/mysql/query"
)

type services struct {
	service      *appservice.Service
	queryService appquery.ExplorerQueryService
}

func newServices(_ config.Env, db *database, _ *slog.Logger, factory *infraevent.DispatcherFactory) (*services, grpcx.Connections, error) {
	return &services{
		service:      appservice.NewService(db.unit, &dispatcherFactory{factory: factory}),
		queryService: query.NewExplorerQueryService(db.unit),
	}, nil, nil
}

type dispatcherFactory struct {
	factory *infraevent.DispatcherFactory
}

func (f *dispatcherFactory) NewEventDispatcher(_ context.Context) domainservice.EventDispatcher {
	return infraevent.NewDispatcher(f.factory)
}

var _ appservice.DispatcherFactory = (*dispatcherFactory)(nil)
