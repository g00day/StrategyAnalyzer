package middlewares

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

type contextKey string

const StrategyIDKey contextKey = "strategy_id"

var BackendBaseURL = "http://localhost:8081"

var httpClient = &http.Client{
	Timeout: 5 * time.Second,
}

type verifyAPIKeyRequest struct {
	ApiKey string `json:"api_key"`
}

type verifyAPIKeyResponse struct {
	Status     string     `json:"status"`
	StrategyId *uuid.UUID `json:"strategy_id,omitempty"`
	Error      string     `json:"error,omitempty"`
}

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rawKey := extractAPIKey(r)
		if rawKey == "" {
			log.Println("authorization failed: missing api key")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		strategyID, err := verifyKeyWithBackend(r.Context(), rawKey)
		if err != nil {
			log.Printf("authorization failed: %v", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), StrategyIDKey, strategyID)
		next(w, r.WithContext(ctx))
	}
}

func extractAPIKey(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return strings.TrimSpace(parts[1])
		}
	}

	// query parameter
	return strings.TrimSpace(r.URL.Query().Get("api_key"))
}

func verifyKeyWithBackend(ctx context.Context, rawKey string) (uuid.UUID, error) {
	reqBody, err := json.Marshal(verifyAPIKeyRequest{ApiKey: rawKey})
	if err != nil {
		return uuid.Nil, err
	}

	url := strings.TrimRight(BackendBaseURL, "/") + "/api-key/verify"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(reqBody))
	if err != nil {
		return uuid.Nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return uuid.Nil, fmt.Errorf("backend request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return uuid.Nil, fmt.Errorf("backend returned status %d", resp.StatusCode)
	}

	var verifyResp verifyAPIKeyResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return uuid.Nil, fmt.Errorf("failed to decode backend response: %w", err)
	}

	if verifyResp.StrategyId == nil || *verifyResp.StrategyId == uuid.Nil {
		return uuid.Nil, errors.New("empty strategy_id in response")
	}

	return *verifyResp.StrategyId, nil
}
