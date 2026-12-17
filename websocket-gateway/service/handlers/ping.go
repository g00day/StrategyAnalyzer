package trades

import (
	"context"
	"log"
	"time"

	s "websocket-gateway/service"
	"websocket-gateway/service/events"
	"websocket-gateway/service/handlers/trades"
)

func HandlePing(client *s.Client, req s.IncomingWebsocketMessage) error {
	if trades.Producer != nil {
		uptime := int64(time.Since(client.ConnectedAt).Seconds())
		event := events.TradeEvent{
			EventType:     events.EventStrategyHeartbeat,
			StrategyID:    client.StrategyID,
			UptimeSeconds: &uptime,
			Timestamp:     time.Now().UTC(),
		}

		if err := trades.Producer.PublishTradeEvent(context.Background(), event); err != nil {
			log.Printf("failed to publish strategy heartbeat: %v", err)
		}
	}

	resp := s.OutgoingWebsocketMessage{
		Type:      "PONG",
		RequestID: req.RequestID,
	}

	return client.SendJSON(resp)
}
