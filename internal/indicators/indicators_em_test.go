package indicators

import "testing"

// TestSMAEM verifies the East Money (TDX) style SMA(X,N,M) smoothing:
// Y[i] = (X[i]*M + Y[i-1]*(N-M)) / N with Y[0] = X[0].
func TestSMAEM(t *testing.T) {
	data := []float64{10, 11, 12, 11, 10, 11}
	result := SMAEM(data, 3, 1)
	expected := []float64{10, 10.333333, 10.888889, 10.925926, 10.617284, 10.744856}
	for i := range expected {
		if !almostEqual(result[i], expected[i], 1e-4) {
			t.Errorf("SMAEM[%d] = %v, want %v", i, result[i], expected[i])
		}
	}
}

// TestRSIEMatchesEastMoney verifies RSI uses TDX SMA(X,N,1) (Wilder-style)
// smoothing instead of simple moving averages.
func TestRSIEMatchesEastMoney(t *testing.T) {
	closes := []float64{10, 11, 12, 11, 10, 11, 12, 13, 12, 11}
	result := RSI(closes, 6)
	if len(result) != len(closes) {
		t.Fatalf("RSI length = %d, want %d", len(result), len(closes))
	}
	if !almostEqual(result[9], 46.87, 1e-1) {
		t.Errorf("RSI[9] = %v, want ~46.87", result[9])
	}
}

// TestDMIEastMoney verifies PDI/MDI use a rolling SUM(14) and ADX uses
// MA(DX,6), matching the East Money formula.
func TestDMIEastMoney(t *testing.T) {
	n := 25
	highs := make([]float64, n)
	lows := make([]float64, n)
	closes := make([]float64, n)
	for i := 0; i < n; i++ {
		highs[i] = 10 + float64(i)
		lows[i] = 8 + float64(i)
		closes[i] = 9 + float64(i)
	}
	pdi, mdi, _, adx, adxr := DMI(highs, lows, closes)
	if !almostEqual(pdi[13], 46.43, 1e-1) {
		t.Errorf("PDI[13] = %v, want ~46.43", pdi[13])
	}
	if !almostEqual(pdi[14], 50, 1e-9) {
		t.Errorf("PDI[14] = %v, want 50", pdi[14])
	}
	if !almostEqual(mdi[14], 0, 1e-9) {
		t.Errorf("MDI[14] = %v, want 0", mdi[14])
	}
	if !almostEqual(adx[18], 100, 1e-9) {
		t.Errorf("ADX[18] = %v, want 100", adx[18])
	}
	if !almostEqual(adxr[24], 100, 1e-9) {
		t.Errorf("ADXR[24] = %v, want 100", adxr[24])
	}
}

// TestDMIEastMoneyDown verifies the -DM leg in a downtrend.
func TestDMIEastMoneyDown(t *testing.T) {
	n := 25
	highs := make([]float64, n)
	lows := make([]float64, n)
	closes := make([]float64, n)
	for i := 0; i < n; i++ {
		highs[i] = 30 - float64(i)
		lows[i] = 28 - float64(i)
		closes[i] = 29 - float64(i)
	}
	pdi, mdi, _, _, _ := DMI(highs, lows, closes)
	if !almostEqual(pdi[14], 0, 1e-9) {
		t.Errorf("PDI[14] = %v, want 0", pdi[14])
	}
	if !almostEqual(mdi[14], 50, 1e-9) {
		t.Errorf("MDI[14] = %v, want 50", mdi[14])
	}
}

// TestOBVEastMoney verifies OBV accumulation rules:
// close > prev -> +VOL, close < prev -> -VOL, close == prev -> 0.
func TestOBVEastMoney(t *testing.T) {
	closes := []float64{10, 11, 11, 10, 12}
	volumes := []float64{100, 200, 300, 400, 500}
	result := OBV(closes, volumes)
	expected := []float64{0, 200, 200, -200, 300}
	for i := range expected {
		if !almostEqual(result[i], expected[i], 1e-9) {
			t.Errorf("OBV[%d] = %v, want %v", i, result[i], expected[i])
		}
	}
}

// TestSAREastMoneyUp verifies SAR in a steady uptrend with AF stepping.
func TestSAREastMoneyUp(t *testing.T) {
	highs := []float64{10, 11, 12, 13, 14, 15, 16, 17}
	lows := []float64{8, 9, 10, 11, 12, 13, 14, 15}
	result := SAR(highs, lows, 4, 2, 20)
	expected := []float64{0, 0, 0, 8, 8.1, 8.336, 8.73584, 9.31697}
	for i := range expected {
		if !almostEqual(result[i], expected[i], 1e-4) {
			t.Errorf("SAR[%d] = %v, want %v", i, result[i], expected[i])
		}
	}
}

// TestSAREastMoneyReverse verifies SAR reverses to the previous EP.
func TestSAREastMoneyReverse(t *testing.T) {
	highs := []float64{10, 11, 12, 13, 12, 11, 10, 9}
	lows := []float64{8, 9, 10, 11, 10, 9, 8, 7}
	result := SAR(highs, lows, 4, 2, 20)
	if !almostEqual(result[3], 8, 1e-9) {
		t.Errorf("SAR[3] = %v, want 8", result[3])
	}
	if !almostEqual(result[6], 13, 1e-9) {
		t.Errorf("SAR[6] = %v, want 13 (previous EP after reversal)", result[6])
	}
	if !almostEqual(result[7], 12.9, 1e-9) {
		t.Errorf("SAR[7] = %v, want 12.9", result[7])
	}
}

// TestSAREastMoneyInitialDown verifies the initial trend defaults to down
// when the N-th bar does not make a new high.
func TestSAREastMoneyInitialDown(t *testing.T) {
	highs := []float64{10, 9, 10, 9, 8, 7, 6, 5}
	lows := []float64{8, 7, 8, 7, 6, 5, 4, 3}
	result := SAR(highs, lows, 4, 2, 20)
	if !almostEqual(result[3], 10, 1e-9) {
		t.Errorf("SAR[3] = %v, want 10 (HHV of first N bars)", result[3])
	}
	if !almostEqual(result[4], 9.94, 1e-9) {
		t.Errorf("SAR[4] = %v, want 9.94", result[4])
	}
}
