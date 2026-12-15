package events

import (
	"time"

	"github.com/google/uuid"
)

const (
	TradeStreamName = "trades:events"
	TradeGroupName  = "trades_db_writers"

	EventTradeOpened = "trade_opened"
	EventTradeClosed = "trade_closed"
)

type TradeEvent struct {
	EventType  string    `json:"event_type"` // "trade_opened" or "trade_closed"
	TradeID    uuid.UUID `json:"trade_id"`   // required while closing
	StrategyID uuid.UUID `json:"strategy_id"`
	PnlAbs     *float64  `json:"pnl_abs,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
}
