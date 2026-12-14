package utils

import (
	r "analyzer-backend/internal/adapter/db/repos"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func SetUpTables(dbConn *pgx.Conn) error {

	u := &r.User{DBConn: dbConn}
	otc := &r.OneTimeCode{DBConn: dbConn}

	errSlice := []error{}

	errSlice = append(errSlice, u.CreateTable())
	errSlice = append(errSlice, otc.CreateTable())

	if errSlice != nil {
		return fmt.Errorf("failed to set up table -> %v", errSlice[0])
	}

	return nil
}
