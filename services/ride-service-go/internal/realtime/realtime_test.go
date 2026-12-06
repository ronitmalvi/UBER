package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/event"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/model"
)

const secret = "test-secret-test-secret-test-secret-1234"

type fakeDrivers map[uint]uint // user ID -> driver ID

func (f fakeDrivers) DriverIDForUser(userID uint) (uint, error) {
	if id, ok := f[userID]; ok {
		return id, nil
	}
	return 0, apperrors.ErrNotFound
}

type fakeRides struct{ byDriver, byRider map[uint]*model.Ride }

func (f fakeRides) ActiveRideForRider(id uint) (*model.Ride, error)  { return f.byRider[id], nil }
func (f fakeRides) ActiveRideForDriver(id uint) (*model.Ride, error) { return f.byDriver[id], nil }

func token(t *testing.T, userID string, role auth.Role) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, auth.Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    "uber-auth",
			Audience:  jwt.ClaimStrings{"uber-api"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

type setup struct {
	server *httptest.Server
	bus    *event.InMemoryBus
	hub    *Hub
}

func newSetup(t *testing.T) *setup {
	t.Helper()

	driverID := uint(7)
	ride := &model.Ride{RiderID: 100, DriverID: &driverID, Status: model.RideStarted}
	ride.ID = 55

	rides := fakeRides{
		byDriver: map[uint]*model.Ride{7: ride},
		byRider:  map[uint]*model.Ride{100: ride},
	}

	verifier, _ := auth.NewVerifier(secret, "uber-auth", "uber-api")
	hub := NewHub()
	bus := event.NewInMemoryBus()
	NewNotifier(hub, rides).Register(bus)

	server := httptest.NewServer(NewHandler(hub, verifier, fakeDrivers{500: 7}, rides))
	t.Cleanup(server.Close)

	return &setup{server: server, bus: bus, hub: hub}
}

func (s *setup) dial(t *testing.T, tok string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	url := "ws" + strings.TrimPrefix(s.server.URL, "http") + "/ws?token=" + tok
	return websocket.DefaultDialer.Dial(url, nil)
}

func read(t *testing.T, conn *websocket.Conn) Message {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var raw struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	}
	if err := conn.ReadJSON(&raw); err != nil {
		t.Fatalf("read: %v", err)
	}
	var data map[string]any
	_ = json.Unmarshal(raw.Data, &data)
	return Message{Type: raw.Type, Data: data}
}

func waitForConnections(t *testing.T, hub *Hub, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for hub.Connections() != n {
		if time.Now().After(deadline) {
			t.Fatalf("expected %d connections, have %d", n, hub.Connections())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestRejectsMissingOrBadToken(t *testing.T) {
	s := newSetup(t)

	for name, tok := range map[string]string{"missing": "", "garbage": "abc.def.ghi"} {
		_, resp, err := s.dial(t, tok)
		if err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s token: expected 401, got err=%v resp=%v", name, err, resp)
		}
	}
}

func TestDriverWithoutProfileIsForbidden(t *testing.T) {
	s := newSetup(t)
	_, resp, err := s.dial(t, token(t, "999", auth.RoleDriver))
	if err == nil || resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got err=%v resp=%v", err, resp)
	}
}

func TestHelloIncludesActiveRide(t *testing.T) {
	s := newSetup(t)

	conn, _, err := s.dial(t, token(t, "100", auth.RoleRider))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	hello := read(t, conn)
	data := hello.Data.(map[string]any)
	if hello.Type != TypeConnected || data["role"] != "RIDER" {
		t.Fatalf("unexpected hello %+v", hello)
	}
	active, _ := data["active_ride"].(map[string]any)
	if active == nil || active["ride_id"].(float64) != 55 || active["status"] != "STARTED" {
		t.Fatalf("expected active ride 55 in hello, got %+v", data["active_ride"])
	}
}

func TestStatusAndLocationReachTheRightPeople(t *testing.T) {
	s := newSetup(t)
	ctx := context.Background()

	rider, _, err := s.dial(t, token(t, "100", auth.RoleRider))
	if err != nil {
		t.Fatal(err)
	}
	defer rider.Close()

	driver, _, err := s.dial(t, token(t, "500", auth.RoleDriver))
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()

	other, _, err := s.dial(t, token(t, "101", auth.RoleRider))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()

	read(t, rider)
	read(t, driver)
	read(t, other)
	waitForConnections(t, s.hub, 3)

	driverID := uint(7)
	_ = s.bus.Publish(ctx, event.RideStatusChanged{RideID: 55, RiderID: 100, DriverID: &driverID, Status: "DRIVER_ARRIVED"})

	for name, conn := range map[string]*websocket.Conn{"rider": rider, "driver": driver} {
		msg := read(t, conn)
		data := msg.Data.(map[string]any)
		if msg.Type != TypeRideStatus || data["status"] != "DRIVER_ARRIVED" {
			t.Errorf("%s: unexpected %+v", name, msg)
		}
	}

	_ = s.bus.Publish(ctx, event.DriverLocationUpdated{DriverID: 7, Latitude: 28.61, Longitude: 77.21, OnTrip: true})
	// Off-trip pings must not be forwarded.
	_ = s.bus.Publish(ctx, event.DriverLocationUpdated{DriverID: 7, Latitude: 1, Longitude: 1, OnTrip: false})

	loc := read(t, rider)
	data := loc.Data.(map[string]any)
	if loc.Type != TypeDriverLocation || data["latitude"].(float64) != 28.61 || data["ride_id"].(float64) != 55 {
		t.Fatalf("unexpected location message %+v", loc)
	}

	// The unrelated rider received nothing.
	_ = other.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if _, _, err := other.ReadMessage(); err == nil {
		t.Fatal("unrelated rider must not receive updates")
	}
}

func TestDisconnectUnregisters(t *testing.T) {
	s := newSetup(t)

	conn, _, err := s.dial(t, token(t, "100", auth.RoleRider))
	if err != nil {
		t.Fatal(err)
	}
	read(t, conn)
	waitForConnections(t, s.hub, 1)

	_ = conn.Close()
	waitForConnections(t, s.hub, 0)
}

func TestSlowClientIsDropped(t *testing.T) {
	hub := NewHub()
	c := hub.register(RiderAudience(1))

	for i := 0; i < sendBuffer; i++ {
		if hub.SendTo(RiderAudience(1), Message{Type: "x"}) != 1 {
			t.Fatalf("message %d should be buffered", i)
		}
	}

	// Buffer full: the client is disconnected instead of blocking everyone.
	if hub.SendTo(RiderAudience(1), Message{Type: "x"}) != 0 {
		t.Fatal("expected no delivery to a full buffer")
	}
	if hub.Connections() != 0 {
		t.Fatal("slow client should be removed")
	}

	hub.unregister(c) // second unregister is a no-op
}
