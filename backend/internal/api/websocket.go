package api

import (
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// WebSocketMessage is a client-to-server or server-to-client message.
type WebSocketMessage struct {
	Type    string                 `json:"type"`
	Room    string                 `json:"room,omitempty"`
	Payload map[string]interface{} `json:"payload,omitempty"`
}

// WebSocketHandler upgrades HTTP to WebSocket and manages rooms.
func (s *Server) WebSocketHandler(c echo.Context) error {
	userID, ok := GetUserID(c)
	if !ok {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	}

	ws, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}
	defer ws.Close()

	client := s.eventHub.RegisterWSClient(userID.String())
	defer s.eventHub.UnregisterWSClient(client.ID)

	go func() {
		for msg := range client.Send {
			if err := ws.WriteJSON(msg); err != nil {
				return
			}
		}
	}()

	for {
		var msg WebSocketMessage
		if err := ws.ReadJSON(&msg); err != nil {
			break
		}

		switch msg.Type {
		case "join":
			if msg.Room != "" {
				s.eventHub.JoinRoom(client.ID, msg.Room)
				s.eventHub.BroadcastToRoom(msg.Room, WebSocketMessage{
					Type: "presence",
					Payload: map[string]interface{}{
						"event":   "joined",
						"user_id": userID.String(),
						"room":    msg.Room,
					},
				}, client.ID)
			}
		case "leave":
			if msg.Room != "" {
				s.eventHub.LeaveRoom(client.ID, msg.Room)
			}
		case "typing":
			if msg.Room != "" {
				s.eventHub.BroadcastToRoom(msg.Room, WebSocketMessage{
					Type: "typing",
					Payload: map[string]interface{}{
						"user_id": userID.String(),
						"room":    msg.Room,
					},
				}, client.ID)
			}
		}
	}

	return nil
}
