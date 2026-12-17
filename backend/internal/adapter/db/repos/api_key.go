package repos

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ApiKeyInstance struct {
	Id         *uuid.UUID
	StrategyId uuid.UUID
	KeyHash    string
	IsActive   bool
	CreatedAt  time.Time
}

type ApiKey struct {
	DBConn *pgx.Conn
}

func (a *ApiKey) CreateTable() error {
	query := `CREATE TABLE IF NOT EXISTS api_keys (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		strategy_id UUID NOT NULL REFERENCES strategies(id) ON DELETE CASCADE,
		key_hash VARCHAR(256) NOT NULL UNIQUE,
		is_active BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`

	_, err := a.DBConn.Exec(context.Background(), query)
	if err != nil {
		return fmt.Errorf("failed to create api_keys table: %w", err)
	}
	return nil
}

func (a *ApiKey) Create(data ApiKeyInstance) (uuid.UUID, error) {
	if data.CreatedAt.IsZero() {
		data.CreatedAt = time.Now()
	}

	query := `INSERT INTO api_keys (
		strategy_id,
		key_hash,
		is_active,
		created_at
	) VALUES ($1, $2, $3, $4) RETURNING id;`

	var id uuid.UUID
	err := a.DBConn.QueryRow(
		context.Background(),
		query,
		data.StrategyId,
		data.KeyHash,
		data.IsActive,
		data.CreatedAt,
	).Scan(&id)

	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create api_key instance: %w", err)
	}

	return id, nil
}

func (a *ApiKey) Read(id uuid.UUID) (ApiKeyInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		key_hash,
		is_active,
		created_at
	FROM api_keys WHERE id = $1`

	var apiKey ApiKeyInstance
	err := a.DBConn.QueryRow(context.Background(), query, id).Scan(
		&apiKey.Id,
		&apiKey.StrategyId,
		&apiKey.KeyHash,
		&apiKey.IsActive,
		&apiKey.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return ApiKeyInstance{}, fmt.Errorf("api_key not found: %w", err)
		}
		return ApiKeyInstance{}, fmt.Errorf("failed to read api_key: %w", err)
	}

	return apiKey, nil
}

func (a *ApiKey) ReadByKeyHash(keyHash string) (ApiKeyInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		key_hash,
		is_active,
		created_at
	FROM api_keys WHERE key_hash = $1`

	var apiKey ApiKeyInstance
	err := a.DBConn.QueryRow(context.Background(), query, keyHash).Scan(
		&apiKey.Id,
		&apiKey.StrategyId,
		&apiKey.KeyHash,
		&apiKey.IsActive,
		&apiKey.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return ApiKeyInstance{}, fmt.Errorf("api_key with provided hash not found: %w", err)
		}
		return ApiKeyInstance{}, fmt.Errorf("failed to get api_key by hash: %w", err)
	}

	return apiKey, nil
}

func (a *ApiKey) ReadByStrategyId(strategyId uuid.UUID) ([]ApiKeyInstance, error) {
	query := `SELECT
		id,
		strategy_id,
		key_hash,
		is_active,
		created_at
	FROM api_keys WHERE strategy_id = $1`

	rows, err := a.DBConn.Query(context.Background(), query, strategyId)
	if err != nil {
		return nil, fmt.Errorf("failed to get api_keys by strategy_id: %w", err)
	}
	defer rows.Close()

	var apiKeys []ApiKeyInstance
	for rows.Next() {
		var apiKey ApiKeyInstance
		err := rows.Scan(
			&apiKey.Id,
			&apiKey.StrategyId,
			&apiKey.KeyHash,
			&apiKey.IsActive,
			&apiKey.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan api_key row: %w", err)
		}
		apiKeys = append(apiKeys, apiKey)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating api_key rows: %w", err)
	}

	return apiKeys, nil
}

func (a *ApiKey) Update(id uuid.UUID, data ApiKeyInstance) error {
	query := `UPDATE api_keys
	SET strategy_id = $1,
		key_hash = $2,
		is_active = $3
	WHERE id = $4`

	result, err := a.DBConn.Exec(
		context.Background(),
		query,
		data.StrategyId,
		data.KeyHash,
		data.IsActive,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update api_key: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("api_key with id %s not found for update", id)
	}

	return nil
}

func (a *ApiKey) UpdateStatus(ctx context.Context, id uuid.UUID, isActive bool) error {
	query := `UPDATE api_keys SET is_active = $1 WHERE id = $2;`

	res, err := a.DBConn.Exec(context.Background(), query, isActive, id)
	if err != nil {
		return fmt.Errorf("failed to update api_key status: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("api_key not found")
	}
	return nil
}

func (a *ApiKey) Delete(id uuid.UUID) error {
	query := `DELETE FROM api_keys WHERE id = $1`
	result, err := a.DBConn.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete api_key: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("api_key with id %s not found for deletion", id)
	}

	return nil
}
