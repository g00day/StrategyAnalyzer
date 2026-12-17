package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UpdateStrategyRequest struct {
	Name           string  `json:"name,omitempty"`
	BaseCurrency   string  `json:"base_currency,omitempty"`
	InitialBalance float64 `json:"initial_balance,omitempty"`
}

type UpdateStrategyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func UpdateStrategyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idUUID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{Status: "error", Error: "failed to parse strategy id url-parameter"})
		return
	}

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{Status: "error", Message: "unauthorized: user identity not found"})
		return
	}

	var req UpdateStrategyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{Status: "error", Error: "failed to decode payload"})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{Status: "error", Error: "database connection unavailable"})
		return
	}
	defer dbConn.Close(r.Context())

	s := repos.Strategy{DBConn: dbConn}

	strategy, err := s.Read(idUUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(UpdateStrategyResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{Status: "error", Error: "strategy not found"})
		return
	}

	data := repos.StrategyInstance{
		Name:           req.Name,
		BaseCurrency:   req.BaseCurrency,
		InitialBalance: req.InitialBalance,
	}

	err = s.Update(idUUID, data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UpdateStrategyResponse{Status: "error", Error: "failed to update strategy"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(UpdateStrategyResponse{
		Status:  "success",
		Message: fmt.Sprintf("Successfully updated strategy with id: %v", idUUID),
	})
}
