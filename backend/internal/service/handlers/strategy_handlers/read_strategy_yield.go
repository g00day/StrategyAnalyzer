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

type StrategyAnalyticsData struct {
	Id                 uuid.UUID                `json:"id"`
	Name               string                   `json:"name"`
	BaseCurrency       string                   `json:"base_currency"`
	Status             string                   `json:"status"`
	LastHeartbeatAt    *time.Time               `json:"last_heartbeat_at"`
	TotalTrades        int                      `json:"total_trades"`
	SharpePerTrade     float64                  `json:"sharpe_per_trade"`
	SortinoPerTrade    float64                  `json:"sortino_per_trade"`
	KellyCriterionPct  float64                  `json:"kelly_criterion_pct"`
	MedianWinLoss      float64                  `json:"median_win_loss"`
	AvgDurationSeconds int64                    `json:"avg_duration_seconds"`
	AvgDurationMinutes float64                  `json:"avg_duration_minutes"`
	Histogram          []mathtools.HistogramBin `json:"histogram"`
}

type StrategyAnalyticsResponse struct {
	Status string                 `json:"status"`
	Data   *StrategyAnalyticsData `json:"data,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

func ReadStrategyYieldHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userID, ok := r.Context().Value(middlewares.UserIDKey).(int32)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
			Status: "error",
			Error:  "unauthorized: user identity not found",
		})
		return
	}

	strategyID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
			Status: "error",
			Error:  "invalid strategy id",
		})
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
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
			json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
				Status: "error",
				Error:  "strategy not found",
			})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
			Status: "error",
			Error:  "failed to read strategy",
		})
		return
	}

	if strategy.UserId != userID {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
			Status: "error",
			Error:  "strategy not found",
		})
		return
	}

	tRepo := repos.Trade{DBConn: dbConn}
	allTrades, err := tRepo.ReadByStrategyId(strategyID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
			Status: "error",
			Error:  "failed to read strategy trades",
		})
		return
	}

	var pnls []float64
	var totalDurationSec float64

	// Filter only closed trades and accumulate PnLs and durations
	for _, tr := range allTrades {
		if tr.IsActive || tr.ClosedAt == nil || tr.PnlAbs == nil {
			continue
		}
		pnls = append(pnls, *tr.PnlAbs)

		dur := tr.ClosedAt.Sub(tr.OpenedAt).Seconds()
		if dur > 0 {
			totalDurationSec += dur
		}
	}

	totalTrades := len(pnls)
	var avgDurSec int64
	var avgDurMin float64
	if totalTrades > 0 {
		avgSecFloat := totalDurationSec / float64(totalTrades)
		avgDurSec = int64(avgSecFloat)
		avgDurMin = roundTo(avgSecFloat/60.0, 1)
	}

	sharpe := mathtools.CalculateSharpePerTrade(pnls)
	sortino := mathtools.CalculateSortinoPerTrade(pnls)
	kelly := mathtools.CalculateKellyCriterionPct(pnls)
	medianWL := mathtools.CalculateMedianWinLoss(pnls)

	// Build 8 bins total: 4 for losses and 4 for profits
	rawHistogram := mathtools.BuildZeroCenteredHistogram(pnls, 4)
	for i := range rawHistogram {
		rawHistogram[i].RangeFrom = roundTo(rawHistogram[i].RangeFrom, 2)
		rawHistogram[i].RangeTo = roundTo(rawHistogram[i].RangeTo, 2)
	}

	analytics := StrategyAnalyticsData{
		Id:                 strategyID,
		Name:               strategy.Name,
		BaseCurrency:       strategy.BaseCurrency,
		Status:             strategy.Status,
		LastHeartbeatAt:    strategy.LastHeartbeatAt,
		TotalTrades:        totalTrades,
		SharpePerTrade:     roundTo(sharpe, 2),
		SortinoPerTrade:    roundTo(sortino, 2),
		KellyCriterionPct:  roundTo(kelly, 1),
		MedianWinLoss:      roundTo(medianWL, 2),
		AvgDurationSeconds: avgDurSec,
		AvgDurationMinutes: avgDurMin,
		Histogram:          rawHistogram,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(StrategyAnalyticsResponse{
		Status: "success",
		Data:   &analytics,
	})
}
