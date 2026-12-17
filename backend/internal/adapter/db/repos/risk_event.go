package repos

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type RiskEventInstance struct {
	Id             *uuid.UUID `json:"id"`
	RuleId         uuid.UUID  `json:"rule_id"`
	TriggeredValue float64    `json:"triggered_value"`
	Acknowledged   bool       `json:"acknowledged"`
	CreatedAt      time.Time  `json:"created_at"`
}

type RiskEvent struct {
	DBConn *pgx.Conn
}

func (e *RiskEvent) CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS risk_events (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		rule_id UUID NOT NULL REFERENCES risk_rules(id) ON DELETE CASCADE,
		triggered_value NUMERIC NOT NULL,
		acknowledged BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`

	_, err := e.DBConn.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to create risk_events table: %w", err)
	}
	return nil
}

func (e *RiskEvent) Create(data RiskEventInstance) (uuid.UUID, error) {
	if data.CreatedAt.IsZero() {
		data.CreatedAt = time.Now()
	}

	query := `INSERT INTO risk_events (
		rule_id,
		triggered_value,
		acknowledged,
		created_at
	) VALUES ($1, $2, $3, $4) RETURNING id;`

	var id uuid.UUID
	err := e.DBConn.QueryRow(
		context.Background(),
		query,
		data.RuleId,
		data.TriggeredValue,
		data.Acknowledged,
		data.CreatedAt,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create risk_event instance: %w", err)
	}

	return id, nil
}

func (e *RiskEvent) Read(id uuid.UUID) (RiskEventInstance, error) {
	query := `SELECT
		id,
		rule_id,
		triggered_value,
		acknowledged,
		created_at
	FROM risk_events WHERE id = $1`

	var event RiskEventInstance
	err := e.DBConn.QueryRow(context.Background(), query, id).Scan(
		&event.Id,
		&event.RuleId,
		&event.TriggeredValue,
		&event.Acknowledged,
		&event.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return RiskEventInstance{}, fmt.Errorf("risk_event not found: %w", err)
		}
		return RiskEventInstance{}, fmt.Errorf("failed to read risk_event: %w", err)
	}

	return event, nil
}

func (e *RiskEvent) ReadByRuleId(ruleId uuid.UUID) ([]RiskEventInstance, error) {
	query := `SELECT
		id,
		rule_id,
		triggered_value,
		acknowledged,
		created_at
	FROM risk_events WHERE rule_id = $1 ORDER BY created_at DESC`

	rows, err := e.DBConn.Query(context.Background(), query, ruleId)
	if err != nil {
		return nil, fmt.Errorf("failed to get risk_events by rule_id: %w", err)
	}
	defer rows.Close()

	var events []RiskEventInstance
	for rows.Next() {
		var event RiskEventInstance
		err := rows.Scan(
			&event.Id,
			&event.RuleId,
			&event.TriggeredValue,
			&event.Acknowledged,
			&event.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan risk_event row: %w", err)
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating risk_event rows: %w", err)
	}

	return events, nil
}

func (e *RiskEvent) Acknowledge(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE risk_events SET acknowledged = TRUE WHERE id = $1;`

	res, err := e.DBConn.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to acknowledge risk_event: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("risk_event not found")
	}
	return nil
}

func (e *RiskEvent) Delete(id uuid.UUID) error {
	query := `DELETE FROM risk_events WHERE id = $1`
	result, err := e.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete risk_event: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("risk_event with id %s not found for deletion", id)
	}

	return nil
}
