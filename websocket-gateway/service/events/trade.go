package events

import (
	"time"

	"github.com/google/uuid"
)

const (
	TradeStreamName = "trades:events"

	EventTradeOpened       = "trade_opened"
	EventTradeClosed       = "trade_closed"
	EventStrategyOnline    = "strategy_online"
	EventStrategyHeartbeat = "strategy_heartbeat"
	EventStrategyOffline   = "strategy_offline"
	EventRiskAlertAck      = "risk_alert_ack"
)

type TradeEvent struct {
	EventType     string    `json:"event_type"`
	TradeID       uuid.UUID `json:"trade_id,omitempty"`
	StrategyID    uuid.UUID `json:"strategy_id"`
	PnlAbs        *float64  `json:"pnl_abs,omitempty"`
	UptimeSeconds *int64    `json:"uptime_seconds,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
}
