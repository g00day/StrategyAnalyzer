package repos

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type StrategyInstance struct {
	Id              *uuid.UUID `json:"id"`
	UserId          int32      `json:"user_id"`
	Name            string     `json:"name"`
	BaseCurrency    string     `json:"base_currency"`
	InitialBalance  float64    `json:"initial_balance"`
	Status          string     `json:"status"`
	LastHeartbeatAt *time.Time `json:"last_heartbeat_at"`
	UptimeSeconds   *int64     `json:"uptime_seconds"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Strategy struct {
	DBConn *pgx.Conn
}

func (s *Strategy) CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS strategies (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name VARCHAR(256) NOT NULL,
		base_currency VARCHAR(16) NOT NULL DEFAULT 'USD',
		initial_balance NUMERIC NOT NULL DEFAULT 0,
		status VARCHAR(64) NOT NULL DEFAULT 'offline',
		last_heartbeat_at TIMESTAMPTZ DEFAULT NULL,
		uptime_seconds BIGINT DEFAULT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`

	_, err := s.DBConn.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to create strategies table: %w", err)
	}
	return nil
}

func (s *Strategy) Create(data StrategyInstance) (uuid.UUID, error) {
	if data.BaseCurrency == "" {
		data.BaseCurrency = "USD"
	}
	if data.Status == "" {
		data.Status = "offline"
	}
	if data.CreatedAt.IsZero() {
		data.CreatedAt = time.Now()
	}

	query := `INSERT INTO strategies (
		user_id,
		name,
		base_currency,
		initial_balance,
		status,
		last_heartbeat_at,
		uptime_seconds,
		created_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id;`

	var id uuid.UUID
	err := s.DBConn.QueryRow(
		context.Background(),
		query,
		data.UserId,
		data.Name,
		data.BaseCurrency,
		data.InitialBalance,
		data.Status,
		data.LastHeartbeatAt,
		data.UptimeSeconds,
		data.CreatedAt,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create strategy instance: %w", err)
	}

	return id, nil
}

func (s *Strategy) Read(id uuid.UUID) (StrategyInstance, error) {
	query := `SELECT
		id,
		user_id,
		name,
		base_currency,
		initial_balance,
		status,
		last_heartbeat_at,
		uptime_seconds,
		created_at
	FROM strategies WHERE id = $1`

	var strategy StrategyInstance
	err := s.DBConn.QueryRow(context.Background(), query, id).Scan(
		&strategy.Id,
		&strategy.UserId,
		&strategy.Name,
		&strategy.BaseCurrency,
		&strategy.InitialBalance,
		&strategy.Status,
		&strategy.LastHeartbeatAt,
		&strategy.UptimeSeconds,
		&strategy.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return StrategyInstance{}, fmt.Errorf("strategy not found: %w", err)
		}
		return StrategyInstance{}, fmt.Errorf("failed to read strategy: %w", err)
	}

	return strategy, nil
}

func (s *Strategy) ReadByUserId(userId int32) ([]StrategyInstance, error) {
	query := `SELECT
		id,
		user_id,
		name,
		base_currency,
		initial_balance,
		status,
		last_heartbeat_at,
		uptime_seconds,
		created_at
	FROM strategies WHERE user_id = $1`

	rows, err := s.DBConn.Query(context.Background(), query, userId)
	if err != nil {
		return nil, fmt.Errorf("failed to get strategies by user_id: %w", err)
	}
	defer rows.Close()

	var strategies []StrategyInstance
	for rows.Next() {
		var strategy StrategyInstance
		err := rows.Scan(
			&strategy.Id,
			&strategy.UserId,
			&strategy.Name,
			&strategy.BaseCurrency,
			&strategy.InitialBalance,
			&strategy.Status,
			&strategy.LastHeartbeatAt,
			&strategy.UptimeSeconds,
			&strategy.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan strategy row: %w", err)
		}
		strategies = append(strategies, strategy)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating strategy rows: %w", err)
	}

	return strategies, nil
}

func (s *Strategy) ReadAll() ([]StrategyInstance, error) {
	query := `SELECT
		id,
		user_id,
		name,
		base_currency,
		initial_balance,
		status,
		last_heartbeat_at,
		uptime_seconds,
		created_at
	FROM strategies`

	rows, err := s.DBConn.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("failed to read all strategies: %w", err)
	}
	defer rows.Close()

	var strategies []StrategyInstance
	for rows.Next() {
		var st StrategyInstance
		err := rows.Scan(
			&st.Id,
			&st.UserId,
			&st.Name,
			&st.BaseCurrency,
			&st.InitialBalance,
			&st.Status,
			&st.LastHeartbeatAt,
			&st.UptimeSeconds,
			&st.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan strategy row: %w", err)
		}
		strategies = append(strategies, st)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating strategy rows: %w", err)
	}

	return strategies, nil
}

func (s *Strategy) Update(id uuid.UUID, data StrategyInstance) error {
	query := `UPDATE strategies
	SET name = $1,
		base_currency = $2,
		initial_balance = $3,
		status = $4,
		last_heartbeat_at = $5,
		uptime_seconds = $6
	WHERE id = $7`

	result, err := s.DBConn.Exec(
		context.Background(),
		query,
		data.Name,
		data.BaseCurrency,
		data.InitialBalance,
		data.Status,
		data.LastHeartbeatAt,
		data.UptimeSeconds,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update strategy: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("strategy with id %s not found for update", id)
	}

	return nil
}

func (s *Strategy) MarkStaleStrategiesOffline(ctx context.Context, timeout time.Duration) error {
	cutoff := time.Now().UTC().Add(-timeout)
	query := `UPDATE strategies
	SET status = 'offline'
	WHERE status = 'online' AND (last_heartbeat_at IS NULL OR last_heartbeat_at < $1);`

	_, err := s.DBConn.Exec(ctx, query, cutoff)
	if err != nil {
		return fmt.Errorf("failed to mark stale strategies offline: %w", err)
	}
	return nil
}

func (s *Strategy) UpdateHeartbeat(ctx context.Context, id uuid.UUID, status string, heartbeat time.Time, uptime int64) error {
	query := `UPDATE strategies
	SET status = $1,
		last_heartbeat_at = $2,
		uptime_seconds = $3
	WHERE id = $4;`

	res, err := s.DBConn.Exec(context.Background(), query, status, heartbeat, uptime, id)
	if err != nil {
		return fmt.Errorf("failed to update strategy heartbeat: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("strategy not found")
	}
	return nil
}

func (s *Strategy) Delete(id uuid.UUID) error {
	query := `DELETE FROM strategies WHERE id = $1`
	result, err := s.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete strategy: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("strategy with id %s not found for deletion", id)
	}

	return nil
}
