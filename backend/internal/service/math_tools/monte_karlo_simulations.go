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

// EquityPercentiles holds percentile curves across all iterations per trade step.
type EquityPercentiles struct {
	P5  []float64 `json:"p5"`
	P25 []float64 `json:"p25"`
	P50 []float64 `json:"p50"`
	P75 []float64 `json:"p75"`
	P95 []float64 `json:"p95"`
}

// MonteCarloCurvesPayload is stored in the equity_curves_percentiles JSONB column
// and contains percentile bands, sample trajectories for the line chart,
// and the final balance distribution histogram.
type MonteCarloCurvesPayload struct {
	Percentiles           EquityPercentiles `json:"percentiles"`
	SampleTrajectories    [][]float64       `json:"sample_trajectories"`
	FinalBalanceHistogram []HistogramBin    `json:"final_balance_histogram"`
}

// MonteCarloResult holds all computed simulation metrics and chart datasets.
type MonteCarloResult struct {
	TradesCount          int                     `json:"trades_count"`
	Iterations           int                     `json:"iterations"`
	Method               string                  `json:"method"`
	RiskOfRuinPct        float64                 `json:"risk_of_ruin_pct"`
	MedianFinalEquity    float64                 `json:"median_final_equity"`
	WorstCaseDrawdownPct float64                 `json:"worst_case_drawdown_pct"`
	CurvesPayload        MonteCarloCurvesPayload `json:"curves_payload"`
}

func roundFloat(val float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(val*pow) / pow
}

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

// buildFinalEquityHistogram groups simulated final balances into numBins buckets.
func buildFinalEquityHistogram(finalEquities []float64, initialBalance float64, numBins int) []HistogramBin {
	if len(finalEquities) == 0 {
		return []HistogramBin{}
	}
	if numBins < 1 {
		numBins = 10
	}

	minVal, maxVal := finalEquities[0], finalEquities[0]
	for _, eq := range finalEquities {
		if eq < minVal {
			minVal = eq
		}
		if eq > maxVal {
			maxVal = eq
		}
	}

	if minVal == maxVal {
		minVal -= 10.0
		maxVal += 10.0
	}

	binWidth := (maxVal - minVal) / float64(numBins)
	bins := make([]HistogramBin, numBins)

	for i := 0; i < numBins; i++ {
		from := minVal + float64(i)*binWidth
		to := from + binWidth
		if i == numBins-1 {
			to = maxVal
		}
		mid := (from + to) / 2.0
		bins[i] = HistogramBin{
			RangeFrom: roundFloat(from, 2),
			RangeTo:   roundFloat(to, 2),
			Count:     0,
			IsProfit:  mid >= initialBalance,
		}
	}

	for _, eq := range finalEquities {
		idx := int((eq - minVal) / binWidth)
		if idx < 0 {
			idx = 0
		}
		if idx >= numBins {
			idx = numBins - 1
		}
		bins[idx].Count++
	}

	return bins
}

// RunMonteCarloSimulation executes Monte Carlo simulations ("bootstraping" or "reshuffling")
// and builds sample trajectories, percentile bands, and final equity histogram.
func RunMonteCarloSimulation(
	initialBalance float64,
	trades []float64,
	iterations int,
	method string,
	sampleCount int,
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
	if sampleCount <= 0 || sampleCount > iterations {
		sampleCount = min(15, iterations)
	}

	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))

	// 50% balance drop threshold
	ruinThreshold := initialBalance * 0.5

	numSteps := n + 1
	curvesByStep := make([][]float64, numSteps)
	for s := range curvesByStep {
		curvesByStep[s] = make([]float64, iterations)
	}

	sampleTrajectories := make([][]float64, sampleCount)
	for i := 0; i < sampleCount; i++ {
		sampleTrajectories[i] = make([]float64, numSteps)
	}

	finalEquities := make([]float64, iterations)
	maxDrawdowns := make([]float64, iterations)
	ruinedCount := 0
	scratch := make([]float64, n)

	for iter := 0; iter < iterations; iter++ {
		balance := initialBalance
		peak := initialBalance
		maxDDPct := 0.0
		isRuined := initialBalance > 0 && balance <= ruinThreshold

		curvesByStep[0][iter] = balance
		if iter < sampleCount {
			sampleTrajectories[iter][0] = roundFloat(balance, 2)
		}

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
			if iter < sampleCount {
				sampleTrajectories[iter][step+1] = roundFloat(balance, 2)
			}

			if initialBalance > 0 && balance <= ruinThreshold {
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

	finalHistogram := buildFinalEquityHistogram(finalEquities, initialBalance, 10)

	sort.Float64s(finalEquities)
	sort.Float64s(maxDrawdowns)

	medianFinal := sortedPercentile(finalEquities, 50.0)
	worstCaseDD := maxDrawdowns[0]
	riskOfRuin := (float64(ruinedCount) / float64(iterations)) * 100.0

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
		TradesCount:          n,
		Iterations:           iterations,
		Method:               method,
		RiskOfRuinPct:        roundFloat(riskOfRuin, 2),
		MedianFinalEquity:    roundFloat(medianFinal, 2),
		WorstCaseDrawdownPct: roundFloat(worstCaseDD, 2),
		CurvesPayload: MonteCarloCurvesPayload{
			Percentiles:           percentiles,
			SampleTrajectories:    sampleTrajectories,
			FinalBalanceHistogram: finalHistogram,
		},
	}, nil
}
