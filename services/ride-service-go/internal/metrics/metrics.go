// Package metrics exposes Prometheus metrics for the ride service:
// HTTP traffic, ride outcomes, time to find a driver, and live gauges.
// Prometheus scrapes them from GET /metrics.
package metrics

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

type Metrics struct {
	registry *prometheus.Registry

	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec

	rideStatus     *prometheus.CounterVec
	timeToAssign   prometheus.Histogram
	completedFares prometheus.Histogram
	expiredRides   prometheus.Counter
}

// Gauges are read when Prometheus scrapes, so they are always current.
type Gauges struct {
	AvailableDrivers func(ctx context.Context) (int64, error)
	LiveConnections  func() int
}

func New(g Gauges) *Metrics {
	reg := prometheus.NewRegistry()

	m := &Metrics{
		registry: reg,

		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP requests by method, route template and status code.",
		}, []string{"method", "route", "status"}),

		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency by method and route template.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		}, []string{"method", "route"}),

		rideStatus: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ride_status_changes_total",
			Help: "Ride state changes by new status (DRIVER_ASSIGNED, DRIVER_ARRIVED, STARTED, COMPLETED, CANCELLED).",
		}, []string{"status"}),

		timeToAssign: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "ride_time_to_assign_seconds",
			Help:    "Time from booking to a driver being assigned.",
			Buckets: []float64{0.1, 0.5, 1, 5, 10, 20, 30, 60, 120, 300},
		}),

		completedFares: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "ride_completed_fare",
			Help:    "Final fare of completed rides.",
			Buckets: []float64{80, 100, 150, 200, 300, 500, 800, 1200, 2000},
		}),

		expiredRides: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ride_expired_total",
			Help: "Rides cancelled by the dispatcher because no driver was found in time.",
		}),
	}

	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.httpRequests, m.httpDuration,
		m.rideStatus, m.timeToAssign, m.completedFares, m.expiredRides,
	)

	if g.AvailableDrivers != nil {
		reg.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "drivers_available",
			Help: "Drivers online, free and in the matching index right now.",
		}, func() float64 {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			n, err := g.AvailableDrivers(ctx)
			if err != nil {
				return -1 // visible in dashboards as "unknown", never a fake zero
			}
			return float64(n)
		}))
	}

	if g.LiveConnections != nil {
		reg.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "websocket_connections",
			Help: "Open live-update WebSocket connections.",
		}, func() float64 { return float64(g.LiveConnections()) }))
	}

	return m
}

// Middleware records every request. The route label is the route template
// (/rides/:id), never the raw path, so IDs cannot explode the number of series.
func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		if route == "/ws" || route == "/metrics" {
			return // long-lived socket / the scrape itself: latency is meaningless
		}

		method := c.Request.Method
		m.httpRequests.WithLabelValues(method, route, strconv.Itoa(c.Writer.Status())).Inc()
		m.httpDuration.WithLabelValues(method, route).Observe(time.Since(start).Seconds())
	}
}

// Register subscribes to ride events. Handlers never fail the publisher.
func (m *Metrics) Register(bus event.Bus) {
	bus.Subscribe(event.EventRideStatusChanged, func(ctx context.Context, e event.Event) error {
		changed, ok := e.(event.RideStatusChanged)
		if !ok {
			return nil
		}

		m.rideStatus.WithLabelValues(changed.Status).Inc()

		switch changed.Status {
		case "DRIVER_ASSIGNED":
			if !changed.RequestedAt.IsZero() && changed.At.After(changed.RequestedAt) {
				m.timeToAssign.Observe(changed.At.Sub(changed.RequestedAt).Seconds())
			}
		case "COMPLETED":
			if changed.FinalFare != nil {
				m.completedFares.Observe(*changed.FinalFare)
			}
		case "CANCELLED":
			if changed.CancelReason == model.CancelReasonNoDrivers {
				m.expiredRides.Inc()
			}
		}
		return nil
	})
}

// Handler serves the metrics. With a token set, Prometheus must send
// "Authorization: Bearer <token>" (scrape config: authorization.credentials).
func (m *Metrics) Handler(token string) http.Handler {
	h := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
	if token == "" {
		return h
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, got, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
}
