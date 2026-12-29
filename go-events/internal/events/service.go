package events

import (
	"context"
	"errors"
	"regexp"
	"time"
)

type ReservationEvent struct {
	EventID  string `json:"eventId"`
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}
type PublishResult struct {
	Sequence  uint64 `json:"sequence"`
	Duplicate bool   `json:"duplicate"`
}

type Publisher interface {
	Publish(context.Context, ReservationEvent) (PublishResult, error)
}

var ErrInvalidEvent = errors.New("invalid reservation event")
var identifier = regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`)

type Service struct{ publisher Publisher }

func NewService(p Publisher) *Service { return &Service{publisher: p} }
func (s *Service) Submit(ctx context.Context, event ReservationEvent) (PublishResult, error) {
	if !identifier.MatchString(event.EventID) || !identifier.MatchString(event.SKU) || event.Quantity < 1 || event.Quantity > 100000 {
		return PublishResult{}, ErrInvalidEvent
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return s.publisher.Publish(ctx, event)
}
