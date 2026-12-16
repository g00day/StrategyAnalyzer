package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	mathtools "analyzer-backend/internal/service/math_tools"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type StrategyMonteCarloData struct {
	Id                      uuid.UUID                   `json:"id"`
	Name                    string                      `json:"name"`
	BaseCurrency            string                      `json:"base_currency"`
	Status                  string                      `json:"status"`
	LastHeartbeatAt         *time.Time                  `json:"last_heartbeat_at"`
	TradesCount             int32                       `json:"trades_count"`
	Iterations              int32                       `json:"iterations"`
	SampleTrajectoriesCount int                         `json:"sample_trajectories_count"`
	Method                  string                      `json:"method"`
	RiskOfRuinPct           float64                     `json:"risk_of_ruin_pct"`
	MedianFinalEquity       float64                     `json:"median_final_equity"`
	WorstCaseDrawdownPct    float64                     `json:"worst_case_drawdown_pct"`
	Percentiles             mathtools.EquityPercentiles `json:"percentiles"`
	SampleTrajectories      [][]float64                 `json:"sample_trajectories"`
	FinalBalanceHistogram   []mathtools.HistogramBin    `json:"final_balance_histogram"`
	CalculatedAt            time.Time                   `json:"calculated_at"`
}

type StrategyMonteCarloResponse struct {
	Status string                  `json:"status"`
	Data   *StrategyMonteCarloData `json:"data,omitempty"`
	Error  string                  `json:"error,omitempty"`
}

// ReadStrategyMonteCarloHandler returns the precomputed Monte Carlo simulation from DB
// filtered by query parameter ?method=bootstraping|reshuffling (defaults to bootstraping).
func ReadStrategyMonteCarloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	method := r.URL.Query().Get("method")
	if method == "" {
		method = mathtools.MonteCarloBootstrapping
	}
	if method != mathtools.MonteCarloBootstrapping && method != mathtools.MonteCarloReshuffling {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "method must be 'bootstraping' or 'reshuffling'",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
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
			json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	mcRepo := repos.MonteCarloSimulation{DBConn: dbConn}
	sim, err := mcRepo.Read(strategyID, method)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
				Status: "error",
				Error:  "monte carlo simulation not yet calculated for this strategy",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "failed to read monte carlo simulation",
		})
		return
	}

	var storedPayload mathtools.MonteCarloCurvesPayload
	if err := json.Unmarshal(sim.EquityCurvesPercentiles, &storedPayload); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
			Status: "error",
			Error:  "failed to parse stored simulation curves",
		})
		return
	}

	respData := StrategyMonteCarloData{
		Id:                      strategyID,
		Name:                    strategy.Name,
		BaseCurrency:            strategy.BaseCurrency,
		Status:                  strategy.Status,
		LastHeartbeatAt:         strategy.LastHeartbeatAt,
		TradesCount:             sim.TradesCount,
		Iterations:              sim.Iterations,
		SampleTrajectoriesCount: len(storedPayload.SampleTrajectories),
		Method:                  sim.Method,
		RiskOfRuinPct:           sim.RiskOfRuinPct,
		MedianFinalEquity:       sim.MedianFinalEquity,
		WorstCaseDrawdownPct:    sim.WorstCaseDrawdownPct,
		Percentiles:             storedPayload.Percentiles,
		SampleTrajectories:      storedPayload.SampleTrajectories,
		FinalBalanceHistogram:   storedPayload.FinalBalanceHistogram,
		CalculatedAt:            sim.CalculatedAt,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(StrategyMonteCarloResponse{
		Status: "success",
		Data:   &respData,
	})
}
