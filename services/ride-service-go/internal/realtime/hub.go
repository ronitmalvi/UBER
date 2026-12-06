// Package realtime pushes live ride updates to riders and drivers over
// WebSocket. Connections live in memory, so with several ride-service
// instances you will need a shared channel (e.g. Redis pub/sub) in front of
// the hub; a single instance works as is.
package realtime

import (
	"encoding/json"
	"sync"

	"github.com/ronitmalvi/UBER/ride-service-go/internal/auth"
)

// Audience identifies who a connection belongs to.
// Riders are keyed by user ID, drivers by driver profile ID.
type Audience struct {
	Role auth.Role
	ID   uint
}

func RiderAudience(riderID uint) Audience   { return Audience{Role: auth.RoleRider, ID: riderID} }
func DriverAudience(driverID uint) Audience { return Audience{Role: auth.RoleDriver, ID: driverID} }

// Message is the JSON envelope sent to clients: {"type": "...", "data": {...}}.
type Message struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

const sendBuffer = 64

type client struct {
	audience Audience
	send     chan []byte
}

// Hub keeps the open connections and routes messages to them.
type Hub struct {
	mu      sync.RWMutex
	clients map[Audience]map[*client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[Audience]map[*client]struct{})}
}

func (h *Hub) register(audience Audience) *client {
	c := &client{audience: audience, send: make(chan []byte, sendBuffer)}

	h.mu.Lock()
	defer h.mu.Unlock()

	if h.clients[audience] == nil {
		h.clients[audience] = make(map[*client]struct{})
	}
	h.clients[audience][c] = struct{}{}
	return c
}

// unregister removes the client and closes its send channel. Safe to call twice.
func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	set := h.clients[c.audience]
	if _, ok := set[c]; !ok {
		return
	}
	delete(set, c)
	if len(set) == 0 {
		delete(h.clients, c.audience)
	}
	close(c.send)
}

// SendTo delivers msg to every connection of the audience (a user can be
// connected from several devices) and returns how many received it.
// A connection whose buffer is full is too slow and gets disconnected.
func (h *Hub) SendTo(audience Audience, msg Message) int {
	payload, err := json.Marshal(msg)
	if err != nil {
		return 0
	}

	var slow []*client
	delivered := 0

	h.mu.RLock()
	for c := range h.clients[audience] {
		select {
		case c.send <- payload:
			delivered++
		default:
			slow = append(slow, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range slow {
		h.unregister(c)
	}

	return delivered
}

// Connections returns the number of open connections (for metrics/tests).
func (h *Hub) Connections() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	n := 0
	for _, set := range h.clients {
		n += len(set)
	}
	return n
}
