package apikeyshandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CreateApiKeyRequest struct {
	StrategyId string `json:"strategy_id,omitempty"`
}

type CreateApiKeyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	ApiKey  string `json:"api_key,omitempty"`
	Error   string `json:"error,omitempty"`
}

func generateAPIKey() (rawKey string, keyHash string, err error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	rawKey = "sk_" + hex.EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(rawKey))
	keyHash = hex.EncodeToString(hash[:])

	return rawKey, keyHash, nil
}

func CreateAPIKeyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	var req CreateApiKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "failed to decode payload",
		})
		return
	}

	if req.StrategyId == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "strategy_id is required",
		})
		return
	}

	strategyIdUUID, err := uuid.Parse(req.StrategyId)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "failed to parse strategy id",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "database connection unavailable",
		})
		return
	}
	defer dbConn.Close(r.Context())

	ak := repos.ApiKey{DBConn: dbConn}
	s := repos.Strategy{DBConn: dbConn}

	strategy, err := s.Read(strategyIdUUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(CreateApiKeyResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	rawKey, keyHash, err := generateAPIKey()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "failed to generate API-key",
		})
		return
	}

	aki := repos.ApiKeyInstance{
		StrategyId: strategyIdUUID,
		KeyHash:    keyHash,
		IsActive:   true,
	}

	apiKeyId, err := ak.Create(aki)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(CreateApiKeyResponse{
			Status: "error",
			Error:  "failed to create an API-Key",
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(CreateApiKeyResponse{
		Status:  "success",
		Message: fmt.Sprintf("Successfully created API-key with id: %v", apiKeyId),
		ApiKey:  rawKey,
	})
}
