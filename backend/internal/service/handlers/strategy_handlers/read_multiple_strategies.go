package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"net/http"
)

type ReadStrategiesResponse struct {
	Status string                    `json:"status"`
	Data   *[]repos.StrategyInstance `json:"data,omitempty"`
	Error  string                    `json:"error,omitempty"`
}

func ReadMultiple(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ReadStrategiesResponse{Status: "error", Error: "unauthorized: user identity not found"})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(ReadStrategiesResponse{Status: "error", Error: "database connection unavailable"})
		return
	}
	defer dbConn.Close(r.Context())

	s := repos.Strategy{DBConn: dbConn}

	strategies, err := s.ReadByUserId(userID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(ReadStrategiesResponse{Status: "error", Error: "failed to read strategies"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ReadStrategiesResponse{
		Status: "success",
		Data:   &strategies,
	})

}
