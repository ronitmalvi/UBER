package metrics

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

func scrape(t *testing.T, h http.Handler, token string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	body, _ := io.ReadAll(rec.Body)
	return rec.Code, string(body)
}

func hasLine(body, prefix string) bool {
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

func TestRideEventsBecomeMetrics(t *testing.T) {
	m := New(Gauges{})
	bus := event.NewInMemoryBus()
	m.Register(bus)

	ctx := context.Background()
	booked := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	fare := 312.5

	_ = bus.Publish(ctx, event.RideStatusChanged{Status: "DRIVER_ASSIGNED", RequestedAt: booked, At: booked.Add(3 * time.Second)})
	_ = bus.Publish(ctx, event.RideStatusChanged{Status: "COMPLETED", FinalFare: &fare})
	_ = bus.Publish(ctx, event.RideStatusChanged{Status: "CANCELLED", CancelReason: model.CancelReasonNoDrivers})
	_ = bus.Publish(ctx, event.RideStatusChanged{Status: "CANCELLED", CancelReason: "changed plans"})

	_, body := scrape(t, m.Handler(""), "")

	for _, want := range []string{
		`ride_status_changes_total{status="DRIVER_ASSIGNED"} 1`,
		`ride_status_changes_total{status="COMPLETED"} 1`,
		`ride_status_changes_total{status="CANCELLED"} 2`,
		`ride_expired_total 1`,
		`ride_time_to_assign_seconds_sum 3`,
		`ride_time_to_assign_seconds_bucket{le="5"} 1`,
		`ride_time_to_assign_seconds_bucket{le="1"} 0`,
		`ride_completed_fare_sum 312.5`,
		`go_goroutines`,
	} {
		if !hasLine(body, want) {
			t.Errorf("missing %q in metrics output", want)
		}
	}
}

func TestGaugesAreReadOnScrape(t *testing.T) {
	drivers := int64(4)
	m := New(Gauges{
		AvailableDrivers: func(context.Context) (int64, error) { return drivers, nil },
		LiveConnections:  func() int { return 7 },
	})

	_, body := scrape(t, m.Handler(""), "")
	if !hasLine(body, "drivers_available 4") || !hasLine(body, "websocket_connections 7") {
		t.Fatalf("unexpected gauges:\n%s", body)
	}

	drivers = 9
	if _, body = scrape(t, m.Handler(""), ""); !hasLine(body, "drivers_available 9") {
		t.Fatal("gauge should reflect the current value at scrape time")
	}
}

func TestBrokenGaugeReportsUnknown(t *testing.T) {
	m := New(Gauges{
		AvailableDrivers: func(context.Context) (int64, error) { return 0, errors.New("redis down") },
	})
	if _, body := scrape(t, m.Handler(""), ""); !hasLine(body, "drivers_available -1") {
		t.Fatal("a failed lookup must show -1, not a misleading 0")
	}
}

func TestMetricsToken(t *testing.T) {
	h := New(Gauges{}).Handler("s3cret")

	if code, _ := scrape(t, h, ""); code != http.StatusUnauthorized {
		t.Errorf("no token: expected 401, got %d", code)
	}
	if code, _ := scrape(t, h, "wrong"); code != http.StatusUnauthorized {
		t.Errorf("wrong token: expected 401, got %d", code)
	}
	if code, _ := scrape(t, h, "s3cret"); code != http.StatusOK {
		t.Errorf("right token: expected 200, got %d", code)
	}
}
