package trades

import (
	"context"
	"encoding/json"
	"log"
	"time"

	s "websocket-gateway/service"
	"websocket-gateway/service/events"
	redisadapter "websocket-gateway/service/redis"

	"github.com/google/uuid"
)

var Producer *redisadapter.TradeProducer

// Payload for TRADE_OPEN request
type TradeOpenPayload struct {
	OpenedAt time.Time `json:"opened_at"`
}

// Payload for TRADE_CREATED response
type TradeCreatedPayload struct {
	TradeID string `json:"trade_id"`
	Status  string `json:"status"`
}

func HandleTradeOpen(client *s.Client, req s.IncomingWebsocketMessage) error {
	if Producer == nil {
		log.Println("trade producer is not initialized")
		return client.SendError(req.RequestID, "Internal server error")
	}

	var payload TradeOpenPayload
	if len(req.Payload) > 0 {
		if err := json.Unmarshal(req.Payload, &payload); err != nil {
			log.Printf("failed to parse payload for TRADE_OPEN: %v", err)
			return client.SendError(req.RequestID, "Invalid TRADE_OPEN payload")
		}
	}

	if payload.OpenedAt.IsZero() {
		payload.OpenedAt = time.Now().UTC()
	}

	tradeID := uuid.New()

	event := events.TradeEvent{
		EventType:  events.EventTradeOpened, // "trade_opened"
		TradeID:    tradeID,
		StrategyID: client.StrategyID,
		Timestamp:  payload.OpenedAt,
	}

	if err := Producer.PublishTradeEvent(context.Background(), event); err != nil {
		log.Printf("failed to publish TRADE_OPEN to redis: %v", err)
		return client.SendError(req.RequestID, "Failed to register trade open")
	}

	log.Printf("TRADE_OPEN (request_id=%s, trade_id=%s, opened_at=%s)",
		req.RequestID, tradeID.String(), payload.OpenedAt.Format(time.RFC3339))

	resp := s.OutgoingWebsocketMessage{
		Type:      "TRADE_CREATED",
		RequestID: req.RequestID,
		Payload: TradeCreatedPayload{
			TradeID: tradeID.String(),
			Status:  "OPEN",
		},
	}

	return client.SendJSON(resp)
}
