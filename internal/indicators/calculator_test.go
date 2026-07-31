package indicators

import "testing"

type testKline struct {
	Code         string
	Date         string
	Open, Close, High, Low  float64
	Volume, Turnover        float64
	ChangePct, Amplitude    float64
	ChangeAmt, TurnoverRate float64
}

func TestComputeIndicators(t *testing.T) {
	klines := makeKlines()
	rows := ComputeIndicators(klines)

	if len(rows) != len(klines) {
		t.Fatalf("got %d rows, want %d", len(rows), len(klines))
	}

	for _, row := range rows {
		if row.Code != "000001" {
			t.Errorf("Code = %q, want 000001", row.Code)
		}
		if row.Date == "" {
			t.Error("Date should not be empty")
		}
	}

	last := rows[len(rows)-1]
	if !isFiniteProd(last.MACD) {
		t.Errorf("MACD should be finite, got %v", last.MACD)
	}
	if !isFiniteProd(last.RSI) {
		t.Errorf("RSI should be finite, got %v", last.RSI)
	}
	if last.BuyScore < 0 || last.SellScore < 0 {
		t.Errorf("BuyScore=%d, SellScore=%d should be >= 0", last.BuyScore, last.SellScore)
	}
	if last.Advice == "" {
		t.Error("Advice should not be empty")
	}
}

func makeKlines() []KlineInput {
	n := 60
	klines := make([]KlineInput, n)
	base := 10.0
	for i := 0; i < n; i++ {
		close_ := base + float64(i)*0.1 + float64(i%5)*0.05
		klines[i] = KlineInput{
			Code:         "000001",
			Date:         dateStr(i),
			Open:         close_ - 0.1,
			Close:        close_,
			High:         close_ + 0.2,
			Low:          close_ - 0.2,
			Volume:       1000 + float64(i)*10,
			Turnover:     0,
			ChangePct:    0,
			Amplitude:    0,
			ChangeAmt:    0,
			TurnoverRate: 0,
		}
	}
	return klines
}

func dateStr(offset int) string {
	day := 1 + offset
	return "2026-01-" + twoDigits(day)
}

func twoDigits(d int) string {
	if d < 10 {
		return "0" + string(rune('0'+d))
	}
	return string(rune('0'+d/10)) + string(rune('0'+d%10))
}
