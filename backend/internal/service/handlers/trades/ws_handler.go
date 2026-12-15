package trades

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	s "websocket-gateway/service"
	"websocket-gateway/service/events"
	redisadapter "websocket-gateway/service/redis"

	"github.com/google/uuid"
)

// Producer инициализируется в main.go при старте websocket-gateway
var Producer *redisadapter.TradeProducer

// Временный fallback-ID на период разработки до подключения AuthMiddleware
var fallbackStrategyID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

type TradeClosePayload struct {
	TradeID string   `json:"trade_id"`
	PnlAbs  *float64 `json:"pnl_abs"`
}

func resolveStrategyID(client *s.Client) uuid.UUID {
	// Раскомментируйте следующую строку, когда добавите поле StrategyID uuid.UUID в s.Client:
	// if client.StrategyID != uuid.Nil { return client.StrategyID }
	return fallbackStrategyID
}

func HandleTradeOpen(client *s.Client, req s.IncomingWebsocketMessage) error {
	if Producer == nil {
		_ = client.SendError(req.RequestID, "Trade producer is not initialized")
		return fmt.Errorf("trade producer is nil")
	}

	tradeID := uuid.New()
	strategyID := resolveStrategyID(client)

	event := events.TradeEvent{
		EventType:  events.EventTradeOpened, // "trade_opened"
		TradeID:    tradeID,
		StrategyID: strategyID,
		Timestamp:  time.Now().UTC(),
	}

	if err := Producer.PublishTradeEvent(context.Background(), event); err != nil {
		_ = client.SendError(req.RequestID, "Failed to process trade open")
		return fmt.Errorf("publish trade open: %w", err)
	}

	return client.SendSuccess(req.RequestID, "TRADE_CREATED", map[string]interface{}{
		"trade_id": tradeID.String(),
	})
}

func HandleTradeClose(client *s.Client, req s.IncomingWebsocketMessage) error {
	if Producer == nil {
		_ = client.SendError(req.RequestID, "Trade producer is not initialized")
		return fmt.Errorf("trade producer is nil")
	}

	var payload TradeClosePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		_ = client.SendError(req.RequestID, "Invalid trade close payload")
		return fmt.Errorf("unmarshal trade close payload: %w", err)
	}

	if payload.TradeID == "" {
		_ = client.SendError(req.RequestID, "trade_id is required")
		return fmt.Errorf("missing trade_id")
	}

	tradeID, err := uuid.Parse(payload.TradeID)
	if err != nil {
		_ = client.SendError(req.RequestID, "Invalid trade_id UUID format")
		return fmt.Errorf("parse trade_id: %w", err)
	}

	strategyID := resolveStrategyID(client)

	event := events.TradeEvent{
		EventType:  events.EventTradeClosed, // "trade_closed"
		TradeID:    tradeID,
		StrategyID: strategyID,
		PnlAbs:     payload.PnlAbs,
		Timestamp:  time.Now().UTC(),
	}

	if err := Producer.PublishTradeEvent(context.Background(), event); err != nil {
		_ = client.SendError(req.RequestID, "Failed to process trade close")
		return fmt.Errorf("publish trade close: %w", err)
	}

	return client.SendSuccess(req.RequestID, "TRADE_CLOSED", map[string]interface{}{
		"trade_id": tradeID.String(),
	})
}
