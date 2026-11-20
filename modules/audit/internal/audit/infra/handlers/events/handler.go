package events

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"uuid"

	"github.com/distributed-programming-2026/go-sdk/pkg/event"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/encoding/protowire"

	"audit/internal/audit/app"
)

const (
	envelopePayloadField = 6
	anyTypeURLField      = 1
	anyValueField        = 2
)

type handler struct {
	service *app.Service
}

func NewHandler(service *app.Service) event.Handler {
	return &handler{
		service: service,
	}
}

func (h *handler) Handle(ctx context.Context, envelope event.Envelope) error {
	id, err := uuid.Parse(envelope.ID())
	if err != nil {
		return errors.Wrapf(err, "invalid event id %q", envelope.ID())
	}
	payload, err := payloadJSON(envelope)
	if err != nil {
		return err
	}
	return h.service.Append(ctx, app.Event{
		ID:            id,
		Type:          envelope.Type(),
		Producer:      envelope.Producer(),
		OccurredAt:    envelope.OccurredAt(),
		CorrelationID: envelope.CorrelationID(),
		Payload:       payload,
	})
}

func payloadJSON(envelope event.Envelope) ([]byte, error) {
	typeURL, value, err := envelopePayload(envelope)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(struct {
		TypeURL string `json:"type_url"`
		Value   string `json:"value"`
	}{
		TypeURL: typeURL,
		Value:   base64.StdEncoding.EncodeToString(value),
	})
	if err != nil {
		return nil, errors.Wrap(err, "encode audit payload")
	}
	return encoded, nil
}

func envelopePayload(envelope event.Envelope) (typeURL string, value []byte, err error) {
	raw, err := envelope.Marshal()
	if err != nil {
		return "", nil, errors.Wrap(err, "marshal event envelope")
	}
	payload, err := messageField(raw, envelopePayloadField)
	if err != nil {
		return "", nil, errors.Wrap(err, "read event payload")
	}
	typeURLBytes, err := messageField(payload, anyTypeURLField)
	if err != nil {
		return "", nil, errors.Wrap(err, "read payload type url")
	}
	value, err = messageField(payload, anyValueField)
	if err != nil {
		return "", nil, errors.Wrap(err, "read payload value")
	}
	return string(typeURLBytes), value, nil
}

func messageField(raw []byte, number protowire.Number) ([]byte, error) {
	for len(raw) > 0 {
		field, typ, n := protowire.ConsumeTag(raw)
		if n < 0 {
			return nil, protowire.ParseError(n)
		}
		raw = raw[n:]
		if field == number && typ == protowire.BytesType {
			value, n := protowire.ConsumeBytes(raw)
			if n < 0 {
				return nil, protowire.ParseError(n)
			}
			return value, nil
		}
		n = protowire.ConsumeFieldValue(field, typ, raw)
		if n < 0 {
			return nil, protowire.ParseError(n)
		}
		raw = raw[n:]
	}
	return nil, nil
}
