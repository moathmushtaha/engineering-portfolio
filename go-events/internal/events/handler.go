package events

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Register(e *echo.Echo, service *Service) {
	e.GET("/health", func(c echo.Context) error { return c.JSON(http.StatusOK, map[string]string{"status": "ok"}) })
	e.POST("/api/events/reservation", func(c echo.Context) error {
		var event ReservationEvent
		r := c.Request()
		decoder := json.NewDecoder(http.MaxBytesReader(c.Response(), r.Body, 16*1024))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&event); err != nil {
			var large *http.MaxBytesError
			if errors.As(err, &large) {
				return c.JSON(413, map[string]string{"error": "body too large"})
			}
			return c.JSON(400, map[string]string{"error": "invalid JSON"})
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			return c.JSON(400, map[string]string{"error": "expected one JSON object"})
		}
		result, err := service.Submit(r.Context(), event)
		if errors.Is(err, ErrInvalidEvent) {
			return c.JSON(422, map[string]string{"error": "eventId, sku and positive quantity required"})
		}
		if err != nil {
			return c.JSON(503, map[string]string{"error": "queue unavailable"})
		}
		status := http.StatusAccepted
		if result.Duplicate {
			status = http.StatusOK
		}
		return c.JSON(status, result)
	})
}
