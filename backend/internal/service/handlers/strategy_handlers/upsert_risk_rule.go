package strategyhandlers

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

type UpsertRiskRuleRequest struct {
	ThresholdValue float64 `json:"threshold_value"`
	IsEnabled      *bool   `json:"is_enabled,omitempty"`
}

type UpsertRiskRuleResponse struct {
	Status string                  `json:"status"`
	Data   *repos.RiskRuleInstance `json:"data,omitempty"`
	Error  string                  `json:"error,omitempty"`
}

// UpsertStrategyRiskRuleHandler creates or updates the EWMA shutdown rule for a strategy.
func UpsertStrategyRiskRuleHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	var req UpsertRiskRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "invalid request body",
		})
		return
	}

	if req.ThresholdValue <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "threshold_value must be greater than zero",
		})
		return
	}

	isEnabled := true
	if req.IsEnabled != nil {
		isEnabled = *req.IsEnabled
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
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
			json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	rrRepo := repos.RiskRule{DBConn: dbConn}
	existingRules, err := rrRepo.ReadByStrategyId(strategyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
			Status: "error",
			Error:  "failed to read existing risk rules",
		})
		return
	}

	var resultRule repos.RiskRuleInstance

	if len(existingRules) > 0 && existingRules[0].Id != nil {
		resultRule = repos.RiskRuleInstance{
			Id:             existingRules[0].Id,
			StrategyId:     strategyID,
			ThresholdValue: req.ThresholdValue,
			IsEnabled:      isEnabled,
		}
		if err := rrRepo.Update(*existingRules[0].Id, resultRule); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
				Status: "error",
				Error:  "failed to update risk rule",
			})
			return
		}
	} else {
		newRule := repos.RiskRuleInstance{
			StrategyId:     strategyID,
			ThresholdValue: req.ThresholdValue,
			IsEnabled:      isEnabled,
		}
		newID, err := rrRepo.Create(newRule)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
				Status: "error",
				Error:  "failed to create risk rule",
			})
			return
		}
		newRule.Id = &newID
		resultRule = newRule
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(UpsertRiskRuleResponse{
		Status: "success",
		Data:   &resultRule,
	})
}
