package indicators

import (
	"math"

	"github.com/markcheno/go-talib"
)

// CleanNaN replaces NaN values with 0.
func CleanNaN(s []float64) {
	for i := range s {
		if math.IsNaN(s[i]) {
			s[i] = 0
		}
	}
}

// CleanInf replaces Inf values with 0.
func CleanInf(s []float64) {
	for i := range s {
		if math.IsInf(s[i], 0) {
			s[i] = 0
		}
	}
}

// SMA computes the simple moving average.
// Leading positions (where the window isn't full) are set to 0.
func SMA(data []float64, period int) []float64 {
	result := talib.Sma(data, period)
	CleanNaN(result)
	return result
}

// SMAEM computes the East Money (TDX) style weighted moving average.
// Y[i] = (X[i]*M + Y[i-1]*(N-M)) / N with Y[0] = X[0].
// SMA(X,N,1) is the Wilder-style smoothing used by the official RSI formula.
func SMAEM(data []float64, n, m int) []float64 {
	result := make([]float64, len(data))
	if n <= 0 || m <= 0 || len(data) == 0 {
		return result
	}
	result[0] = data[0]
	for i := 1; i < len(data); i++ {
		result[i] = (data[i]*float64(m) + result[i-1]*float64(n-m)) / float64(n)
	}
	return result
}

// EMA computes the exponential moving average.
func EMA(data []float64, period int) []float64 {
	result := talib.Ema(data, period)
	CleanNaN(result)
	return result
}

// MACD computes MACD line, signal line, and histogram.
func MACD(closes []float64) (macdLine, signalLine, histogram []float64) {
	macdLine, signalLine, histogram = talib.Macd(closes, 12, 26, 9)
	CleanNaN(macdLine)
	CleanNaN(signalLine)
	CleanNaN(histogram)
	CleanInf(macdLine)
	CleanInf(signalLine)
	CleanInf(histogram)
	return
}

// MACDEM computes the East Money style MACD (histogram * 2).
func MACDEM(closes []float64) (macdLine, signalLine, histogram []float64) {
	macdLine, signalLine, histogram = MACD(closes)
	for i := range histogram {
		histogram[i] *= 2
	}
	return
}

// STOCH computes KDJ (Stochastic) values using a NaN-safe approach.
func STOCH(highs, lows, closes []float64) (k, d, j []float64) {
	n := len(highs)
	resultK := make([]float64, n)
	resultD := make([]float64, n)
	resultJ := make([]float64, n)

	kPeriod := 9
	rsv := make([]float64, n)
	for i := range rsv {
		rsv[i] = math.NaN()
	}

	for i := kPeriod - 1; i < n; i++ {
		highest := highs[i]
		lowest := lows[i]
		for jj := 0; jj < kPeriod; jj++ {
			idx := i - jj
			if highs[idx] > highest {
				highest = highs[idx]
			}
			if lows[idx] < lowest {
				lowest = lows[idx]
			}
		}
		range_ := highest - lowest
		if range_ > 0 {
			rsv[i] = 100.0 * (closes[i] - lowest) / range_
		} else {
			rsv[i] = 50.0
		}
	}

	for i := 0; i < n; i++ {
		if !isFinite(rsv[i]) {
			continue
		}
		if i == 0 || !isFinite(resultK[i-1]) {
			resultK[i] = rsv[i]
		} else {
			resultK[i] = (rsv[i] + resultK[i-1]*2) / 3
		}
	}

	for i := 0; i < n; i++ {
		if !isFinite(resultK[i]) {
			continue
		}
		if i == 0 || !isFinite(resultD[i-1]) {
			resultD[i] = resultK[i]
		} else {
			resultD[i] = (resultK[i] + resultD[i-1]*2) / 3
		}
	}

	for i := 0; i < n; i++ {
		if isFinite(resultK[i]) && isFinite(resultD[i]) {
			resultJ[i] = 3*resultK[i] - 2*resultD[i]
		} else {
			resultJ[i] = 0
		}
	}

	CleanNaN(resultK)
	CleanNaN(resultD)
	CleanNaN(resultJ)

	return resultK, resultD, resultJ
}

// Shift shifts an array right by n positions, filling empty positions with fill.
func Shift(arr []float64, n int, fill float64) []float64 {
	out := make([]float64, len(arr))
	for i := range out {
		out[i] = fill
	}
	if n < len(arr) {
		copy(out[n:], arr[:len(arr)-n])
	}
	return out
}

// SafeShift safely returns arr[i-shift] or 0 if out of bounds.
func SafeShift(arr []float64, i int, shift int) float64 {
	if i >= shift {
		return arr[i-shift]
	}
	return 0
}

// RSI computes the Relative Strength Index using the East Money formula:
// RSI = SMA(MAX(CLOSE-LC,0),N,1) / SMA(ABS(CLOSE-LC),N,1) * 100
// where SMA(X,N,1) is the Wilder-style smoothing (see SMAEM).
func RSI(closes []float64, period int) []float64 {
	result := make([]float64, len(closes))
	gains := make([]float64, len(closes))
	losses := make([]float64, len(closes))

	for i := 1; i < len(closes); i++ {
		diff := closes[i] - closes[i-1]
		if diff > 0 {
			gains[i] = diff
		} else {
			losses[i] = -diff
		}
	}

	avgGain := SMAEM(gains, period, 1)
	avgLoss := SMAEM(losses, period, 1)

	for i := 0; i < len(closes); i++ {
		denom := avgGain[i] + avgLoss[i]
		if denom == 0 {
			if avgGain[i] == 0 {
				result[i] = 50
			} else {
				result[i] = 100
			}
		} else {
			result[i] = 100 * avgGain[i] / denom
		}
	}

	return result
}
