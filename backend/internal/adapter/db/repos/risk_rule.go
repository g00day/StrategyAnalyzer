package repos

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type RiskRuleInstance struct {
	Id             *uuid.UUID `json:"id"`
	StrategyId     uuid.UUID  `json:"strategy_id"`
	ThresholdValue float64    `json:"threshold_value"`
	IsEnabled      bool       `json:"is_enabled"`
}

type RiskRule struct {
	DBConn *pgx.Conn
}

func (r *RiskRule) CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS risk_rules (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		strategy_id UUID NOT NULL REFERENCES strategies(id) ON DELETE CASCADE,
		threshold_value NUMERIC NOT NULL,
		is_enabled BOOLEAN NOT NULL DEFAULT TRUE
	)`

	_, err := r.DBConn.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to create risk_rules table: %w", err)
	}
	return nil
}

func (r *RiskRule) Create(data RiskRuleInstance) (uuid.UUID, error) {
	query := `INSERT INTO risk_rules (
		strategy_id,
		threshold_value,
		is_enabled
	) VALUES ($1, $2, $3) RETURNING id;`

	var id uuid.UUID
	err := r.DBConn.QueryRow(
		context.Background(),
		query,
		data.StrategyId,
		data.ThresholdValue,
		data.IsEnabled,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create risk_rule instance: %w", err)
	}

	return id, nil
}

func (r *RiskRule) Read(id uuid.UUID) (RiskRuleInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		threshold_value,
		is_enabled
	FROM risk_rules WHERE id = $1`

	var rule RiskRuleInstance
	err := r.DBConn.QueryRow(context.Background(), query, id).Scan(
		&rule.Id,
		&rule.StrategyId,
		&rule.ThresholdValue,
		&rule.IsEnabled,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return RiskRuleInstance{}, fmt.Errorf("risk_rule not found: %w", err)
		}
		return RiskRuleInstance{}, fmt.Errorf("failed to read risk_rule: %w", err)
	}

	return rule, nil
}

func (r *RiskRule) ReadByStrategyId(strategyId uuid.UUID) ([]RiskRuleInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		threshold_value,
		is_enabled
	FROM risk_rules WHERE strategy_id = $1`

	rows, err := r.DBConn.Query(context.Background(), query, strategyId)
	if err != nil {
		return nil, fmt.Errorf("failed to get risk_rules by strategy_id: %w", err)
	}
	defer rows.Close()

	var rules []RiskRuleInstance
	for rows.Next() {
		var rule RiskRuleInstance
		err := rows.Scan(
			&rule.Id,
			&rule.StrategyId,
			&rule.ThresholdValue,
			&rule.IsEnabled,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan risk_rule row: %w", err)
		}
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating risk_rule rows: %w", err)
	}

	return rules, nil
}

func (r *RiskRule) Update(id uuid.UUID, data RiskRuleInstance) error {
	query := `UPDATE risk_rules
	SET threshold_value = $1,
		is_enabled = $2
	WHERE id = $3`

	result, err := r.DBConn.Exec(
		context.Background(),
		query,
		data.ThresholdValue,
		data.IsEnabled,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update risk_rule: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("risk_rule with id %s not found for update", id)
	}

	return nil
}

func (r *RiskRule) Delete(id uuid.UUID) error {
	query := `DELETE FROM risk_rules WHERE id = $1`
	result, err := r.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete risk_rule: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("risk_rule with id %s not found for deletion", id)
	}

	return nil
}
