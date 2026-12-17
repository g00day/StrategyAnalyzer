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

// CalculateCramerLundbergRiskOfRuin computes the exact Cramér-Lundberg asymptotic ruin probability
// for a given capital buffer (e.g. ruinBuffer = initialBalance * 0.5 for a 50% drawdown limit).
// Returns a percentage in [0.0, 100.0].
func CalculateCramerLundbergRiskOfRuin(trades []float64, ruinBuffer float64) float64 {
	n := len(trades)
	if n == 0 || ruinBuffer <= 0 {
		return 100.0
	}

	var sum, minPnl float64
	for _, pnl := range trades {
		sum += pnl
		if pnl < minPnl {
			minPnl = pnl
		}
	}

	// If expected value <= 0, asymptotic ruin probability is 100%
	mean := sum / float64(n)
	if mean <= 0 {
		return 100.0
	}
	// If there are no losing trades in history, ruin probability is 0%
	if minPnl >= 0 {
		return 0.0
	}

	// Moment generating function M(R) = (1/N) * sum(exp(-R * pnl_i)) - 1
	mgf := func(r float64) float64 {
		var acc float64
		for _, pnl := range trades {
			// Guard against float64 overflow (exp(709) ~ 8.2e307)
			exponent := -r * pnl
			if exponent > 700 {
				return math.Inf(1)
			}
			acc += math.Exp(exponent)
		}
		return (acc / float64(n)) - 1.0
	}

	// Find upper bound where M(R) > 0
	low := 1e-12
	high := 1.0 / math.Abs(minPnl)
	// Cap high so -high * minPnl never exceeds ~700
	maxSafeHigh := 700.0 / math.Abs(minPnl)

	for {
		val := mgf(high)
		if math.IsInf(val, 1) || math.IsNaN(val) || val > 0 {
			break
		}
		high *= 2.0
		if high > maxSafeHigh {
			high = maxSafeHigh
			break
		}
	}

	// Solve M(R) = 0 via bisection (60 iterations give ~1e-18 precision)
	for i := 0; i < 60; i++ {
		mid := 0.5 * (low + high)
		val := mgf(mid)
		if math.IsInf(val, 1) || math.IsNaN(val) || val >= 0 {
			high = mid
		} else {
			low = mid
		}
	}

	lundbergR := 0.5 * (low + high)
	rorPct := math.Exp(-lundbergR*ruinBuffer) * 100.0

	if rorPct > 100.0 {
		return 100.0
	}
	if rorPct < 0.0 {
		return 0.0
	}
	return rorPct
}

// RunMonteCarloSimulation executes Monte Carlo simulations ("bootstraping" or "reshuffling"),
// builds sample trajectories, percentile bands, final equity histogram, and computes
// asymptotic Risk of Ruin using the Cramér-Lundberg model.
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
	scratch := make([]float64, n)

	for iter := 0; iter < iterations; iter++ {
		balance := initialBalance
		peak := initialBalance
		maxDDPct := 0.0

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
	}

	finalHistogram := buildFinalEquityHistogram(finalEquities, initialBalance, 10)

	sort.Float64s(finalEquities)
	sort.Float64s(maxDrawdowns)

	medianFinal := sortedPercentile(finalEquities, 50.0)
	worstCaseDD := maxDrawdowns[0]

	// Calculate exact Cramér-Lundberg Risk of Ruin for a 50% capital buffer
	ruinBuffer := initialBalance * 0.5
	riskOfRuin := CalculateCramerLundbergRiskOfRuin(trades, ruinBuffer)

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
