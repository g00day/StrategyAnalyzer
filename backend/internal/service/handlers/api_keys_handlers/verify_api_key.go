package apikeyshandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

type VerifyAPIKeyRequest struct {
	ApiKey string `json:"api_key"`
}

type VerifyAPIKeyResponse struct {
	Status     string     `json:"status"`
	StrategyId *uuid.UUID `json:"strategy_id,omitempty"`
	Error      string     `json:"error,omitempty"`
}

var RedisClient *redis.Client

func VerifyAPIKeyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req VerifyAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ApiKey == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
			Status: "error",
			Error:  "api_key is required",
		})
		return
	}

	// encode api key
	hash := sha256.Sum256([]byte(req.ApiKey))
	keyHash := hex.EncodeToString(hash[:])
	cacheKey := "apikey:" + keyHash

	// Check token in redis cache
	if RedisClient != nil {
		if cachedStrategyID, err := RedisClient.Get(r.Context(), cacheKey).Result(); err == nil {
			if parsedID, err := uuid.Parse(cachedStrategyID); err == nil {
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
					Status:     "success",
					StrategyId: &parsedID,
				})
				return
			}
		}
	}

	// If there is not api key in redis cache check in postgresql
	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
			Status: "error",
			Error:  "database connection unavailable",
		})
		return
	}
	defer dbConn.Close(r.Context())

	ak := repos.ApiKey{DBConn: dbConn}
	apiKeyRecord, err := ak.ReadByKeyHash(keyHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
				Status: "error",
				Error:  "invalid api key",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
			Status: "error",
			Error:  "failed to verify api key",
		})
		return
	}

	if !apiKeyRecord.IsActive {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
			Status: "error",
			Error:  "api key is inactive",
		})
		return
	}

	// 3. save valid key for 15 minutes
	if RedisClient != nil {
		_ = RedisClient.Set(r.Context(), cacheKey, apiKeyRecord.StrategyId.String(), 15*time.Minute).Err()
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(VerifyAPIKeyResponse{
		Status:     "success",
		StrategyId: &apiKeyRecord.StrategyId,
	})
}
