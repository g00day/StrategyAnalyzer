package strategyhandlers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	mathtools "analyzer-backend/internal/service/math_tools"
	"analyzer-backend/internal/service/middlewares"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"sort"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type CurvePoint struct {
	Timestamp time.Time `json:"timestamp"`
	Balance   float64   `json:"balance"`
}

type StrategyOverviewData struct {
	Id              uuid.UUID    `json:"id"`
	Name            string       `json:"name"`
	BaseCurrency    string       `json:"base_currency"`
	Status          string       `json:"status"`
	LastHeartbeatAt *time.Time   `json:"last_heartbeat_at"`
	PeriodFrom      time.Time    `json:"period_from"`
	PeriodTo        time.Time    `json:"period_to"`
	YieldPct        float64      `json:"yield_pct"`
	CurrentBalance  float64      `json:"current_balance"`
	NetProfit       float64      `json:"net_profit"`
	WinRatePct      float64      `json:"win_rate_pct"`
	ProfitFactor    float64      `json:"profit_factor"`
	Expectancy      float64      `json:"expectancy"`
	Curve           []CurvePoint `json:"curve"`
}

type StrategyOverviewResponse struct {
	Status string                `json:"status"`
	Data   *StrategyOverviewData `json:"data,omitempty"`
	Error  string                `json:"error,omitempty"`
}

func roundTo(val float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(val*pow) / pow
}

func ReadStrategyOverviewHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StrategyOverviewResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyOverviewResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyOverviewResponse{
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
			json.NewEncoder(w).Encode(StrategyOverviewResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyOverviewResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(StrategyOverviewResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	tRepo := repos.Trade{DBConn: dbConn}
	allTrades, err := tRepo.ReadByStrategyId(strategyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyOverviewResponse{
			Status: "error",
			Error:  "failed to read strategy trades",
		})
		return
	}

	// filter only closed trades
	closedTrades := make([]repos.TradeInstance, 0, len(allTrades))
	for _, tr := range allTrades {
		if tr.IsActive || tr.ClosedAt == nil || tr.PnlAbs == nil {
			continue
		}
		closedTrades = append(closedTrades, tr)
	}

	// sort from old to new to correctly calculate yield curve
	sort.Slice(closedTrades, func(i, j int) bool {
		return closedTrades[i].ClosedAt.Before(*closedTrades[j].ClosedAt)
	})

	pnls := make([]float64, len(closedTrades))
	for i, tr := range closedTrades {
		pnls[i] = *tr.PnlAbs
	}

	curveBalances, netProfit, yieldPct := mathtools.CalculateCurve(strategy.InitialBalance, pnls)
	winRate := mathtools.CalculateNetPositiveTradesRatio(pnls)
	profitFactor := mathtools.CalculateProfitFactor(pnls)
	expectancy := mathtools.CalculateExpectancy(pnls)

	periodStart := strategy.CreatedAt
	periodEnd := time.Now().UTC()

	curve := make([]CurvePoint, len(curveBalances))
	curve[0] = CurvePoint{
		Timestamp: periodStart,
		Balance:   roundTo(curveBalances[0], 2),
	}
	for i, tr := range closedTrades {
		curve[i+1] = CurvePoint{
			Timestamp: *tr.ClosedAt,
			Balance:   roundTo(curveBalances[i+1], 2),
		}
	}

	currentBalance := curveBalances[len(curveBalances)-1]

	overview := StrategyOverviewData{
		Id:              strategyID,
		Name:            strategy.Name,
		BaseCurrency:    strategy.BaseCurrency,
		Status:          strategy.Status,
		LastHeartbeatAt: strategy.LastHeartbeatAt,
		PeriodFrom:      periodStart,
		PeriodTo:        periodEnd,
		YieldPct:        roundTo(yieldPct, 2),
		CurrentBalance:  roundTo(currentBalance, 2),
		NetProfit:       roundTo(netProfit, 2),
		WinRatePct:      roundTo(winRate, 2),
		ProfitFactor:    roundTo(profitFactor, 2),
		Expectancy:      roundTo(expectancy, 2),
		Curve:           curve,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(StrategyOverviewResponse{
		Status: "success",
		Data:   &overview,
	})
}
