package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"

	s "websocket-gateway/service"
	handlers "websocket-gateway/service/handlers"
	"websocket-gateway/service/handlers/risks"
	trades "websocket-gateway/service/handlers/trades"
	middlewares "websocket-gateway/service/middlewares"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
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

		var req s.IncomingWebsocketMessage
		if err := json.Unmarshal(message, &req); err != nil {
			log.Printf("failed to parse JSON: %v", err)
			if err := client.SendError("", "Invalid JSON format"); err != nil {
				break
			}
			continue
		}

		switch req.Type {
		case "PING":

			if err := handlers.HandlePing(client, req); err != nil {
				// don't handle errors at ws-layer because they are being handled inside of HandlePing
				log.Printf("failed to send PING-PONG: %v", err)
				break
			}

		case "TRADE_OPEN":

			if err := trades.HandleTradeOpen(client, req); err != nil {
				// don't handle errors at ws-layer because they are being handled inside of HandleTradeOpen
				log.Printf("failed to send TRADE_CREATED: %v", err)
				break
			}

		case "TRADE_CLOSE":

			if err := trades.HandleTradeClose(client, req); err != nil {
				// don't handle errors at ws-layer because they are being handled inside of HandleTradeClose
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

func wsRisks(w http.ResponseWriter, r *http.Request) {
	// initialize the connection to websocket upgrader
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error occured while updating:", err)
		return
	}

	client := s.NewClient(conn)
	defer client.Close()

	// signal channel to stop background push stream when client disconnects
	done := make(chan struct{})
	defer close(done)

	// start one-way push stream in a separate goroutine
	go risks.StreamRisks(client, done)

	// read loop is required to detect client disconnection
	// and handle protocol-level Ping/Pong frames
	for {
		_, _, err := client.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(
				err,
				websocket.CloseNormalClosure,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure,
			) {
				log.Printf("risks stream unexpected close: %v", err)
			} else {
				log.Println("risks client disconnected")
			}
			break
		}
	}

}

func main() {
	http.HandleFunc("/ws", middlewares.AuthMiddleware(wsHandler))
	http.HandleFunc("/ws/risks", middlewares.AuthMiddleware(wsRisks))

	addr := "localhost:8080"
	log.Printf("WebSocket-server running on ws://%s/ws", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("failed running the server:", err)
	}
}
