package mathtools

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

const (
	MonteCarloBootstrapping = "bootstraping"
	MonteCarloReshuffling   = "reshuffling"
)

// EquityPercentiles holds the distribution of equity values across all iterations
// for each trade step (index 0 is initialBalance, index N is after N trades).
type EquityPercentiles struct {
	P5  []float64 `json:"p5"`
	P25 []float64 `json:"p25"`
	P50 []float64 `json:"p50"`
	P75 []float64 `json:"p75"`
	P95 []float64 `json:"p95"`
}

// MonteCarloResult contains aggregated risk metrics and percentile equity curves.
type MonteCarloResult struct {
	TradesCount             int               `json:"trades_count"`
	Iterations              int               `json:"iterations"`
	Method                  string            `json:"method"`
	RiskOfRuinPct           float64           `json:"risk_of_ruin_pct"`
	MedianFinalEquity       float64           `json:"median_final_equity"`
	WorstCaseDrawdownPct    float64           `json:"worst_case_drawdown_pct"`
	EquityCurvesPercentiles EquityPercentiles `json:"equity_curves_percentiles"`
}

func roundFloat(val float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(val*pow) / pow
}

// sortedPercentile returns the p-th percentile (0..100) from a pre-sorted ascending slice
// using linear interpolation.
func sortedPercentile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0.0
	}
	if n == 1 || p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[n-1]
	}

	pos := (p / 100.0) * float64(n-1)
	lower := int(math.Floor(pos))
	upper := int(math.Ceil(pos))
	if lower == upper {
		return sorted[lower]
	}

	weight := pos - float64(lower)
	return sorted[lower]*(1.0-weight) + sorted[upper]*weight
}

// RunMonteCarloSimulation executes a Monte Carlo simulation over historical trade PnLs.
// - method: "bootstraping" (sampling with replacement) or "reshuffling" (random permutation).
// - ruinLevel: equity threshold at or below which the strategy is considered ruined (e.g. 0.0 or 0.5*initialBalance).
func RunMonteCarloSimulation(
	initialBalance float64,
	trades []float64,
	iterations int,
	method string,
	ruinLevel float64,
) (MonteCarloResult, error) {
	n := len(trades)
	if n == 0 {
		return MonteCarloResult{}, fmt.Errorf("trades slice cannot be empty")
	}
	if iterations <= 0 {
		return MonteCarloResult{}, fmt.Errorf("iterations must be greater than zero")
	}
	if method != MonteCarloBootstrapping && method != MonteCarloReshuffling {
		return MonteCarloResult{}, fmt.Errorf("unsupported simulation method: %s", method)
	}

	// Local PRNG avoids global mutex contention across concurrent HTTP requests
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))

	numSteps := n + 1
	// Transposed matrix [step][iteration] allows fast in-place sorting per step
	curvesByStep := make([][]float64, numSteps)
	for s := range curvesByStep {
		curvesByStep[s] = make([]float64, iterations)
	}

	finalEquities := make([]float64, iterations)
	maxDrawdowns := make([]float64, iterations)
	ruinedCount := 0

	// Scratch slice used for Fisher-Yates reshuffling without mutating input trades
	scratch := make([]float64, n)

	for iter := 0; iter < iterations; iter++ {
		balance := initialBalance
		peak := initialBalance
		maxDDPct := 0.0
		isRuined := balance <= ruinLevel

		curvesByStep[0][iter] = balance

		if method == MonteCarloReshuffling {
			copy(scratch, trades)
			rng.Shuffle(n, func(i, j int) {
				scratch[i], scratch[j] = scratch[j], scratch[i]
			})
		}

		for step := 0; step < n; step++ {
			var pnl float64
			if method == MonteCarloBootstrapping {
				pnl = trades[rng.IntN(n)]
			} else {
				pnl = scratch[step]
			}

			balance += pnl
			curvesByStep[step+1][iter] = balance

			if balance <= ruinLevel {
				isRuined = true
			}

			if balance > peak {
				peak = balance
			}
			if peak > 0 {
				ddPct := ((balance - peak) / peak) * 100.0
				if ddPct < maxDDPct {
					maxDDPct = ddPct
				}
			}
		}

		finalEquities[iter] = balance
		maxDrawdowns[iter] = maxDDPct
		if isRuined {
			ruinedCount++
		}
	}

	// Calculate summary metrics
	sort.Float64s(finalEquities)
	sort.Float64s(maxDrawdowns) // Ascending: index 0 is the deepest negative drawdown

	medianFinal := sortedPercentile(finalEquities, 50.0)
	// P5 of negative drawdowns represents the 95% worst-case drawdown scenario
	worstCaseDD := sortedPercentile(maxDrawdowns, 5.0)
	riskOfRuin := (float64(ruinedCount) / float64(iterations)) * 100.0

	// Extract percentile curves for each step
	percentiles := EquityPercentiles{
		P5:  make([]float64, numSteps),
		P25: make([]float64, numSteps),
		P50: make([]float64, numSteps),
		P75: make([]float64, numSteps),
		P95: make([]float64, numSteps),
	}

	for s := 0; s < numSteps; s++ {
		stepValues := curvesByStep[s]
		sort.Float64s(stepValues)

		percentiles.P5[s] = roundFloat(sortedPercentile(stepValues, 5.0), 2)
		percentiles.P25[s] = roundFloat(sortedPercentile(stepValues, 25.0), 2)
		percentiles.P50[s] = roundFloat(sortedPercentile(stepValues, 50.0), 2)
		percentiles.P75[s] = roundFloat(sortedPercentile(stepValues, 75.0), 2)
		percentiles.P95[s] = roundFloat(sortedPercentile(stepValues, 95.0), 2)
	}

	return MonteCarloResult{
		TradesCount:             n,
		Iterations:              iterations,
		Method:                  method,
		RiskOfRuinPct:           roundFloat(riskOfRuin, 2),
		MedianFinalEquity:       roundFloat(medianFinal, 2),
		WorstCaseDrawdownPct:    roundFloat(worstCaseDD, 2),
		EquityCurvesPercentiles: percentiles,
	}, nil
}
