package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"

	s "websocket-gateway/service"
	trades "websocket-gateway/service/handlers/trades"
)

const validAPIToken = "TestToken1111"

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
	if strings.HasPrefix(authHeader, "Bearer ") {
		token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	return token == validAPIToken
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

	client := s.NewClient(conn)
	defer client.Close()

	for {

		// reading the message provided
		// - messageType: TextMessage, BinaryMessage etc.
		// - message: message itself
		messageType, message, err := client.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("%v", err)
			} else {
				log.Println("client disconnected")
			}
			break
		}

		if messageType != websocket.TextMessage {
			continue
		}

		// Check if the message type is TextMessage and equals to ping
		// define a behavior for ping messages
		if string(message) == "ping" {
			log.Println("Received 'ping' text. Send 'pong'")
			if err := client.SendText("pong"); err != nil {
				log.Printf("failed to send pong: %v", err)
				break
			}
			continue
		}

		var req s.IncomingWebsocketMessage
		if err := json.Unmarshal(message, &req); err != nil {
			log.Printf("failed to parse JSON: %v", err)
			if err := client.SendError("", "Invalid JSON format"); err != nil {
				break
			}
			continue
		}

		switch req.Type {
		case "TRADE_OPEN":

			if err := trades.HandleTradeOpen(client, req); err != nil {
				// don't handle errors because they are being handled inside of HandleTradeOpen
				log.Printf("failed to send TRADE_CREATED: %v", err)
				break
			}

		case "TRADE_CLOSE":

			if err := trades.HandleTradeClose(client, req); err != nil {
				// don't handle errors because they are being handled inside of HandleTradeClose
				log.Printf("failed to send TRADE_CLOSE: %v", err)
				break
			}

		default:
			log.Printf("Unknown type of message: %s", req.Type)
			if err := client.SendError(req.RequestID, fmt.Sprintf("Unknown message type: %s", req.Type)); err != nil {
				break
			}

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
