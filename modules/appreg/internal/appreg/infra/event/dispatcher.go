package event

import (
	"context"
	"fmt"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"google.golang.org/protobuf/proto"
)

type Dispatcher struct {
	producer   string
	dispatcher event.Dispatcher
}

func NewDispatcher(producer string, dispatcher event.Dispatcher) *Dispatcher {
	return &Dispatcher{
		producer:   producer,
		dispatcher: dispatcher,
	}
}

func (d *Dispatcher) Dispatch(ctx context.Context, message proto.Message) error {
	envelope, err := event.New(ctx, d.producer, string(message.ProtoReflect().Type().Descriptor().Name()), message)
	if err != nil {
		return fmt.Errorf("create envelope: %w", err)
	}
	return d.dispatcher.Dispatch(ctx, envelope)
}
