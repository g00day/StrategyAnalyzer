package repos

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	MonteCarloMethodBootstrapping = "bootstraping"
	MonteCarloMethodReshuffling   = "reshuffling"
)

type MonteCarloSimulationInstance struct {
	StrategyId              uuid.UUID       `json:"strategy_id"`
	TradesCount             int32           `json:"trades_count"`
	Iterations              int32           `json:"iterations"`
	Method                  string          `json:"method"`
	RiskOfRuinPct           float64         `json:"risk_of_ruin_pct"`
	MedianFinalEquity       float64         `json:"median_final_equity"`
	WorstCaseDrawdownPct    float64         `json:"worst_case_drawdown_pct"`
	EquityCurvesPercentiles json.RawMessage `json:"equity_curves_percentiles"`
	CalculatedAt            time.Time       `json:"calculated_at"`
}

type MonteCarloSimulation struct {
	DBConn *pgx.Conn
}

func (m *MonteCarloSimulation) CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS monte_carlo_simulations (
		strategy_id UUID NOT NULL REFERENCES strategies(id) ON DELETE CASCADE,
		trades_count INTEGER NOT NULL,
		iterations INTEGER NOT NULL,
		method VARCHAR(64) NOT NULL CHECK (method IN ('bootstraping', 'reshuffling')),
		risk_of_ruin_pct DOUBLE PRECISION NOT NULL,
		median_final_equity NUMERIC NOT NULL,
		worst_case_drawdown_pct DOUBLE PRECISION NOT NULL,
		equity_curves_percentiles JSONB NOT NULL,
		calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (strategy_id, method)
	)`

	_, err := m.DBConn.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to create monte_carlo_simulations table: %w", err)
	}
	return nil
}

// Create inserts a new simulation result or overwrites the existing one for the same (strategy_id, method).
func (m *MonteCarloSimulation) Create(data MonteCarloSimulationInstance) (uuid.UUID, error) {
	if data.CalculatedAt.IsZero() {
		data.CalculatedAt = time.Now().UTC()
	}
	if len(data.EquityCurvesPercentiles) == 0 {
		data.EquityCurvesPercentiles = json.RawMessage(`{}`)
	}

	query := `INSERT INTO monte_carlo_simulations (
		strategy_id,
		trades_count,
		iterations,
		method,
		risk_of_ruin_pct,
		median_final_equity,
		worst_case_drawdown_pct,
		equity_curves_percentiles,
		calculated_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	ON CONFLICT (strategy_id, method) DO UPDATE SET
		trades_count = EXCLUDED.trades_count,
		iterations = EXCLUDED.iterations,
		risk_of_ruin_pct = EXCLUDED.risk_of_ruin_pct,
		median_final_equity = EXCLUDED.median_final_equity,
		worst_case_drawdown_pct = EXCLUDED.worst_case_drawdown_pct,
		equity_curves_percentiles = EXCLUDED.equity_curves_percentiles,
		calculated_at = EXCLUDED.calculated_at
	RETURNING strategy_id;`

	var strategyID uuid.UUID
	err := m.DBConn.QueryRow(
		context.Background(),
		query,
		data.StrategyId,
		data.TradesCount,
		data.Iterations,
		data.Method,
		data.RiskOfRuinPct,
		data.MedianFinalEquity,
		data.WorstCaseDrawdownPct,
		data.EquityCurvesPercentiles,
		data.CalculatedAt,
	).Scan(&strategyID)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to save monte_carlo_simulation instance: %w", err)
	}

	return strategyID, nil
}

func (m *MonteCarloSimulation) Read(strategyId uuid.UUID, method string) (MonteCarloSimulationInstance, error) {
	query := `SELECT
		strategy_id,
		trades_count,
		iterations,
		method,
		risk_of_ruin_pct,
		median_final_equity,
		worst_case_drawdown_pct,
		equity_curves_percentiles,
		calculated_at
	FROM monte_carlo_simulations WHERE strategy_id = $1 AND method = $2`

	var sim MonteCarloSimulationInstance
	err := m.DBConn.QueryRow(context.Background(), query, strategyId, method).Scan(
		&sim.StrategyId,
		&sim.TradesCount,
		&sim.Iterations,
		&sim.Method,
		&sim.RiskOfRuinPct,
		&sim.MedianFinalEquity,
		&sim.WorstCaseDrawdownPct,
		&sim.EquityCurvesPercentiles,
		&sim.CalculatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return MonteCarloSimulationInstance{}, fmt.Errorf("monte_carlo_simulation not found: %w", err)
		}
		return MonteCarloSimulationInstance{}, fmt.Errorf("failed to read monte_carlo_simulation: %w", err)
	}

	return sim, nil
}

func (m *MonteCarloSimulation) Update(strategyId uuid.UUID, method string, data MonteCarloSimulationInstance) error {
	if data.CalculatedAt.IsZero() {
		data.CalculatedAt = time.Now().UTC()
	}

	query := `UPDATE monte_carlo_simulations
	SET trades_count = $1,
		iterations = $2,
		risk_of_ruin_pct = $3,
		median_final_equity = $4,
		worst_case_drawdown_pct = $5,
		equity_curves_percentiles = $6,
		calculated_at = $7
	WHERE strategy_id = $8 AND method = $9`

	result, err := m.DBConn.Exec(
		context.Background(),
		query,
		data.TradesCount,
		data.Iterations,
		data.RiskOfRuinPct,
		data.MedianFinalEquity,
		data.WorstCaseDrawdownPct,
		data.EquityCurvesPercentiles,
		data.CalculatedAt,
		strategyId,
		method,
	)

	if err != nil {
		return fmt.Errorf("failed to update monte_carlo_simulation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("monte_carlo_simulation for strategy_id %s and method %s not found for update", strategyId, method)
	}

	return nil
}

func (m *MonteCarloSimulation) Delete(strategyId uuid.UUID, method string) error {
	query := `DELETE FROM monte_carlo_simulations WHERE strategy_id = $1 AND method = $2`
	result, err := m.DBConn.Exec(context.Background(), query, strategyId, method)
	if err != nil {
		return fmt.Errorf("failed to delete monte_carlo_simulation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("monte_carlo_simulation for strategy_id %s and method %s not found for deletion", strategyId, method)
	}

	return nil
}
