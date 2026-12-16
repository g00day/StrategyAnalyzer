package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	mathtools "analyzer-backend/internal/service/math_tools"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type StrategyRisksData struct {
	Id                uuid.UUID                `json:"id"`
	Name              string                   `json:"name"`
	BaseCurrency      string                   `json:"base_currency"`
	Status            string                   `json:"status"`
	LastHeartbeatAt   *time.Time               `json:"last_heartbeat_at"`
	TotalTrades       int                      `json:"total_trades"`
	MaxDrawdownPct    float64                  `json:"max_drawdown_pct"`
	RecoveryFactor    float64                  `json:"recovery_factor"`
	VaR99Abs          float64                  `json:"var_99_abs"`
	EWMAVolatilityPct float64                  `json:"ewma_volatility_pct"`
	Histogram         []mathtools.HistogramBin `json:"histogram"`
	RiskRule          *repos.RiskRuleInstance  `json:"risk_rule"`
}

type StrategyRisksResponse struct {
	Status string             `json:"status"`
	Data   *StrategyRisksData `json:"data,omitempty"`
	Error  string             `json:"error,omitempty"`
}

func ReadStrategyRisksHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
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
			json.NewEncoder(w).Encode(StrategyRisksResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	tRepo := repos.Trade{DBConn: dbConn}
	allTrades, err := tRepo.ReadByStrategyId(strategyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
			Status: "error",
			Error:  "failed to read strategy trades",
		})
		return
	}

	// Filter closed trades only
	closedTrades := make([]repos.TradeInstance, 0, len(allTrades))
	for _, tr := range allTrades {
		if tr.IsActive || tr.ClosedAt == nil || tr.PnlAbs == nil {
			continue
		}
		closedTrades = append(closedTrades, tr)
	}

	// Sort chronologically to build accurate equity curve and EWMA sequence
	sort.Slice(closedTrades, func(i, j int) bool {
		return closedTrades[i].ClosedAt.Before(*closedTrades[j].ClosedAt)
	})

	pnls := make([]float64, len(closedTrades))
	for i, tr := range closedTrades {
		pnls[i] = *tr.PnlAbs
	}

	curveBalances, netProfit, _ := mathtools.CalculateCurve(strategy.InitialBalance, pnls)
	maxDrawdownPct, maxDrawdownAbs := mathtools.CalculateMaxDrawdown(curveBalances)
	recoveryFactor := mathtools.CalculateRecoveryFactor(netProfit, maxDrawdownAbs)
	ewmaVolPct, var99Abs := mathtools.CalculateEWMAVolatilityAndVaR99(strategy.InitialBalance, pnls, mathtools.DefaultEWMAAlpha)

	// Build 8 bins total: 4 for losses and 4 for profits
	rawHistogram := mathtools.BuildZeroCenteredHistogram(pnls, 4)
	for i := range rawHistogram {
		rawHistogram[i].RangeFrom = roundTo(rawHistogram[i].RangeFrom, 2)
		rawHistogram[i].RangeTo = roundTo(rawHistogram[i].RangeTo, 2)
	}

	// Fetch existing risk rule for the bottom "Automatic shutdown" section
	rrRepo := repos.RiskRule{DBConn: dbConn}
	rules, err := rrRepo.ReadByStrategyId(strategyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyRisksResponse{
			Status: "error",
			Error:  "failed to read strategy risk rules",
		})
		return
	}

	var activeRule *repos.RiskRuleInstance
	if len(rules) > 0 {
		activeRule = &rules[0]
	}

	risksData := StrategyRisksData{
		Id:                strategyID,
		Name:              strategy.Name,
		BaseCurrency:      strategy.BaseCurrency,
		Status:            strategy.Status,
		LastHeartbeatAt:   strategy.LastHeartbeatAt,
		TotalTrades:       len(pnls),
		MaxDrawdownPct:    roundTo(maxDrawdownPct, 2),
		RecoveryFactor:    roundTo(recoveryFactor, 2),
		VaR99Abs:          roundTo(var99Abs, 2),
		EWMAVolatilityPct: roundTo(ewmaVolPct, 2),
		Histogram:         rawHistogram,
		RiskRule:          activeRule,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(StrategyRisksResponse{
		Status: "success",
		Data:   &risksData,
	})
}
