package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"

	s "websocket-gateway/service"
	"websocket-gateway/service/events"
	handlers "websocket-gateway/service/handlers"
	"websocket-gateway/service/handlers/risks"
	trades "websocket-gateway/service/handlers/trades"
	middlewares "websocket-gateway/service/middlewares"

	redisadapter "websocket-gateway/service/redis"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	strategyID, ok := r.Context().Value(middlewares.StrategyIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// initialize the connection to websocket upgrader
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error occured while updating:", err)
		return
	}

	log.Printf("client connected for strategy: %s", strategyID)

	client := s.NewClient(conn, strategyID)

	_ = trades.Producer.PublishTradeEvent(context.Background(), events.TradeEvent{
		EventType:  events.EventStrategyOnline,
		StrategyID: strategyID,
		Timestamp:  client.ConnectedAt,
	})

	defer func() {
		uptime := int64(time.Since(client.ConnectedAt).Seconds())
		_ = trades.Producer.PublishTradeEvent(context.Background(), events.TradeEvent{
			EventType:     events.EventStrategyOffline,
			StrategyID:    strategyID,
			UptimeSeconds: &uptime,
			Timestamp:     time.Now().UTC(),
		})
		client.Close()
	}()

	for {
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
				log.Printf("failed to send PING-PONG: %v", err)
				break
			}

		case "TRADE_OPEN":
			if err := trades.HandleTradeOpen(client, req); err != nil {
				log.Printf("failed to send TRADE_CREATED: %v", err)
				break
			}

		case "TRADE_CLOSE":
			if err := trades.HandleTradeClose(client, req); err != nil {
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
	strategyID, ok := r.Context().Value(middlewares.StrategyIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// initialize the connection to websocket upgrader
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("error occured while updating:", err)
		return
	}

	log.Printf("risks client connected for strategy: %s", strategyID)

	client := s.NewClient(conn, strategyID)
	defer client.Close()

	// signal channel to stop background push stream when client disconnects
	done := make(chan struct{})
	defer close(done)

	// start one-way push stream in a separate goroutine
	go risks.StreamRisks(client, done)

	// read loop is required to detect client disconnection
	// and handle RISK_ACK confirmations from the bot
	for {
		messageType, message, err := client.ReadMessage()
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

		if messageType != websocket.TextMessage {
			continue
		}

		var req s.IncomingWebsocketMessage
		if err := json.Unmarshal(message, &req); err != nil {
			log.Printf("risks stream invalid JSON: %v", err)
			continue
		}

		if req.Type == "RISK_ACK" {
			var ackPayload struct {
				EventID string `json:"event_id"`
			}
			if err := json.Unmarshal(req.Payload, &ackPayload); err == nil {
				if eventUUID, err := uuid.Parse(ackPayload.EventID); err == nil && trades.Producer != nil {
					_ = trades.Producer.PublishTradeEvent(context.Background(), events.TradeEvent{
						EventType:  events.EventRiskAlertAck,
						TradeID:    eventUUID,
						StrategyID: client.StrategyID,
						Timestamp:  time.Now().UTC(),
					})
					log.Printf("risk alert %s acknowledged by strategy %s", eventUUID, client.StrategyID)
				}
			}
		}
	}
}

func main() {
	middlewares.BackendBaseURL = "http://localhost:8081"

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	defer rdb.Close()

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}

	trades.Producer = &redisadapter.TradeProducer{Client: rdb}
	risks.RedisClient = rdb

	http.HandleFunc("/ws", middlewares.AuthMiddleware(wsHandler))
	http.HandleFunc("/ws/risks", middlewares.AuthMiddleware(wsRisks))

	addr := "localhost:8080"
	log.Printf("WebSocket-server running on ws://%s/ws", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal("failed running the server:", err)
	}
}
