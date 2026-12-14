package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"fmt"

	"encoding/json"
	"net/http"
)

type StrategyCreateRequest struct {
	Name           string  `json:"name"`
	BaseCurrency   string  `json:"base_currency,omitempty"`
	InitialBalance float64 `json:"initial_balance,omitempty"`
}

type StrategyCreateResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func CreateStrategyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StrategyCreateResponse{Status: "error", Message: "unauthorized: user identity not found"})
		return
	}

	var req StrategyCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyCreateResponse{Status: "error", Error: "failed to decode payload"})
		return
	}

	if req.Name == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyCreateResponse{Status: "error", Error: "'name' is required"})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyCreateResponse{Status: "error", Error: "database connection unavailable"})
		return
	}
	defer dbConn.Close(r.Context())

	s := repos.Strategy{DBConn: dbConn}
	si := repos.StrategyInstance{
		Name:           req.Name,
		UserId:         userID,
		BaseCurrency:   req.BaseCurrency,
		InitialBalance: req.InitialBalance,
	}

	id, err := s.Create(si)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyCreateResponse{Status: "error", Error: "failed to create strategy"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(StrategyCreateResponse{
		Status:  "success",
		Message: fmt.Sprintf("Successfully created strategy with id: %v", id),
	})
}
