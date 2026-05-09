package indicators

import "math"

func cleanNan(arr []float64) {
	for i, v := range arr {
		if math.IsNaN(v) {
			arr[i] = 0
		}
	}
}

func cleanInf(arr []float64) {
	for i, v := range arr {
		if math.IsInf(v, 0) {
			arr[i] = 0
		}
	}
}

func shift(arr []float64, n int, fill float64) []float64 {
	out := make([]float64, len(arr))

	for i := range n {
		out[i] = fill
	}

	copy(out[n:], arr[:len(arr)-n])

	return out
}

func diff(arr []float64) []float64 {
	out := make([]float64, len(arr))
	if len(arr) > 0 {
		out[0] = 0
		for i := 1; i < len(arr); i++ {
			out[i] = arr[i] - arr[i-1]
		}
	}
	return out
}

func whereGreater(a, b []float64) []float64 {
	out := make([]float64, len(a))
	for i := range a {
		if a[i] > b[i] {
			out[i] = a[i]
		}
	}
	return out
}

func safeShift(arr []float64, i, shift int) float64 {
	if i-shift >= 0 {
		return arr[i-shift]
	}
	return 0
}
