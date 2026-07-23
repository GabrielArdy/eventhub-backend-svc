// Package websocket is the Gateway's generic real-time fan-out — one
// route (GET /ws), one room-keyed broadcaster, no feature-specific logic
// here. Every feature (live seat map, check-in ticker, organizer
// dashboard) is just "publish JSON to a room string"; the room-naming
// convention (seatmap:<eventID>, checkin:<eventID>, dashboard:<eventID>)
// lives in bridge.go, the only place that knows about NATS subjects.
package websocket

import "sync"

// Hub is safe for concurrent use — Register/Unregister/Broadcast all lock
// briefly, never held across a network write (Broadcast hands off to each
// Client's own buffered channel, see client.go).
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[*Client]struct{})}
}

func (h *Hub) Register(room string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]struct{})
	}
	h.rooms[room][c] = struct{}{}
}

func (h *Hub) Unregister(room string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	clients, ok := h.rooms[room]
	if !ok {
		return
	}
	delete(clients, c)
	if len(clients) == 0 {
		delete(h.rooms, room)
	}
}

// Broadcast sends payload to every client currently subscribed to room. A
// client whose outbound buffer is full is dropped rather than allowed to
// block every other subscriber in the room — a slow/dead WebSocket peer
// shouldn't stall a live seat-map update for everyone else.
func (h *Hub) Broadcast(room string, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.rooms[room] {
		select {
		case c.send <- payload:
		default:
			go c.Close()
		}
	}
}
