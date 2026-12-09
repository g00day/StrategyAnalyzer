package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const validAPIToken = "TestToken1111"

type CreateTradeMessage struct {
	Type      string          `json:"type"`
	RequestID string          `json:"request_id"`
	Payload   json.RawMessage `json:"payload"`
}

// Payload for TRADE_OPEN query
type TradeOpenPayload struct {
	OpenedAt time.Time `json:"opened_at"`
}

// Base outgoin message for TRADE_CREATED
type TradeCreatedOutgoingMessage struct {
	Type      string      `json:"type"`
	RequestID string      `json:"request_id"`
	Payload   interface{} `json:"payload"`
}

// Payload for response TRADE_CREATED
type TradeCreatedPayload struct {
	TradeID string `json:"trade_id"`
	Status  string `json:"status"`
}

type ErrorPayload struct {
	Message string `json:"message"`
}

// initialize websocket updater
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// special utility that grabs authorization token directily from request
// containing "Bearer" prefix and validates it
func isValidToken(r *http.Request) bool {
	var token string

	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	return token == validAPIToken
}

// utility that unmarshalls json into text and writes a message
// in websocket stream
func sendJSON(conn *websocket.Conn, msg TradeCreatedOutgoingMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return conn.WriteMessage(websocket.TextMessage, data)
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	// grab and validate API-token
	// in case if token is invalid send an unauthorized response
	if !isValidToken(r) {
		log.Println("The authorization token is invalid")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// initialize the connection to websocket upgrader
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error occured while updating:", err)
		return
	}
	defer conn.Close()

	for {

		// reading the message provided
		// - messageType: TextMessage, BinaryMessage etc.
		// - message: message itself
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("%v", err)
			} else {
				log.Println("client disconnected")
			}
			break
		}

		// Check if the message type is TextMessage and equals to ping
		// define a behavior for ping messages
		if messageType == websocket.TextMessage && string(message) == "ping" {
			log.Println("Received 'ping' text. Send 'pong'")
			err = conn.WriteMessage(websocket.TextMessage, []byte("pong"))
			if err != nil {
				log.Printf("failed to send websocket message: %v", err)
				break
			}
			continue
		}

		var req CreateTradeMessage
		if err := json.Unmarshal(message, &req); err != nil {
			log.Printf("Ошибка парсинга JSON: %v", err)
			_ = sendJSON(conn, TradeCreatedOutgoingMessage{
				Type:    "ERROR",
				Payload: ErrorPayload{Message: "Invalid JSON format"},
			})
			continue
		}

		switch req.Type {
		case "TRADE_OPEN":
			var payload TradeOpenPayload
			err := json.Unmarshal(req.Payload, &payload)
			if err != nil {
				log.Printf("failed to parse payload for TRADE_OPEN, %v", err)
				_ = sendJSON(conn, TradeCreatedOutgoingMessage{
					Type:      "ERROR",
					RequestID: req.RequestID,
					Payload:   ErrorPayload{Message: "Invalid TRADE_OPEN payload"},
				})
				continue
			}

			log.Printf("TRADE_OPEN (request_id=%s, opened_at=%s)", req.RequestID, payload.OpenedAt.Format(time.RFC3339))
			resp := TradeCreatedOutgoingMessage{
				Type:      "TRADE_CREATED",
				RequestID: req.RequestID,
				Payload: TradeCreatedPayload{
					TradeID: "111111",
					Status:  "OPEN",
				},
			}

			// send trade created response
			if err := sendJSON(conn, resp); err != nil {
				log.Println("Ошибка отправки TRADE_CREATED:", err)
			}

		default:
			log.Printf("Unknown type of message %s", req.Type)
			_ = sendJSON(conn, TradeCreatedOutgoingMessage{
				Type:      "ERROR",
				RequestID: req.RequestID,
				Payload:   ErrorPayload{Message: fmt.Sprintf("Unknown message type: %s", req.Type)},
			})

		}

	}
}

func main() {
	http.HandleFunc("/ws", wsHandler)

	addr := "localhost:8080"
	log.Printf("WebSocket-server running on ws://%s/ws", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("failed running the server:", err)
	}
}
