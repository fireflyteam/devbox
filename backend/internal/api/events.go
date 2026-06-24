package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// WSClient represents a connected WebSocket client.
type WSClient struct {
	ID   string
	Send chan interface{}
}

// EventHub manages Server-Sent Events and WebSocket clients.
type EventHub struct {
	mu         sync.RWMutex
	sseClients map[uuid.UUID]chan []byte
	wsClients  map[string]*WSClient
	rooms      map[string]map[string]bool
}

// NewEventHub creates a new event hub.
func NewEventHub() *EventHub {
	return &EventHub{
		sseClients: make(map[uuid.UUID]chan []byte),
		wsClients:  make(map[string]*WSClient),
		rooms:      make(map[string]map[string]bool),
	}
}

// --- SSE ---

// Subscribe registers an SSE client and returns its channel.
func (h *EventHub) Subscribe() (uuid.UUID, chan []byte) {
	id := uuid.New()
	ch := make(chan []byte, 64)
	h.mu.Lock()
	h.sseClients[id] = ch
	h.mu.Unlock()
	return id, ch
}

// Unsubscribe removes an SSE client.
func (h *EventHub) Unsubscribe(id uuid.UUID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.sseClients[id]; ok {
		close(ch)
		delete(h.sseClients, id)
	}
}

// RegisterWSClient registers a WebSocket client.
func (h *EventHub) RegisterWSClient(id string) *WSClient {
	client := &WSClient{ID: id, Send: make(chan interface{}, 64)}
	h.mu.Lock()
	h.wsClients[id] = client
	h.mu.Unlock()
	return client
}

// UnregisterWSClient removes a WebSocket client and leaves all rooms.
func (h *EventHub) UnregisterWSClient(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if client, ok := h.wsClients[id]; ok {
		close(client.Send)
		delete(h.wsClients, id)
	}
	for room, members := range h.rooms {
		if members[id] {
			delete(members, id)
			if len(members) == 0 {
				delete(h.rooms, room)
			}
		}
	}
}

// JoinRoom adds a client to a room.
func (h *EventHub) JoinRoom(clientID, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[string]bool)
	}
	h.rooms[room][clientID] = true
}

// LeaveRoom removes a client from a room.
func (h *EventHub) LeaveRoom(clientID, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if members, ok := h.rooms[room]; ok {
		delete(members, clientID)
		if len(members) == 0 {
			delete(h.rooms, room)
		}
	}
}

// BroadcastToRoom sends a message to all clients in a room except the sender.
func (h *EventHub) BroadcastToRoom(room string, msg interface{}, senderID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	members, ok := h.rooms[room]
	if !ok {
		return
	}

	for clientID := range members {
		if clientID == senderID {
			continue
		}
		client, ok := h.wsClients[clientID]
		if !ok {
			continue
		}
		select {
		case client.Send <- msg:
		default:
		}
	}
}

// Broadcast sends an event to all SSE clients.
func (h *EventHub) Broadcast(event interface{}) {
	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, ch := range h.sseClients {
		select {
		case ch <- data:
		default:
		}
	}
}

// EventsHandler is the SSE endpoint.
func (s *Server) EventsHandler(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}
	_ = userID

	c.Response().Header().Set("Content-Type", "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")
	c.Response().WriteHeader(http.StatusOK)

	id, ch := s.eventHub.Subscribe()
	defer s.eventHub.Unsubscribe(id)

	fmt.Fprintf(c.Response(), ":ok\n\n")
	c.Response().Flush()

	for {
		select {
		case <-c.Request().Context().Done():
			return nil
		case data, ok := <-ch:
			if !ok {
				return nil
			}
			fmt.Fprintf(c.Response(), "data: %s\n\n", data)
			c.Response().Flush()
		}
	}
}

func (s *Server) broadcastEvent(event interface{}) {
	if s.eventHub != nil {
		s.eventHub.Broadcast(event)
	}
}

func (s *Server) broadcastToFileRoom(fileID string, event interface{}) {
	if s.eventHub != nil {
		s.eventHub.BroadcastToRoom("file:"+fileID, event, "")
	}
}
