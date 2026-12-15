package trades

import (
	"context"
	"encoding/json"
	"log"
	"time"

	s "websocket-gateway/service"
	"websocket-gateway/service/events"

	"github.com/google/uuid"
)

// Payload for TRADE_CLOSE request
type TradeClosePayload struct {
	TradeID  string    `json:"trade_id"`
	PnlAbs   float64   `json:"pnl_abs"`
	ClosedAt time.Time `json:"closed_at"`
}

// Payload for TRADE_CLOSED response
type TradeClosedPayload struct {
	TradeID string `json:"trade_id"`
	Status  string `json:"status"`
}

func HandleTradeClose(client *s.Client, req s.IncomingWebsocketMessage) error {
	if Producer == nil {
		log.Println("trade producer is not initialized")
		return client.SendError(req.RequestID, "Internal server error")
	}

	var payload TradeClosePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		log.Printf("failed to parse payload for TRADE_CLOSE: %v", err)
		return client.SendError(req.RequestID, "Invalid TRADE_CLOSE payload")
	}

	if payload.TradeID == "" {
		return client.SendError(req.RequestID, "trade_id is required")
	}

	tradeID, err := uuid.Parse(payload.TradeID)
	if err != nil {
		log.Printf("invalid trade_id format: %v", err)
		return client.SendError(req.RequestID, "Invalid trade_id format")
	}

	if payload.ClosedAt.IsZero() {
		payload.ClosedAt = time.Now().UTC()
	}

	pnlAbs := payload.PnlAbs

	event := events.TradeEvent{
		EventType:  events.EventTradeClosed, // "trade_closed"
		TradeID:    tradeID,
		StrategyID: client.StrategyID,
		PnlAbs:     &pnlAbs,
		Timestamp:  payload.ClosedAt,
	}

	if err := Producer.PublishTradeEvent(context.Background(), event); err != nil {
		log.Printf("failed to publish TRADE_CLOSE to redis: %v", err)
		return client.SendError(req.RequestID, "Failed to register trade close")
	}

	log.Printf("TRADE_CLOSE (request_id=%s, trade_id=%s, pnl_abs=%f, closed_at=%s)",
		req.RequestID, tradeID.String(), payload.PnlAbs, payload.ClosedAt.Format(time.RFC3339))

	resp := s.OutgoingWebsocketMessage{
		Type:      "TRADE_CLOSED_ACK",
		RequestID: req.RequestID,
		Payload: TradeClosedPayload{
			TradeID: tradeID.String(),
			Status:  "CLOSED",
		},
	}

	return client.SendJSON(resp)
}
