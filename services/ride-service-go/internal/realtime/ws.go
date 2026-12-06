package realtime

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
	"github.com/ronitmalvi/UBER/ride-service-go/internal/utils"
)

const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = 25 * time.Second // must be < pongWait
	maxInbound = 1024             // clients only send control frames / small pings
)

// Handler serves GET /ws. Authenticate with "Authorization: Bearer <token>"
// or, for browsers (which cannot set headers on WebSocket), "?token=<token>".
type Handler struct {
	hub      *Hub
	verifier *auth.Verifier
	drivers  auth.DriverLookup
	rides    RideLookup
	upgrader websocket.Upgrader
}

func NewHandler(hub *Hub, verifier *auth.Verifier, drivers auth.DriverLookup, rides RideLookup) *Handler {
	return &Handler{
		hub:      hub,
		verifier: verifier,
		drivers:  drivers,
		rides:    rides,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			// Auth is by token, not cookies, so other origins cannot ride on
			// a user's session. Allow any origin (mobile apps, local files).
			CheckOrigin: func(*http.Request) bool { return true },
		},
	}
}

func tokenFrom(r *http.Request) string {
	if scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
		return strings.TrimSpace(token)
	}
	return r.URL.Query().Get("token")
}

func httpError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": message})
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	identity, err := h.verifier.Verify(tokenFrom(r))
	if err != nil {
		httpError(w, http.StatusUnauthorized, err.Error())
		return
	}

	// Work out who this is and what ride they are on, before upgrading,
	// so errors can still be returned as normal HTTP responses.
	var audience Audience
	var hello ConnectedPayload

	switch identity.Role {
	case auth.RoleRider:
		audience = RiderAudience(identity.UserID)
		ride, err := h.rides.ActiveRideForRider(identity.UserID)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "could not load active ride")
			return
		}
		hello.ActiveRide = payloadFromRide(ride)

	case auth.RoleDriver:
		driverID, err := h.drivers.DriverIDForUser(identity.UserID)
		if errors.Is(err, apperrors.ErrNotFound) {
			httpError(w, http.StatusForbidden, "create your driver profile first (POST /drivers)")
			return
		}
		if err != nil {
			httpError(w, http.StatusInternalServerError, "could not load driver profile")
			return
		}
		audience = DriverAudience(driverID)
		ride, err := h.rides.ActiveRideForDriver(driverID)
		if err != nil {
			httpError(w, http.StatusInternalServerError, "could not load active ride")
			return
		}
		hello.ActiveRide = payloadFromRide(ride)
	}

	hello.Role = string(audience.Role)
	hello.ID = audience.ID

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // the upgrader already replied with an HTTP error
	}

	c := h.hub.register(audience)

	// Queue the hello; the client sees it before (or right around) the first update.
	if payload, err := json.Marshal(Message{Type: TypeConnected, Data: hello}); err == nil {
		c.send <- payload
	}

	go writePump(conn, c)
	readPump(conn) // blocks until the client goes away
	h.hub.unregister(c)
}

// readPump discards inbound messages but keeps the connection alive and
// notices when the client disconnects.
func readPump(conn *websocket.Conn) {
	conn.SetReadLimit(maxInbound)
	_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				utils.L().Debug("websocket closed", zap.Error(err))
			}
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(pongWait))
	}
}

// writePump is the only goroutine that writes to the connection.
func writePump(conn *websocket.Conn, c *client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
