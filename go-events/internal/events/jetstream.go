package events

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/nats-io/nats.go"
)

const Stream = "PORTFOLIO_RESERVATIONS"
const Subject = "portfolio.reservations.created"

// EnsureStream initializes a demo-only stream. Production provisioning belongs in infrastructure config.
func EnsureStream(js nats.JetStreamContext) error {
	_, err := js.StreamInfo(Stream)
	if err == nil {
		return nil
	}
	if !errors.Is(err, nats.ErrStreamNotFound) {
		return err
	}
	_, err = js.AddStream(&nats.StreamConfig{Name: Stream, Subjects: []string{Subject}, Storage: nats.FileStorage,
		Retention: nats.LimitsPolicy, MaxAge: 24 * time.Hour, Duplicates: 2 * time.Minute, MaxBytes: 64 * 1024 * 1024})
	return err
}

type JetStreamPublisher struct{ JS nats.JetStreamContext }

func (p JetStreamPublisher) Publish(ctx context.Context, event ReservationEvent) (PublishResult, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return PublishResult{}, err
	}
	ack, err := p.JS.Publish(Subject, payload, nats.MsgId(event.EventID), nats.Context(ctx))
	if err != nil {
		return PublishResult{}, err
	}
	return PublishResult{Sequence: ack.Sequence, Duplicate: ack.Duplicate}, nil
}
