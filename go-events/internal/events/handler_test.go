package events

import (
	"context"
	"errors"
	"github.com/labstack/echo/v4"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubPublisher struct {
	calls  int
	result PublishResult
	err    error
}

func (p *stubPublisher) Publish(_ context.Context, _ ReservationEvent) (PublishResult, error) {
	p.calls++
	return p.result, p.err
}
func request(p Publisher, body string) *httptest.ResponseRecorder {
	e := echo.New()
	Register(e, NewService(p))
	req := httptest.NewRequest(http.MethodPost, "/api/events/reservation", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	response := httptest.NewRecorder()
	e.ServeHTTP(response, req)
	return response
}
func TestReservationEvent(t *testing.T) {
	p := &stubPublisher{}
	valid := `{"eventId":"evt-42","sku":"DEMO-01","quantity":3}`
	if got := request(p, valid).Code; got != 202 {
		t.Fatalf("status=%d", got)
	}
	if p.calls != 1 {
		t.Fatal("not published")
	}
	p.result.Duplicate = true
	if got := request(p, valid).Code; got != 200 {
		t.Fatalf("duplicate status=%d", got)
	}
	p.err = errors.New("private broker detail")
	r := request(p, valid)
	if r.Code != 503 || strings.Contains(r.Body.String(), "private broker detail") {
		t.Fatalf("unsafe broker response: %s", r.Body.String())
	}
}
func TestValidationBeforePublishing(t *testing.T) {
	p := &stubPublisher{}
	for _, input := range []string{`{}`, `{"eventId":"evt","sku":"sku","quantity":0}`, `{"eventId":"bad id","sku":"sku","quantity":1}`} {
		if r := request(p, input); r.Code != 422 {
			t.Fatalf("body=%s status=%d", input, r.Code)
		}
	}
	if request(p, `{"bad"`).Code != 400 || p.calls != 0 {
		t.Fatal("invalid body reached publisher")
	}
}
