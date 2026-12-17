package workers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	mathtools "analyzer-backend/internal/service/math_tools"
	"context"
	"encoding/json"
	"log"
	"sort"
	"time"
)

const (
	defaultMonteCarloInterval  = 30 * time.Minute
	minBootstrapIterations     = 500
	maxBootstrapIterations     = 10_000
	bootstrapTradesMultiplier  = 25
	maxSampleTrajectoriesCap   = 150
	minSampleTrajectoriesFloor = 10
)

type MonteCarloWorker struct {
	Interval time.Duration
}

func (w *MonteCarloWorker) Start(ctx context.Context) {
	interval := w.Interval
	if interval <= 0 {
		interval = defaultMonteCarloInterval
	}

	log.Printf("--- MonteCarloWorker started (interval: %s) ---", interval)

	// Run initial recalculation immediately on startup
	w.recalculateAll(ctx)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("--- MonteCarloWorker stopping ---")
			return
		case <-ticker.C:
			w.recalculateAll(ctx)
		}
	}
}

func (w *MonteCarloWorker) recalculateAll(ctx context.Context) {
	start := time.Now()

	dbConn, err := db.GetDBConnection()
	if err != nil {
		log.Printf("MonteCarloWorker: failed to get DB connection: %v", err)
		return
	}
	defer dbConn.Close(ctx)

	sRepo := repos.Strategy{DBConn: dbConn}
	tRepo := repos.Trade{DBConn: dbConn}
	mcRepo := repos.MonteCarloSimulation{DBConn: dbConn}

	strategies, err := sRepo.ReadAll()
	if err != nil {
		log.Printf("MonteCarloWorker: failed to read strategies: %v", err)
		return
	}

	methods := []string{
		mathtools.MonteCarloBootstrapping,
		mathtools.MonteCarloReshuffling,
	}

	updatedCount := 0
	for _, strategy := range strategies {
		if ctx.Err() != nil {
			return
		}
		if strategy.Id == nil {
			continue
		}

		allTrades, err := tRepo.ReadByStrategyId(*strategy.Id)
		if err != nil {
			log.Printf("MonteCarloWorker: failed to read trades for strategy %s: %v", strategy.Id, err)
			continue
		}

		closedTrades := make([]repos.TradeInstance, 0, len(allTrades))
		for _, tr := range allTrades {
			if tr.IsActive || tr.ClosedAt == nil || tr.PnlAbs == nil {
				continue
			}
			closedTrades = append(closedTrades, tr)
		}

		if len(closedTrades) == 0 {
			continue
		}

		// Sort closed trades chronologically
		sort.Slice(closedTrades, func(i, j int) bool {
			return closedTrades[i].ClosedAt.Before(*closedTrades[j].ClosedAt)
		})

		pnls := make([]float64, len(closedTrades))
		for i, tr := range closedTrades {
			pnls[i] = *tr.PnlAbs
		}

		for _, method := range methods {
			// Skip recalculation if trade count hasn't changed since last run
			existing, err := mcRepo.Read(*strategy.Id, method)
			if err == nil && int(existing.TradesCount) == len(pnls) {
				continue
			}

			iterations := len(pnls)
			if method == mathtools.MonteCarloBootstrapping {
				iterations = calculateOptimalBootstrapIterations(len(pnls))
			}
			sampleCount := calculateSampleTrajectoriesCount(iterations)

			simResult, err := mathtools.RunMonteCarloSimulation(
				strategy.InitialBalance,
				pnls,
				iterations,
				method,
				sampleCount,
			)
			if err != nil {
				log.Printf("MonteCarloWorker: simulation failed (strategy=%s, method=%s): %v", strategy.Id, method, err)
				continue
			}

			curvesJSON, err := json.Marshal(simResult.CurvesPayload)
			if err != nil {
				log.Printf("MonteCarloWorker: failed to marshal curves (strategy=%s): %v", strategy.Id, err)
				continue
			}

			_, err = mcRepo.Create(repos.MonteCarloSimulationInstance{
				StrategyId:              *strategy.Id,
				TradesCount:             int32(simResult.TradesCount),
				Iterations:              int32(simResult.Iterations),
				Method:                  simResult.Method,
				RiskOfRuinPct:           simResult.RiskOfRuinPct,
				MedianFinalEquity:       simResult.MedianFinalEquity,
				WorstCaseDrawdownPct:    simResult.WorstCaseDrawdownPct,
				EquityCurvesPercentiles: curvesJSON,
				CalculatedAt:            time.Now().UTC(),
			})
			if err != nil {
				log.Printf("MonteCarloWorker: failed to save result (strategy=%s, method=%s): %v", strategy.Id, method, err)
				continue
			}
			updatedCount++
		}
	}

	log.Printf("--- MonteCarloWorker cycle finished in %s (updated %d simulations) ---", time.Since(start).Round(time.Millisecond), updatedCount)
}

func calculateOptimalBootstrapIterations(tradesCount int) int {
	iters := tradesCount * bootstrapTradesMultiplier
	if iters < minBootstrapIterations {
		return minBootstrapIterations
	}
	if iters > maxBootstrapIterations {
		return maxBootstrapIterations
	}
	return iters
}

func calculateSampleTrajectoriesCount(iterations int) int {
	samples := iterations / 10
	if samples < minSampleTrajectoriesFloor {
		samples = minSampleTrajectoriesFloor
	}
	if samples > maxSampleTrajectoriesCap {
		samples = maxSampleTrajectoriesCap
	}
	if samples > iterations {
		return iterations
	}
	return samples
}
