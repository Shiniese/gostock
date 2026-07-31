package indicators

import (
	"math"
	"testing"
)

func almostEqual(a, b, epsilon float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	if math.IsInf(a, 0) && math.IsInf(b, 0) {
		return true
	}
	return math.Abs(a-b) < epsilon
}

func TestCleanNaN(t *testing.T) {
	data := []float64{math.NaN(), 1.0, math.NaN(), 3.0}
	CleanNaN(data)
	if data[0] != 0 || data[1] != 1 || data[2] != 0 || data[3] != 3 {
		t.Errorf("CleanNaN result: %v", data)
	}
}

func TestCleanInf(t *testing.T) {
	data := []float64{math.Inf(1), 1.0, math.Inf(-1), 3.0}
	CleanInf(data)
	if !almostEqual(data[0], 0, 1e-9) || data[1] != 1 || !almostEqual(data[2], 0, 1e-9) || data[3] != 3 {
		t.Errorf("CleanInf result: %v", data)
	}
}

func TestSMA(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5, 6}
	result := SMA(data, 3)
	expected := []float64{0, 0, 2, 3, 4, 5}
	for i := range expected {
		if !almostEqual(result[i], expected[i], 1e-9) {
			t.Errorf("SMA[%d] = %v, want %v", i, result[i], expected[i])
		}
	}
}

func TestEMA(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	result := EMA(data, 3)
	expected := []float64{0, 0, 2, 3, 4}
	for i := range expected {
		if !almostEqual(result[i], expected[i], 1e-4) {
			t.Errorf("EMA[%d] = %v, want %v", i, result[i], expected[i])
		}
	}
}

func TestMACD(t *testing.T) {
	closes := []float64{10, 10.5, 11, 10.8, 10.3, 10.7, 11.2, 11.5, 11.3, 11.8}
	macdLine, signalLine, histogram := MACD(closes)
	if len(macdLine) != len(closes) {
		t.Errorf("MACD length = %d, want %d", len(macdLine), len(closes))
	}
	if len(signalLine) != len(closes) {
		t.Errorf("Signal length = %d, want %d", len(signalLine), len(closes))
	}
	if len(histogram) != len(closes) {
		t.Errorf("Histogram length = %d, want %d", len(histogram), len(closes))
	}
	if !isFiniteProd(macdLine[len(macdLine)-1]) {
		t.Errorf("last MACD value should be finite, got %v", macdLine[len(macdLine)-1])
	}
}

func isFiniteProd(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func TestKDJ(t *testing.T) {
	highs := []float64{10, 11, 12, 11, 10, 11, 13, 14, 12, 11}
	lows := []float64{8, 9, 10, 9, 8, 9, 10, 11, 10, 9}
	closes := []float64{9, 10, 11, 10, 9, 10, 12, 13, 11, 10}
	k, _, j := STOCH(highs, lows, closes)
	if len(k) != len(closes) {
		t.Errorf("K length = %d, want %d", len(k), len(closes))
	}
	if !isFiniteProd(k[len(k)-1]) {
		t.Errorf("last K value should be finite, got %v", k[len(k)-1])
	}
	if !isFiniteProd(j[len(j)-1]) {
		t.Errorf("last J value should be finite, got %v", j[len(j)-1])
	}
}

func TestRSI(t *testing.T) {
	closes := []float64{10, 11, 12, 11, 10, 11, 12, 13, 12, 11}
	result := RSI(closes, 6)
	if len(result) != len(closes) {
		t.Errorf("RSI length = %d, want %d", len(result), len(closes))
	}
	if !isFiniteProd(result[len(result)-1]) {
		t.Errorf("last RSI value should be finite, got %v", result[len(result)-1])
	}
	for _, v := range result {
		if isFiniteProd(v) && (v < 0 || v > 100) {
			t.Errorf("RSI out of range: %v", v)
		}
	}
}
