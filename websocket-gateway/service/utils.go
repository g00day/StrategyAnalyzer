package service

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// General structure used to handle all incoming ws-messages
// keeps Payload as raw JSON for delayed unmarshalling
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

// Thread-safe wrapper for websocket.Conn
// prevents concurrent writes panic using mutex
type Client struct {
	conn        *websocket.Conn
	mu          sync.Mutex
	StrategyID  uuid.UUID
	ConnectedAt time.Time
}

// Client constructor
func NewClient(conn *websocket.Conn, strategyID uuid.UUID) *Client {
	return &Client{
		conn:        conn,
		StrategyID:  strategyID,
		ConnectedAt: time.Now().UTC(),
	}
}

// Client helper that safely writes plain text message
// into websocket stream
func (c *Client) SendText(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.WriteMessage(websocket.TextMessage, []byte(text))
}

// Client helper that unmarshalls json into text and writes a message
// in websocket stream
func (c *Client) SendJSON(msg OutgoingWebsocketMessage) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.conn.WriteJSON(msg)
}

// Client helper that wraps error message into standard ERROR
// outgoing payload and sends it to client
func (c *Client) SendError(requestID, errMsg string) error {
	return c.SendJSON(OutgoingWebsocketMessage{
		Type:      "ERROR",
		RequestID: requestID,
		Payload:   ErrorPayload{Message: errMsg},
	})
}

// Wrapper for reading incoming messages from underlying connection
func (c *Client) ReadMessage() (int, []byte, error) {
	return c.conn.ReadMessage()
}

// Wrapper for closing underlying websocket connection
func (c *Client) Close() error {
	return c.conn.Close()
}
