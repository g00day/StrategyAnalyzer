package trades

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"

	s "websocket-gateway/service"
)

// Payload for TRADE_OPEN query
type TradeOpenPayload struct {
	OpenedAt time.Time `json:"opened_at"`
}

// Payload for response TRADE_CREATED
type TradeCreatedPayload struct {
	TradeID string `json:"trade_id"`
	Status  string `json:"status"`
}

func HandleTradeOpen(conn *websocket.Conn, req s.IncomingWebsocketMessage) error {
	var payload TradeOpenPayload
	err := json.Unmarshal(req.Payload, &payload)
	if err != nil {
		log.Printf("failed to parse payload for TRADE_OPEN, %v", err)
		_ = s.SendJSON(conn, s.OutgoingWebsocketMessage{
			Type:      "ERROR",
			RequestID: req.RequestID,
			Payload:   s.ErrorPayload{Message: "Invalid TRADE_OPEN payload"},
		})
		return err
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

	// send trade created response
	if err := s.SendJSON(conn, resp); err != nil {
		log.Println("Ошибка отправки TRADE_CREATED:", err)
	}

	return nil
}
