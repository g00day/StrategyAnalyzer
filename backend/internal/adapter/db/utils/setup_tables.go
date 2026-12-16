package utils

import (
	r "analyzer-backend/internal/adapter/db/repos"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type tableCreator interface {
	CreateTable() error
}

func SetUpTables(dbConn *pgx.Conn) error {
	tables := []tableCreator{
		&r.User{DBConn: dbConn},
		&r.OneTimeCode{DBConn: dbConn},
		&r.Strategy{DBConn: dbConn},
		&r.ApiKey{DBConn: dbConn},
		&r.Trade{DBConn: dbConn},
		&r.RiskRule{DBConn: dbConn},
		&r.RiskEvent{DBConn: dbConn},
		&r.MonteCarloSimulation{DBConn: dbConn},
	}

	for _, t := range tables {
		if err := t.CreateTable(); err != nil {
			return fmt.Errorf("failed to set up table -> %w", err)
		}
	}

	return nil
}
