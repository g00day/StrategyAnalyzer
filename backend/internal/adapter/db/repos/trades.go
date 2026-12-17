package repos

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type TradeInstance struct {
	Id         *uuid.UUID `json:"id"`
	StrategyId uuid.UUID  `json:"strategy_id"`
	IsActive   bool       `json:"is_active"`
	PnlAbs     *float64   `json:"pnl_abs"`
	OpenedAt   time.Time  `json:"opened_at"`
	ClosedAt   *time.Time `json:"closed_at"`
}

type Trade struct {
	DBConn *pgx.Conn
}

func (t *Trade) CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS trades (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		strategy_id UUID NOT NULL REFERENCES strategies(id) ON DELETE CASCADE,
		is_active BOOLEAN NOT NULL DEFAULT TRUE,
		pnl_abs NUMERIC DEFAULT NULL,
		opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		closed_at TIMESTAMPTZ DEFAULT NULL
	)`

	_, err := t.DBConn.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to create trades table: %w", err)
	}
	return nil
}

func (t *Trade) Create(data TradeInstance) (uuid.UUID, error) {
	if data.OpenedAt.IsZero() {
		data.OpenedAt = time.Now()
	}

	var id uuid.UUID
	if data.Id != nil && *data.Id != uuid.Nil {
		id = *data.Id
	} else {
		id = uuid.New()
	}

	query := `INSERT INTO trades (
		id,
		strategy_id,
		is_active,
		pnl_abs,
		opened_at,
		closed_at
	) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;`

	err := t.DBConn.QueryRow(
		context.Background(),
		query,
		id,
		data.StrategyId,
		data.IsActive,
		data.PnlAbs,
		data.OpenedAt,
		data.ClosedAt,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create trade instance: %w", err)
	}

	return id, nil
}

func (t *Trade) Read(id uuid.UUID) (TradeInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		is_active,
		pnl_abs,
		opened_at,
		closed_at
	FROM trades WHERE id = $1`

	var trade TradeInstance
	err := t.DBConn.QueryRow(context.Background(), query, id).Scan(
		&trade.Id,
		&trade.StrategyId,
		&trade.IsActive,
		&trade.PnlAbs,
		&trade.OpenedAt,
		&trade.ClosedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return TradeInstance{}, fmt.Errorf("trade not found: %w", err)
		}
		return TradeInstance{}, fmt.Errorf("failed to read trade: %w", err)
	}

	return trade, nil
}

func (t *Trade) ReadByStrategyId(strategyId uuid.UUID) ([]TradeInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		is_active,
		pnl_abs,
		opened_at,
		closed_at
	FROM trades WHERE strategy_id = $1 ORDER BY opened_at DESC`

	rows, err := t.DBConn.Query(context.Background(), query, strategyId)
	if err != nil {
		return nil, fmt.Errorf("failed to get trades by strategy_id: %w", err)
	}
	defer rows.Close()

	var trades []TradeInstance
	for rows.Next() {
		var trade TradeInstance
		err := rows.Scan(
			&trade.Id,
			&trade.StrategyId,
			&trade.IsActive,
			&trade.PnlAbs,
			&trade.OpenedAt,
			&trade.ClosedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan trade row: %w", err)
		}
		trades = append(trades, trade)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating trade rows: %w", err)
	}

	return trades, nil
}

func (t *Trade) Update(id uuid.UUID, data TradeInstance) error {
	query := `UPDATE trades
	SET strategy_id = $1,
		is_active = $2,
		pnl_abs = $3,
		opened_at = $4,
		closed_at = $5
	WHERE id = $6`

	result, err := t.DBConn.Exec(
		context.Background(),
		query,
		data.StrategyId,
		data.IsActive,
		data.PnlAbs,
		data.OpenedAt,
		data.ClosedAt,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update trade: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("trade with id %s not found for update", id)
	}

	return nil
}

func (t *Trade) CloseTrade(ctx context.Context, id uuid.UUID, strategyId uuid.UUID, pnlAbs float64, closedAt time.Time) error {
	if closedAt.IsZero() {
		closedAt = time.Now()
	}

	query := `UPDATE trades
	SET is_active = FALSE,
		pnl_abs = $1,
		closed_at = $2
	WHERE id = $3 AND strategy_id = $4;`

	res, err := t.DBConn.Exec(context.Background(), query, pnlAbs, closedAt, id, strategyId)
	if err != nil {
		return fmt.Errorf("failed to close trade: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("trade not found")
	}
	return nil
}

func (t *Trade) Delete(id uuid.UUID) error {
	query := `DELETE FROM trades WHERE id = $1`
	result, err := t.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete trade: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("trade with id %s not found for deletion", id)
	}

	return nil
}
