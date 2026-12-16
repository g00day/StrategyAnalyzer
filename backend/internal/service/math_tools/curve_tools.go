package mathtools

import "math"

func CalculateCurve(initialBalance float64, trades []float64) ([]float64, float64, float64) {
	curveVector := make([]float64, len(trades)+1)
	curveVector[0] = initialBalance

	for i, trade := range trades {
		curveVector[i+1] = curveVector[i] + trade
	}

	finalBalance := curveVector[len(curveVector)-1]
	absTotalYield := finalBalance - initialBalance

	var pctTotalYield float64
	if initialBalance != 0 {
		pctTotalYield = (absTotalYield / initialBalance) * 100.0
	}

	return curveVector, absTotalYield, pctTotalYield
}

func CalculateNetPositiveTradesRatio(trades []float64) float64 {
	n := len(trades)
	cnt := 0 // positive trades counter

	if n == 0 {
		return 0.0
	}

	for _, trade := range trades {
		if trade > 0.0 {
			cnt++
		}
	}

	return (float64(cnt) / float64(n)) * 100.0
}

func CalculateProfitFactor(trades []float64) float64 {
	var grossProfit, grossLoss float64
	for _, t := range trades {
		if t > 0 {
			grossProfit += t
		} else if t < 0 {
			grossLoss += math.Abs(t)
		}
	}

	if grossLoss == 0 {
		if grossProfit > 0 {
			return grossProfit // или 0 / специальное значение при отсутствии убыточных сделок
		}
		return 0.0
	}

	return grossProfit / grossLoss
}

func CalculateExpectancy(trades []float64) float64 {
	n := len(trades)
	if n == 0 {
		return 0.0
	}

	// 1. find min and max of trades
	minVal, maxVal := trades[0], trades[0]
	for _, t := range trades {
		if t < minVal {
			minVal = t
		}
		if t > maxVal {
			maxVal = t
		}
	}

	// if min and max are equal then E[x]=min=max
	if minVal == maxVal {
		return minVal
	}

	// 2. Calculate amount of bins
	numBins := int(math.Ceil(math.Log2(float64(n)))) + 1
	if numBins < 1 {
		numBins = 1
	}

	binWidth := (maxVal - minVal) / float64(numBins)
	counts := make([]int, numBins)

	// 3. distribute trades
	for _, t := range trades {
		idx := int((t - minVal) / binWidth)
		if idx >= numBins {
			idx = numBins - 1
		}
		counts[idx]++
	}

	// 4. Calculate expectancy: summ of (bin_mid * bin_probability)
	expectancy := 0.0
	totalTrades := float64(n)

	for i, count := range counts {
		if count == 0 {
			continue
		}
		binCenter := minVal + (float64(i)+0.5)*binWidth
		probability := float64(count) / totalTrades
		expectancy += binCenter * probability
	}

	return expectancy
}
