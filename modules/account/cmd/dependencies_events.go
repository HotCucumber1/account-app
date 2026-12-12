package main

import (
	"log/slog"

	"github.com/distributed-programming-2026/go-sdk/pkg/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	eventamqp "github.com/distributed-programming-2026/go-sdk/pkg/event/amqp"
	"github.com/distributed-programming-2026/go-sdk/pkg/event/outbox"
	"github.com/distributed-programming-2026/go-sdk/pkg/uow"

	"github.com/distributed-programming-2026/lib/common/xa"
	domainevent "github.com/distributed-programming-2026/lib/event"

	"account/internal/account/config"
)

func newDispatcher(logger *slog.Logger, conf config.Env, db *database, connection amqp.Connection, obs *observability) (event.Dispatcher, *outbox.Relay, error) {
	producer := connection.Producer(domainevent.DomainExchange(), nil, nil)
	transport, err := eventamqp.NewDispatcher(producer)
	if err != nil {
		return nil, nil, err
	}

	return outbox.Decorate(
		event.ChainDispatcher(transport, obs.metrics.DispatcherMiddleware(), event.DispatcherLogging(logger)),
		xa.LockableUnit(uow.NewLockableUnitOfWork(db.unit)),
		outbox.Config{
			Transport:   "rabbitmq",
			BatchSize:   conf.Relay.BatchSize,
			LockTimeout: conf.Relay.LockTimeout,
		},
	)
}
