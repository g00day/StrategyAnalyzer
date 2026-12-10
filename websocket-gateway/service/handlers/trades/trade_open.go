package trades

import (
	"encoding/json"
	"log"
	"time"

	s "websocket-gateway/service"
)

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
	var payload TradeOpenPayload
	if err := json.Unmarshal(req.Payload, &payload); err != nil {
		log.Printf("failed to parse payload for TRADE_OPEN: %v", err)
		return client.SendError(req.RequestID, "Invalid TRADE_OPEN payload")
	}

	log.Printf("TRADE_OPEN (request_id=%s, opened_at=%s)", req.RequestID, payload.OpenedAt.Format(time.RFC3339))

	resp := s.OutgoingWebsocketMessage{
		Type:      "TRADE_CREATED",
		RequestID: req.RequestID,
		Payload: TradeCreatedPayload{
			TradeID: "111111",
			Status:  "OPEN",
		},
	}

	return client.SendJSON(resp)
}
