package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/engineering-portfolio/go-events/internal/events"
	"github.com/nats-io/nats.go"
)

func main() {
	url := os.Getenv("NATS_URL")
	if url == "" {
		url = nats.DefaultURL
	}
	nc, err := nats.Connect(url, nats.Timeout(5*time.Second))
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		log.Fatal(err)
	}
	if err = events.EnsureStream(js); err != nil {
		log.Fatal(err)
	}
	sub, err := js.PullSubscribe(events.Subject, "reservation-notifications", nats.BindStream(events.Stream), nats.ManualAck(), nats.AckWait(30*time.Second))
	if err != nil {
		log.Fatal(err)
	}
	defer sub.Unsubscribe()
	stop, release := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer release()
	for stop.Err() == nil {
		msgs, err := sub.Fetch(1, nats.MaxWait(time.Second))
		if errors.Is(err, nats.ErrTimeout) {
			continue
		}
		if err != nil {
			log.Printf("fetch failed: %v", err)
			break
		}
		for _, msg := range msgs {
			var event events.ReservationEvent
			if err = json.Unmarshal(msg.Data, &event); err != nil {
				_ = msg.Term()
				continue
			}
			// Synthetic processing only; a real worker persists an idempotent side effect before ACK.
			log.Printf("processed reservation event %s (%s x%d)", event.EventID, event.SKU, event.Quantity)
			if err = msg.AckSync(); err != nil {
				log.Printf("ack failed: %v", err)
			}
		}
	}
}
