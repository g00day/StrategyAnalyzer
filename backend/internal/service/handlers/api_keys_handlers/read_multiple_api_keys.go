package apikeyshandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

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

	idUUID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{Status: "error", Error: "failed to parse strategy id url-parameter"})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ReadMultipleApiKeysResponse{Status: "error", Error: "database connection unavailable"})
		return
	}
	defer dbConn.Close(r.Context())

	s := repos.Strategy{DBConn: dbConn}
	ak := repos.ApiKey{DBConn: dbConn}

	strategy, err := s.Read(idUUID)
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

	apiKeys, err := ak.ReadByStrategyId(idUUID)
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
