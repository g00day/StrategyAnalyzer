package mathtools

import "math"

// DefaultEWMAAlpha is standard RiskMetrics decay factor (lambda = 0.94)
const DefaultEWMAAlpha = 0.94

// ZScore99 is the 99% one-tailed normal distribution quantile
const ZScore99 = 2.3263

// CalculateMaxDrawdown computes both relative (%) and absolute max drawdown from the equity curve.
// MaxDrawdownPct is returned as a negative or zero value (e.g. -3.28).
func CalculateMaxDrawdown(curve []float64) (maxDrawdownPct float64, maxDrawdownAbs float64) {
	if len(curve) < 2 {
		return 0.0, 0.0
	}

	peak := curve[0]
	for _, balance := range curve {
		if balance > peak {
			peak = balance
		}

		ddAbs := peak - balance
		if ddAbs > maxDrawdownAbs {
			maxDrawdownAbs = ddAbs
		}

		if peak > 0 {
			ddPct := ((balance - peak) / peak) * 100.0
			if ddPct < maxDrawdownPct {
				maxDrawdownPct = ddPct
			}
		}
	}

	return maxDrawdownPct, maxDrawdownAbs
}

// CalculateRecoveryFactor returns NetProfit / MaxDrawdownAbs.
func CalculateRecoveryFactor(netProfit float64, maxDrawdownAbs float64) float64 {
	if maxDrawdownAbs <= 0 {
		return 0.0
	}
	return netProfit / maxDrawdownAbs
}

// CalculateEWMAVolatilityAndVaR99 calculates EWMA volatility (%) and 99% VaR (abs currency)
// using RiskMetrics recursion: variance_t = lambda * variance_{t-1} + (1 - lambda) * r_t^2.
func CalculateEWMAVolatilityAndVaR99(initialBalance float64, trades []float64, lambda float64) (ewmaVolPct float64, var99Abs float64) {
	if len(trades) == 0 {
		return 0.0, 0.0
	}
	if lambda <= 0 || lambda >= 1 {
		lambda = DefaultEWMAAlpha
	}

	// Calculate relative returns per trade if initialBalance is available
	returns := make([]float64, len(trades))
	runningBalance := initialBalance
	for i, pnl := range trades {
		if runningBalance > 0 {
			returns[i] = pnl / runningBalance
			runningBalance += pnl
		} else {
			returns[i] = 0.0
		}
	}

	// Initialize variance with the first observation squared
	variancePct := returns[0] * returns[0]
	varianceAbs := trades[0] * trades[0]

	for i := 1; i < len(trades); i++ {
		variancePct = lambda*variancePct + (1.0-lambda)*(returns[i]*returns[i])
		varianceAbs = lambda*varianceAbs + (1.0-lambda)*(trades[i]*trades[i])
	}

	stdDevPct := math.Sqrt(variancePct)
	stdDevAbs := math.Sqrt(varianceAbs)

	ewmaVolPct = stdDevPct * 100.0
	var99Abs = stdDevAbs * ZScore99

	return ewmaVolPct, var99Abs
}
