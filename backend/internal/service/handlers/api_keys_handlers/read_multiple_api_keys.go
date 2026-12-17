package apikeyshandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReadMultipleApiKeysRequest struct {
	StrategyId uuid.UUID `json:"strategy_id"`
}

type ReadMultipleApiKeysResponse struct {
	Status string                 `json:"status"`
	Data   []repos.ApiKeyInstance `json:"data,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

func ReadMultipleAPIKeysHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{Status: "error", Error: "unauthorized: user identity not found"})
		return
	}

	var req ReadMultipleApiKeysRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{Status: "error", Error: "failed to parse payload"})
		return
	}

	strategyId := req.StrategyId

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{Status: "error", Error: "database connection unavailable"})
		return
	}
	defer dbConn.Close(r.Context())

	s := repos.Strategy{DBConn: dbConn}
	ak := repos.ApiKey{DBConn: dbConn}

	strategy, err := s.Read(strategyId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	apiKeys, err := ak.ReadByStrategyId(strategyId)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{
			Status: "error",
			Error:  "failed to read api keys",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{
		Status: "success",
		Data:   apiKeys,
	})
	return
}
