package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error occured while updating:", err)
		return
	}
	defer conn.Close()

	log.Printf("Client connected %s")

	for {

		messageType, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("%v", err)
			} else {
				log.Println("client disconnected")
			}
			break
		}

		if messageType == websocket.TextMessage && string(message) == "ping" {
			log.Println("Received 'ping' text. Send 'pong'")
			err = conn.WriteMessage(websocket.TextMessage, []byte("pong"))
			if err != nil {
				log.Printf("failed to send websocket message: %v", err)
				break
			}
		}

	}
}

func main() {
	http.HandleFunc("/ws", wsHandler)

	addr := "localhost:8080"
	log.Printf("WebSocket-сервер runned on ws://%s/ws", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("failed running the server:", err)
	}
}
