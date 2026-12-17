package mathtools

import (
	"math"
	"sort"
)

type HistogramBin struct {
	RangeFrom float64 `json:"range_from"`
	RangeTo   float64 `json:"range_to"`
	Count     int     `json:"count"`
	IsProfit  bool    `json:"is_profit"`
}

func CalculateSharpePerTrade(trades []float64) float64 {
	n := float64(len(trades))
	if n < 2 {
		return 0.0
	}

	var sum float64
	for _, t := range trades {
		sum += t
	}
	mean := sum / n

	var sqDiffSum float64
	for _, t := range trades {
		diff := t - mean
		sqDiffSum += diff * diff
	}
	stdDev := math.Sqrt(sqDiffSum / (n - 1))
	if stdDev == 0 {
		return 0.0
	}

	return mean / stdDev
}

func CalculateSortinoPerTrade(trades []float64) float64 {
	n := float64(len(trades))
	if n < 2 {
		return 0.0
	}

	var sum, downsideSqSum float64
	for _, t := range trades {
		sum += t
		if t < 0 {
			downsideSqSum += t * t
		}
	}
	mean := sum / n

	downsideDev := math.Sqrt(downsideSqSum / n)
	if downsideDev == 0 {
		return 0.0
	}

	return mean / downsideDev
}

func CalculateKellyCriterionPct(trades []float64) float64 {
	if len(trades) == 0 {
		return 0.0
	}

	var winsSum, lossesSum float64
	var winsCount, lossesCount int

	for _, t := range trades {
		if t > 0 {
			winsSum += t
			winsCount++
		} else if t < 0 {
			lossesSum += math.Abs(t)
			lossesCount++
		}
	}

	if winsCount == 0 || lossesCount == 0 {
		return 0.0
	}

	winProb := float64(winsCount) / float64(len(trades))
	avgWin := winsSum / float64(winsCount)
	avgLoss := lossesSum / float64(lossesCount)

	if avgLoss == 0 {
		return 0.0
	}

	winLossRatio := avgWin / avgLoss
	kelly := winProb - ((1.0 - winProb) / winLossRatio)

	return kelly * 100.0
}

func median(vals []float64) float64 {
	n := len(vals)
	if n == 0 {
		return 0.0
	}
	sorted := make([]float64, n)
	copy(sorted, vals)
	sort.Float64s(sorted)

	mid := n / 2
	if n%2 == 0 {
		return (sorted[mid-1] + sorted[mid]) / 2.0
	}
	return sorted[mid]
}

func CalculateMedianWinLoss(trades []float64) float64 {
	var wins, losses []float64
	for _, t := range trades {
		if t > 0 {
			wins = append(wins, t)
		} else if t < 0 {
			losses = append(losses, math.Abs(t))
		}
	}

	medLoss := median(losses)
	if medLoss == 0 {
		return 0.0
	}

	return median(wins) / medLoss
}

// BuildZeroCenteredHistogram builds a symmetric PnL distribution centered at 0
// with binsPerSide buckets for losses (left) and profits (right).
func BuildZeroCenteredHistogram(trades []float64, binsPerSide int) []HistogramBin {
	if binsPerSide < 1 {
		binsPerSide = 4
	}

	maxAbs := 0.0
	for _, t := range trades {
		if abs := math.Abs(t); abs > maxAbs {
			maxAbs = abs
		}
	}
	if maxAbs == 0 {
		maxAbs = 10.0
	}

	binWidth := maxAbs / float64(binsPerSide)
	totalBins := binsPerSide * 2
	bins := make([]HistogramBin, totalBins)

	// Left side: losses [-maxAbs ... 0)
	for i := 0; i < binsPerSide; i++ {
		from := -maxAbs + float64(i)*binWidth
		to := from + binWidth
		if i == binsPerSide-1 {
			to = 0.0
		}
		bins[i] = HistogramBin{
			RangeFrom: from,
			RangeTo:   to,
			Count:     0,
			IsProfit:  false,
		}
	}

	// Right side: profits [0 ... +maxAbs]
	for i := 0; i < binsPerSide; i++ {
		from := float64(i) * binWidth
		to := from + binWidth
		if i == binsPerSide-1 {
			to = maxAbs
		}
		bins[binsPerSide+i] = HistogramBin{
			RangeFrom: from,
			RangeTo:   to,
			Count:     0,
			IsProfit:  true,
		}
	}

	// Distribute trades into histogram bins
	for _, t := range trades {
		if t < 0 {
			idx := int((t + maxAbs) / binWidth)
			if idx < 0 {
				idx = 0
			}
			if idx >= binsPerSide {
				idx = binsPerSide - 1
			}
			bins[idx].Count++
		} else {
			idx := int(t / binWidth)
			if idx >= binsPerSide {
				idx = binsPerSide - 1
			}
			bins[binsPerSide+idx].Count++
		}
	}

	return bins
}
