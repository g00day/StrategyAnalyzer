package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/events"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

// RedisClient is initialized in main.go
var RedisClient *redis.Client

type ShutdownStrategyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// ShutdownStrategyHandler manually triggers an emergency SHUTDOWN signal
// to the strategy bot via Redis Pub/Sub (/ws/risks) and marks the strategy offline.
func ShutdownStrategyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ShutdownStrategyResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ShutdownStrategyResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ShutdownStrategyResponse{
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
			json.NewEncoder(w).Encode(ShutdownStrategyResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ShutdownStrategyResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(ShutdownStrategyResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	now := time.Now().UTC()
	uptime := int64(0)
	if strategy.UptimeSeconds != nil {
		uptime = *strategy.UptimeSeconds
	}

	// Update strategy status to offline in DB
	if err := sRepo.UpdateHeartbeat(r.Context(), strategyID, "offline", now, uptime); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ShutdownStrategyResponse{
			Status: "error",
			Error:  "failed to update strategy status",
		})
		return
	}

	// Publish manual SHUTDOWN signal to /ws/risks via Redis Pub/Sub
	if RedisClient != nil {
		alert := events.RiskShutdownAlert{
			EventID:    uuid.New(),
			StrategyID: strategyID,
			Action:     "SHUTDOWN",
			Reason:     "Manual emergency shutdown triggered by user",
			Timestamp:  now,
		}

		payload, err := json.Marshal(alert)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ShutdownStrategyResponse{
				Status: "error",
				Error:  "failed to serialize shutdown alert",
			})
			return
		}

		channel := events.RiskAlertsChannelPrefix + strategyID.String()
		if err := RedisClient.Publish(r.Context(), channel, payload).Err(); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ShutdownStrategyResponse{
				Status: "error",
				Error:  "failed to send shutdown signal to bot",
			})
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ShutdownStrategyResponse{
		Status:  "success",
		Message: "shutdown signal sent to strategy",
	})
}
