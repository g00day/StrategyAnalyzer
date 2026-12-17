package events

import (
	"time"

	"github.com/google/uuid"
)

const (
	RiskAlertsChannelPrefix = "risks:alerts:"
	EventRiskAlertAck       = "risk_alert_ack"
)

type RiskShutdownAlert struct {
	EventID        uuid.UUID `json:"event_id"`
	RuleID         uuid.UUID `json:"rule_id"`
	StrategyID     uuid.UUID `json:"strategy_id"`
	Action         string    `json:"action"` // "SHUTDOWN"
	Reason         string    `json:"reason"`
	TriggeredValue float64   `json:"triggered_value"`
	ThresholdLimit float64   `json:"threshold_limit"`
	Timestamp      time.Time `json:"timestamp"`
}
