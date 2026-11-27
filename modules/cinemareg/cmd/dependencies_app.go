package main

import (
	"context"

	appservice "cinemareg/internal/cinemareg/app"
	appquery "cinemareg/internal/cinemareg/app/query"
	domainservice "cinemareg/internal/cinemareg/domain/service"
	infraevent "cinemareg/internal/cinemareg/infra/event"
	"cinemareg/internal/cinemareg/infra/mysql/query"
)

type services struct {
	service      *appservice.Service
	queryService appquery.MovieQueryService
}

func newServices(db *database, factory *infraevent.DispatcherFactory) *services {
	return &services{
		service:      appservice.NewService(db.unit, &dispatcherFactory{factory: factory}),
		queryService: query.NewMovieQueryService(db.unit),
	}
}

type dispatcherFactory struct {
	factory *infraevent.DispatcherFactory
}

func (f *dispatcherFactory) NewEventDispatcher(_ context.Context) domainservice.EventDispatcher {
	return infraevent.NewDispatcher(f.factory)
}

var _ appservice.DispatcherFactory = (*dispatcherFactory)(nil)
