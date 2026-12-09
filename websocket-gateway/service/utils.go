package service

import (
	"encoding/json"

	"github.com/gorilla/websocket"
)

// General structure used to handle all incoming ws-messages
type IncomingWebsocketMessage struct {
	Type      string          `json:"type"`
	RequestID string          `json:"request_id"`
	Payload   json.RawMessage `json:"payload"`
}

// General structure used to handle all outgoing ws-messages
type OutgoingWebsocketMessage struct {
	Type      string `json:"type"`
	RequestID string `json:"request_id,omitempty"`
	Payload   any    `json:"payload"`
}

// General structure that represents error specified payload
// in OutgoingWebsocketMessage
type ErrorPayload struct {
	Message string `json:"message"`
}

// utility that unmarshalls json into text and writes a message
// in websocket stream
func SendJSON(conn *websocket.Conn, msg OutgoingWebsocketMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return conn.WriteMessage(websocket.TextMessage, data)
}
