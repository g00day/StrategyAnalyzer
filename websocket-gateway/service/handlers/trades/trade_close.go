package trades

import (
	"encoding/json"
	"log"
	"time"

	s "websocket-gateway/service"
)

// Payload for TRADE_ClOSE request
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
	var payload TradeClosePayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		log.Printf("failed to parse payload for TRADE_CLOSE: %v", err)
		return client.SendError(req.RequestID, "Invalid TRADE_CLOSE payload")
	}

	log.Printf("TRADE_CLOSE (request_id=%s, closed_at=%s)", req.RequestID, payload.ClosedAt.Format(time.RFC3339))

	resp := s.OutgoingWebsocketMessage{
		Type:      "TRADE_CLOSED_ACK",
		RequestID: req.RequestID,
		Payload: TradeClosedPayload{
			TradeID: payload.TradeID,
			Status:  "CLOSED",
		},
	}

	return client.SendJSON(resp)
}
