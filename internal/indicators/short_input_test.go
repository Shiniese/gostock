package indicators

import "testing"

// TestComputeIndicatorsShortInput ensures computing indicators on very few
// klines (e.g. newly listed stocks pulled by sync daily) never panics and
// returns one row per kline.
func TestComputeIndicatorsShortInput(t *testing.T) {
	for n := 1; n <= 30; n++ {
		n := n
		klines := make([]KlineInput, n)
		base := 10.0
		for i := range klines {
			c := base + float64(i)*0.5
			klines[i] = KlineInput{
				Code: "000001",
				Date: "2026-01-01",
				Open: c - 0.1, Close: c, High: c + 0.3, Low: c - 0.3,
				Volume: 1000, Turnover: 100000, ChangePct: 0.5,
				Amplitude: 1.0, ChangeAmt: 0.1, TurnoverRate: 0.2,
			}
		}
		rows := ComputeIndicators(klines)
		if len(rows) != n {
			t.Fatalf("n=%d: got %d rows, want %d", n, len(rows), n)
		}
	}
}

// TestDMIShortInput verifies DMI clamps its leading-zero window to the input
// length so short series (n < 18) never index out of range.
func TestDMIShortInput(t *testing.T) {
	highs := []float64{10, 11}
	lows := []float64{9, 10}
	closes := []float64{9.5, 10.5}

	pdi, mdi, dx, adx, adxr := DMI(highs, lows, closes)
	if len(pdi) != 2 || len(mdi) != 2 || len(dx) != 2 || len(adx) != 2 || len(adxr) != 2 {
		t.Fatalf("lengths mismatch: got pdi=%d mdi=%d dx=%d adx=%d adxr=%d",
			len(pdi), len(mdi), len(dx), len(adx), len(adxr))
	}
	for i := 0; i < 2; i++ {
		if adx[i] != 0 {
			t.Errorf("adx[%d] = %v, want 0 (not enough bars for ADX)", i, adx[i])
		}
	}
}