package apikeyshandlers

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

type DeleteApiKeyResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

func DeleteAPIKeyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{Status: "error", Error: "unauthorized: user identity not found"})
		return
	}

	idUUID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{Status: "error", Error: "failed to parse strategy id url-parameter"})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{Status: "error", Error: "database connection unavailable"})
		return
	}
	defer dbConn.Close(r.Context())

	s := repos.Strategy{DBConn: dbConn}
	ak := repos.ApiKey{DBConn: dbConn}

	apiKeyInstance, err := ak.Read(idUUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(DeleteApiKeyResponse{
				Status: "error",
				Error:  "API-key not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{
			Status: "error",
			Error:  "failed to read API key",
		})
		return
	}

	strategyId := apiKeyInstance.StrategyId
	strategyInstance, err := s.Read(strategyId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(DeleteApiKeyResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategyInstance.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	if err = ak.Delete(idUUID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(DeleteApiKeyResponse{
			Status: "error",
			Error:  "failed to delete API-key",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(DeleteApiKeyResponse{
		Status:  "success",
		Message: fmt.Sprintf("successfully deleted API-key with id: %v", strategyId),
	})
}
