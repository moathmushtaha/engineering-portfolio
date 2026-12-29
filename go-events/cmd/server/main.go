package main

import (
	"log"
	"os"
	"time"

	"example.com/engineering-portfolio/go-events/internal/events"
	"github.com/labstack/echo/v4"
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
	e := echo.New()
	events.Register(e, events.NewService(events.JetStreamPublisher{JS: js}))
	e.Server.ReadHeaderTimeout = 5 * time.Second
	e.Server.ReadTimeout = 10 * time.Second
	e.Server.WriteTimeout = 10 * time.Second
	log.Fatal(e.Start("127.0.0.1:8081"))
}
