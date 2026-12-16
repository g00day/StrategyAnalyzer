package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// StrategyApiKeyItem represents a safe view of an API key without exposing key_hash.
type StrategyApiKeyItem struct {
	Id        *uuid.UUID `json:"id"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
}

type StrategyTelemetryData struct {
	Id              uuid.UUID            `json:"id"`
	Name            string               `json:"name"`
	BaseCurrency    string               `json:"base_currency"`
	Status          string               `json:"status"`
	UptimeSeconds   *int64               `json:"uptime_seconds"`
	LastHeartbeatAt *time.Time           `json:"last_heartbeat_at"`
	ApiKeys         []StrategyApiKeyItem `json:"api_keys"`
}

type StrategyTelemetryResponse struct {
	Status string                 `json:"status"`
	Data   *StrategyTelemetryData `json:"data,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

// ReadStrategyTelemetryHandler returns bot status, uptime, last heartbeat timestamp,
// and the list of API keys belonging to the strategy.
func ReadStrategyTelemetryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StrategyTelemetryResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyTelemetryResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyTelemetryResponse{
			Status: "error",
			Error:  "database connection unavailable",
		})
		return
	}
	defer dbConn.Close(r.Context())

	sRepo := repos.Strategy{DBConn: dbConn}
	strategy, err := sRepo.Read(strategyID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(StrategyTelemetryResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyTelemetryResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(StrategyTelemetryResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	akRepo := repos.ApiKey{DBConn: dbConn}
	rawKeys, err := akRepo.ReadByStrategyId(strategyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyTelemetryResponse{
			Status: "error",
			Error:  "failed to read strategy api keys",
		})
		return
	}

	apiKeys := make([]StrategyApiKeyItem, 0, len(rawKeys))
	for _, k := range rawKeys {
		apiKeys = append(apiKeys, StrategyApiKeyItem{
			Id:        k.Id,
			IsActive:  k.IsActive,
			CreatedAt: k.CreatedAt,
		})
	}

	telemetry := StrategyTelemetryData{
		Id:              strategyID,
		Name:            strategy.Name,
		BaseCurrency:    strategy.BaseCurrency,
		Status:          strategy.Status,
		UptimeSeconds:   strategy.UptimeSeconds,
		LastHeartbeatAt: strategy.LastHeartbeatAt,
		ApiKeys:         apiKeys,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(StrategyTelemetryResponse{
		Status: "success",
		Data:   &telemetry,
	})
}
