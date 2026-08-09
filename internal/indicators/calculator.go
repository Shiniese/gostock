package indicators

import (
	"math"

	"github.com/markcheno/go-talib"
)

type KlineInput struct {
	Code         string
	Date         string
	Open         float64
	Close        float64
	High         float64
	Low          float64
	Volume       float64
	Turnover     float64
	ChangePct    float64
	Amplitude    float64
	ChangeAmt    float64
	TurnoverRate float64
}

type IndicatorRowOut struct {
	Code         string
	Date         string
	MACD         float64
	MACDS        float64
	MACDH        float64
	KDJK         float64
	KDJD         float64
	KDJJ         float64
	BOLLUB       float64
	BOLL         float64
	BOLLLB       float64
	TRIX         float64
	TRIX20SMA    float64
	TEMA         float64
	CR           float64
	CRMA1        float64
	CRMA2        float64
	CRMA3        float64
	RSI          float64
	RSI6         float64
	RSI12        float64
	RSI24        float64
	VR           float64
	VR6SMA       float64
	ROC          float64
	ROCMA        float64
	ROCEMA       float64
	PDI          float64
	MDI          float64
	DX           float64
	ADX          float64
	ADXR         float64
	WR6          float64
	WR10         float64
	WR14         float64
	CCI          float64
	CCI84        float64
	TR           float64
	ATR          float64
	DMA          float64
	DMA10SMA     float64
	OBV          float64
	SAR          float64
	PSY          float64
	PSYMA        float64
	BR           float64
	AR           float64
	EMV          float64
	EMVA         float64
	BIAS         float64
	BIAS12       float64
	BIAS24       float64
	MFI          float64
	MFISMA       float64
	VWMA         float64
	MVWMA        float64
	PPO          float64
	PPOS         float64
	PPOH         float64
	WT1          float64
	WT2          float64
	SupertrendUB float64
	Supertrend   float64
	SupertrendLB float64
	DPO          float64
	MADPO        float64
	VHF          float64
	RVI          float64
	RVIS         float64
	FI           float64
	Force2       float64
	Force13      float64
	ENEUE        float64
	ENE          float64
	ENELE        float64
	VOL5         float64
	VOL10        float64
	MA20         float64
	MA200        float64
	MA5          float64
	MA10         float64
	MA30         float64
	MA60         float64
	EXPMA12      float64
	EXPMA50      float64
	OBVMA        float64
	BBI          float64
	StochRSIK    float64
	StochRSID    float64
	BuyScore     int
	SellScore    int
	Advice       string
}

func ComputeIndicators(klines []KlineInput) []IndicatorRowOut {
	n := len(klines)
	if n == 0 {
		return nil
	}

	rows := make([]IndicatorRowOut, n)

	opens := make([]float64, n)
	closes := make([]float64, n)
	highs := make([]float64, n)
	lows := make([]float64, n)
	volumes := make([]float64, n)
	turnovers := make([]float64, n)
	changePcts := make([]float64, n)

	for i, k := range klines {
		opens[i] = k.Open
		closes[i] = k.Close
		highs[i] = k.High
		lows[i] = k.Low
		volumes[i] = k.Volume
		turnovers[i] = k.Turnover
		changePcts[i] = k.ChangePct
	}

	prevCloses := Shift(closes, 1, closes[0])

	macdLine, macdSig, macdHist := MACDEM(closes)
	kLine, dLine, jLine := STOCH(highs, lows, closes)

	rsi14 := RSI(closes, 14)
	rsi6 := RSI(closes, 6)
	rsi12 := RSI(closes, 12)
	rsi24 := RSI(closes, 24)

	ma5 := SMA(closes, 5)
	ma10 := SMA(closes, 10)
	ma20 := SMA(closes, 20)
	ma30 := SMA(closes, 30)
	ma60 := SMA(closes, 60)
	ma200 := SMA(closes, 200)
	expma12 := EMA(closes, 12)
	expma50 := EMA(closes, 50)

	bollUB, bollMA, bollLB := talib.BBands(closes, 20, 2, 2, talib.SMA)
	CleanNaN(bollUB)
	CleanNaN(bollLB)

	vol5 := SMA(volumes, 5)
	vol10 := SMA(volumes, 10)

	trix, trix20Sma := TRIX(closes)
	tema := TEMA(closes)
	cr, crMa1, crMa2, crMa3 := CR(closes, highs, lows)
	vr, vr6Sma := VR(closes, volumes, changePcts)
	roc, rocma, rocema := ROC(closes)
	atr, tr := ATR(highs, lows, closes)
	pdi, mdi, dx, adx, adxr := DMI(highs, lows, closes)
	wr6, wr10, wr14 := WR(highs, lows, closes)
	cci14, cci84 := CCI(highs, lows, closes)
	dma, dma10Sma := DMA(closes)
	psy, psyma := PSY(closes, prevCloses)
	br, ar := BRAR(closes, highs, lows, opens, prevCloses)
	emv, emva := EMV(closes, highs, lows, turnovers)
	bias6, bias12, bias24 := BIAS(closes)
	mfi, mfisma := MFI(highs, lows, closes, volumes)
	vwma, mvwma := VWMA(closes, volumes, turnovers)
	ppoOut, pposOut, ppohOut := PPO(closes)
	mPrice := MPRICE(turnovers, volumes)
	wt1, wt2 := WT(closes, mPrice)
	supertrendUB, supertrendLB, supertrend := Supertrend(highs, lows, closes, atr)
	dpo, madpo := DPO(closes)
	vhf := VHF(closes, prevCloses)
	rviOut, rvisOut := RVI(closes, highs, lows, opens, prevCloses)
	fiOut, force2, force13 := FI(closes, volumes)
	eneUe, eneMid, eneLe := ENE(closes)
	bbi := BBI(closes)
	stochRsiK, stochRsiD := StochRSI(closes, rsi14)

	obv := OBV(closes, volumes)
	obvMA := SMA(obv, 30)

	sar := SAR(highs, lows, 4, 2, 20)

	for i := 0; i < n; i++ {
		rows[i] = IndicatorRowOut{
			Code:       klines[i].Code,
			Date:       klines[i].Date,
			MACD:       macdLine[i],
			MACDS:      macdSig[i],
			MACDH:      macdHist[i],
			KDJK:       kLine[i],
			KDJD:       dLine[i],
			KDJJ:       jLine[i],
			BOLLUB:     bollUB[i],
			BOLL:       bollMA[i],
			BOLLLB:     bollLB[i],
			TRIX:       trix[i],
			TRIX20SMA:  trix20Sma[i],
			TEMA:       tema[i],
			CR:         cr[i],
			CRMA1:      crMa1[i],
			CRMA2:      crMa2[i],
			CRMA3:      crMa3[i],
			RSI:        rsi14[i],
			RSI6:       rsi6[i],
			RSI12:      rsi12[i],
			RSI24:      rsi24[i],
			VR:         vr[i],
			VR6SMA:     vr6Sma[i],
			ROC:        roc[i],
			ROCMA:      rocma[i],
			ROCEMA:     rocema[i],
			PDI:        pdi[i],
			MDI:        mdi[i],
			DX:         dx[i],
			ADX:        adx[i],
			ADXR:       adxr[i],
			WR6:        wr6[i],
			WR10:       wr10[i],
			WR14:       wr14[i],
			CCI:        cci14[i],
			CCI84:      cci84[i],
			TR:         tr[i],
			ATR:        atr[i],
			DMA:        dma[i],
			DMA10SMA:   dma10Sma[i],
			OBV:        obv[i],
			SAR:        sar[i],
			PSY:        psy[i],
			PSYMA:      psyma[i],
			BR:         br[i],
			AR:         ar[i],
			EMV:        emv[i],
			EMVA:       emva[i],
			BIAS:       bias6[i],
			BIAS12:     bias12[i],
			BIAS24:     bias24[i],
			MFI:        mfi[i],
			MFISMA:     mfisma[i],
			VWMA:       vwma[i],
			MVWMA:      mvwma[i],
			PPO:        ppoOut[i],
			PPOS:       pposOut[i],
			PPOH:       ppohOut[i],
			WT1:        wt1[i],
			WT2:        wt2[i],
			SupertrendUB: supertrendUB[i],
			Supertrend:   supertrend[i],
			SupertrendLB: supertrendLB[i],
			DPO:        dpo[i],
			MADPO:      madpo[i],
			VHF:        vhf[i],
			RVI:        rviOut[i],
			RVIS:       rvisOut[i],
			FI:         fiOut[i],
			Force2:     force2[i],
			Force13:    force13[i],
			ENEUE:      eneUe[i],
			ENE:        eneMid[i],
			ENELE:      eneLe[i],
			VOL5:       vol5[i],
			VOL10:      vol10[i],
			MA20:       ma20[i],
			MA200:      ma200[i],
			MA5:        ma5[i],
			MA10:       ma10[i],
			MA30:       ma30[i],
			MA60:       ma60[i],
			EXPMA12:    expma12[i],
			EXPMA50:    expma50[i],
			OBVMA:      obvMA[i],
			BBI:        bbi[i],
			StochRSIK:  stochRsiK[i],
			StochRSID:  stochRsiD[i],
		}
	}

	// Compute buy/sell scores after assembling all indicator values
	for i := range rows {
		rows[i].BuyScore = computeBuyScore(rows[i])
		rows[i].SellScore = computeSellScore(rows[i])
		rows[i].Advice = computeAdvice(rows[i])
	}

	return rows
}

// ==================== TRIX ====================

func TRIX(closes []float64) ([]float64, []float64) {
	trixOut := talib.Trix(closes, 12)
	CleanNaN(trixOut)
	CleanInf(trixOut)
	trix20Sma := SMA(trixOut, 20)
	return trixOut, trix20Sma
}

// ==================== TEMA ====================

func TEMA(closes []float64) []float64 {
	temaOut := talib.Tema(closes, 14)
	CleanNaN(temaOut)
	return temaOut
}

// ==================== CR (East Money version) ====================

func CR(closes, highs, lows []float64) ([]float64, []float64, []float64, []float64) {
	n := len(closes)
	if n == 0 {
		return nil, nil, nil, nil
	}

	mPrice := make([]float64, n)
	for i := 0; i < n; i++ {
		mPrice[i] = (highs[i] + lows[i]) / 2
	}
	mPriceSf1 := Shift(mPrice, 1, mPrice[0])

	hM := make([]float64, n)
	mL := make([]float64, n)
	for i := 0; i < n; i++ {
		if highs[i] > mPriceSf1[i] {
			hM[i] = highs[i] - mPriceSf1[i]
		}
		if mPriceSf1[i] > lows[i] {
			mL[i] = mPriceSf1[i] - lows[i]
		}
	}

	hmSum := talib.Sum(hM, 26)
	mlSum := talib.Sum(mL, 26)

	crOut := make([]float64, n)
	for i := 0; i < n; i++ {
		if mlSum[i] != 0 {
			crOut[i] = hmSum[i] / mlSum[i] * 100
		} else {
			crOut[i] = math.NaN()
		}
	}
	CleanNaN(crOut)
	CleanInf(crOut)

	smaMA := func(period int) []float64 {
		v := SMA(crOut, period)
		CleanNaN(v)
		return v
	}

	crMa1 := Shift(smaMA(10), 5, math.NaN())
	crMa2 := Shift(smaMA(20), 9, math.NaN())
	crMa3 := Shift(smaMA(40), 17, math.NaN())
	CleanNaN(crMa1)
	CleanNaN(crMa2)
	CleanNaN(crMa3)

	return crOut, crMa1, crMa2, crMa3
}

// ==================== VR ====================

func VR(closes, volumes, changePcts []float64) ([]float64, []float64) {
	n := len(closes)
	av := make([]float64, n)
	bv := make([]float64, n)
	cv := make([]float64, n)
	for i := 0; i < n; i++ {
		if changePcts[i] > 0 {
			av[i] = volumes[i]
		} else if changePcts[i] < 0 {
			bv[i] = volumes[i]
		} else {
			cv[i] = volumes[i]
		}
	}

	avSum := talib.Sum(av, 26)
	bvSum := talib.Sum(bv, 26)
	cvSum := talib.Sum(cv, 26)

	vrOut := make([]float64, n)
	for i := 0; i < n; i++ {
		denom := bvSum[i] + cvSum[i]/2
		if denom != 0 {
			vrOut[i] = (avSum[i] + cvSum[i]/2) / denom * 100
		}
	}
	CleanNaN(vrOut)
	CleanInf(vrOut)

	vr6Sma := SMA(vrOut, 6)
	CleanNaN(vr6Sma)

	return vrOut, vr6Sma
}

// ==================== ROC (East Money version) ====================

func ROC(closes []float64) ([]float64, []float64, []float64) {
	rocOut := talib.Roc(closes, 12)
	CleanNaN(rocOut)
	CleanInf(rocOut)

	rocma := SMA(rocOut, 6)

	rocema := EMA(rocOut, 9)

	return rocOut, rocma, rocema
}

// ==================== DMI (East Money version) ====================
// PDI/MDI use a rolling SUM(14) of +DM/-DM over SUM(14) of TR,
// ADX is MA(DX,6) and ADXR = (ADX + REF(ADX,6)) / 2.
// Composed from talib primitives: PlusDM(period=1) yields the raw per-bar
// +DM/-DM series (talib's PlusDI/MinusiDI Wilder-smooth them instead).
func DMI(highs, lows, closes []float64) ([]float64, []float64, []float64, []float64, []float64) {
	n := len(highs)
	pdi := make([]float64, n)
	mdi := make([]float64, n)
	dx := make([]float64, n)
	adx := make([]float64, n)
	adxr := make([]float64, n)
	if n == 0 {
		return pdi, mdi, dx, adx, adxr
	}
	const dmPeriod = 14
	const adxPeriod = 6

	tr := talib.TRange(highs, lows, closes)
	tr[0] = highs[0] - lows[0] // talib leaves bar 0 at 0; TDX uses H-L
	dmp := talib.PlusDM(highs, lows, 1)
	dmm := talib.MinusDM(highs, lows, 1)

	trSum := talib.Sum(tr, dmPeriod)
	dmpSum := talib.Sum(dmp, dmPeriod)
	dmmSum := talib.Sum(dmm, dmPeriod)

	for i := 0; i < n; i++ {
		if trSum[i] > 0 {
			pdi[i] = dmpSum[i] * 100 / trSum[i]
			mdi[i] = dmmSum[i] * 100 / trSum[i]
		}
		sum := pdi[i] + mdi[i]
		if sum > 0 {
			dx[i] = math.Abs(pdi[i]-mdi[i]) / sum * 100
		}
	}

	adx = SMA(dx, adxPeriod)
	// ADX = MA(DX,6) is only defined once DX has 6 valid values (bar 18 =
	// first PDI at 13 + 5); SMA's leading zeros would otherwise leak early.
	// Clamp to n so short series (newly listed stocks) never index OOB.
	for i := 0; i < dmPeriod-1+adxPeriod-1 && i < n; i++ {
		adx[i] = 0
	}

	prevAdx := Shift(adx, adxPeriod, 0)
	for i := 0; i < n; i++ {
		adxr[i] = (adx[i] + prevAdx[i]) / 2
	}

	return pdi, mdi, dx, adx, adxr
}

// ==================== OBV (East Money version) ====================
// OBV accumulates VOL with +VOL on close-up, -VOL on close-down and 0
// when close is unchanged (TDX: SUM(IF(CLOSE=REF(CLOSE,1),0,VA),0)).
// talib.Obv seeds bar 0 with volumes[0]; TDX starts at 0, so the whole
// series is shifted by the constant -volumes[0] offset to match.
func OBV(closes, volumes []float64) []float64 {
	out := talib.Obv(closes, volumes)
	if len(out) == 0 {
		return out
	}
	off := volumes[0]
	for i := range out {
		out[i] -= off
	}
	return out
}

// ==================== SAR (East Money / TDX version) ====================
// SAR(N,S,M): N is the initial trend-lookback period, S the AF step in
// percent, M the AF cap in percent. Initial trend is decided at bar N-1:
// a new high vs the previous N-1 highs starts an uptrend (SAR = LLV of the
// first N lows, EP = HHV of the first N highs), otherwise a downtrend
// (SAR = HHV of the first N highs, EP = LLV of the first N lows).
// On reversal SAR is set to the previous trend's EP and AF resets.
func SAR(highs, lows []float64, n, step, maxStep int) []float64 {
	out := make([]float64, len(highs))
	if len(highs) == 0 || len(highs) != len(lows) || n < 1 {
		return out
	}
	afStep := float64(step) / 100
	afMax := float64(maxStep) / 100
	if afMax == 0 {
		afMax = afStep
	}

	// Initial trend at bar n-1.
	first := n - 1
	if len(highs) <= first {
		return out
	}
	var prevHigh, prevLow float64
	if first == 0 {
		prevHigh = highs[0]
		prevLow = lows[0]
	} else {
		prevHigh = highs[0]
		prevLow = lows[0]
		for i := 1; i < first; i++ {
			if highs[i] > prevHigh {
				prevHigh = highs[i]
			}
			if lows[i] < prevLow {
				prevLow = lows[i]
			}
		}
	}
	up := highs[first] > prevHigh

	var ep float64
	if up {
		ep = prevHigh
		if highs[first] > ep {
			ep = highs[first]
		}
		out[first] = prevLow
		if lows[first] < out[first] {
			out[first] = lows[first]
		}
	} else {
		ep = prevLow
		if lows[first] < ep {
			ep = lows[first]
		}
		out[first] = prevHigh
		if highs[first] > out[first] {
			out[first] = highs[first]
		}
	}
	af := afStep

	for i := first + 1; i < len(highs); i++ {
		if up {
			out[i] = out[i-1] + af*(ep-out[i-1])
			if lows[i] <= out[i] {
				up = false
				out[i] = ep
				ep = lows[i]
				af = afStep
			} else {
				if highs[i] > ep {
					ep = highs[i]
					af = math.Min(af+afStep, afMax)
				}
			}
		} else {
			out[i] = out[i-1] + af*(ep-out[i-1])
			if highs[i] >= out[i] {
				up = true
				out[i] = ep
				ep = highs[i]
				af = afStep
			} else {
				if lows[i] < ep {
					ep = lows[i]
					af = math.Min(af+afStep, afMax)
				}
			}
		}
	}
	return out
}

// ==================== WR (Williams %R, East Money version) ====================

func WR(highs, lows, closes []float64) ([]float64, []float64, []float64) {
	wr6 := talib.WillR(highs, lows, closes, 6)
	wr10 := talib.WillR(highs, lows, closes, 10)
	wr14 := talib.WillR(highs, lows, closes, 14)

	// Convert from talib's negative values to East Money version (positive)
	neg := func(v []float64) {
		for i := range v {
			v[i] = -v[i]
		}
	}
	neg(wr6)
	neg(wr10)
	neg(wr14)

	return wr6, wr10, wr14
}

// ==================== CCI ====================

func CCI(highs, lows, closes []float64) ([]float64, []float64) {
	cci14 := talib.Cci(highs, lows, closes, 14)
	cci84 := talib.Cci(highs, lows, closes, 84)
	CleanNaN(cci14)
	CleanNaN(cci84)
	return cci14, cci84
}

// ==================== ATR & TR ====================

func ATR(highs, lows, closes []float64) ([]float64, []float64) {
	tr := talib.TRange(highs, lows, closes)
	CleanNaN(tr)
	atrOut := talib.Atr(highs, lows, closes, 14)
	CleanNaN(atrOut)
	return atrOut, tr
}

// ==================== DMA ====================

func DMA(closes []float64) ([]float64, []float64) {
	n := len(closes)
	ma10 := SMA(closes, 10)
	ma50 := SMA(closes, 50)
	CleanNaN(ma10)
	CleanNaN(ma50)

	dmaOut := make([]float64, n)
	for i := 0; i < n; i++ {
		dmaOut[i] = ma10[i] - ma50[i]
	}

	dma10Sma := SMA(dmaOut, 10)
	CleanNaN(dma10Sma)

	return dmaOut, dma10Sma
}

// ==================== PSY ====================

func PSY(closes, prevCloses []float64) ([]float64, []float64) {
	n := len(closes)
	priceUp := make([]float64, n)
	for i := 0; i < n; i++ {
		if closes[i] > prevCloses[i] {
			priceUp[i] = 1
		}
	}

	priceUpSum := talib.Sum(priceUp, 12)
	psyOut := make([]float64, n)
	for i := 0; i < n; i++ {
		psyOut[i] = priceUpSum[i] / 12 * 100
	}

	psyma := SMA(psyOut, 6)
	CleanNaN(psyma)

	return psyOut, psyma
}

// ==================== BR & AR ====================

func BRAR(closes, highs, lows, opens, prevCloses []float64) ([]float64, []float64) {
	n := len(closes)
	hO := make([]float64, n)
	oL := make([]float64, n)
	hCy := make([]float64, n)
	cyL := make([]float64, n)

	for i := 0; i < n; i++ {
		hO[i] = highs[i] - opens[i]
		oL[i] = opens[i] - lows[i]
		hCy[i] = highs[i] - prevCloses[i]
		cyL[i] = prevCloses[i] - lows[i]
	}

	hoSum := talib.Sum(hO, 26)
	olSum := talib.Sum(oL, 26)

	ar := make([]float64, n)
	for i := 0; i < n; i++ {
		if olSum[i] != 0 {
			ar[i] = hoSum[i] / olSum[i] * 100
		}
	}
	CleanInf(ar)

	hcySum := talib.Sum(hCy, 26)
	cylSum := talib.Sum(cyL, 26)

	br := make([]float64, n)
	for i := 0; i < n; i++ {
		if cylSum[i] != 0 {
			br[i] = hcySum[i] / cylSum[i] * 100
		}
	}
	CleanInf(br)

	return br, ar
}

// ==================== EMV ====================

func EMV(closes, highs, lows, turnovers []float64) ([]float64, []float64) {
	n := len(closes)
	prevHigh := Shift(highs, 1, 0)
	prevLow := Shift(lows, 1, 0)

	hlAvg := make([]float64, n)
	pHL := make([]float64, n)
	for i := 0; i < n; i++ {
		hlAvg[i] = (highs[i] + lows[i]) / 2
		pHL[i] = (prevHigh[i] + prevLow[i]) / 2
	}

	hL := make([]float64, n)
	for i := 0; i < n; i++ {
		hL[i] = highs[i] - lows[i]
	}

	emvaEm := make([]float64, n)
	for i := 0; i < n; i++ {
		if turnovers[i] != 0 {
			emvaEm[i] = (hlAvg[i] - pHL[i]) * hL[i] / turnovers[i]
		}
	}

	emvaEmSum := talib.Sum(emvaEm, 14)
	emvOut := make([]float64, n)
	for i := 0; i < n; i++ {
		emvOut[i] = emvaEmSum[i]
	}
	CleanNaN(emvOut)

	emva := SMA(emvOut, 9)
	CleanNaN(emva)

	return emvOut, emva
}

// ==================== BIAS ====================

func BIAS(closes []float64) ([]float64, []float64, []float64) {
	n := len(closes)
	ma6 := SMA(closes, 6)
	ma12 := SMA(closes, 12)
	ma24 := SMA(closes, 24)
	CleanNaN(ma6)
	CleanNaN(ma12)
	CleanNaN(ma24)

	bias6 := make([]float64, n)
	bias12 := make([]float64, n)
	bias24 := make([]float64, n)

	for i := 0; i < n; i++ {
		if ma6[i] != 0 {
			bias6[i] = (closes[i] - ma6[i]) / ma6[i] * 100
		}
		if ma12[i] != 0 {
			bias12[i] = (closes[i] - ma12[i]) / ma12[i] * 100
		}
		if ma24[i] != 0 {
			bias24[i] = (closes[i] - ma24[i]) / ma24[i] * 100
		}
	}
	CleanInf(bias6)
	CleanInf(bias12)
	CleanInf(bias24)

	return bias6, bias12, bias24
}

// ==================== MFI ====================

func MFI(highs, lows, closes, volumes []float64) ([]float64, []float64) {
	mfiOut := talib.Mfi(highs, lows, closes, volumes, 14)
	CleanNaN(mfiOut)
	CleanInf(mfiOut)
	mfisma := SMA(mfiOut, 6)
	return mfiOut, mfisma
}

// ==================== VWMA ====================

func VWMA(closes, volumes, turnovers []float64) ([]float64, []float64) {
	n := len(closes)
	tpv14 := talib.Sum(turnovers, 14)
	vol14 := talib.Sum(volumes, 14)

	vwmaOut := make([]float64, n)
	for i := 0; i < n; i++ {
		if vol14[i] != 0 {
			vwmaOut[i] = tpv14[i] / vol14[i]
		}
	}
	CleanInf(vwmaOut)

	mvwma := SMA(vwmaOut, 6)
	CleanNaN(mvwma)

	return vwmaOut, mvwma
}

// ==================== PPO ====================

func PPO(closes []float64) ([]float64, []float64, []float64) {
	ppoOut := talib.Ppo(closes, 12, 26, talib.EMA)
	CleanNaN(ppoOut)
	ppos := EMA(ppoOut, 9)
	ppoh := make([]float64, len(closes))
	for i := range ppoh {
		ppoh[i] = ppoOut[i] - ppos[i]
	}
	return ppoOut, ppos, ppoh
}

// ==================== MPRICE (Mean Price) ====================

func MPRICE(turnovers, volumes []float64) []float64 {
	n := len(turnovers)
	mPrice := make([]float64, n)
	for i := 0; i < n; i++ {
		if volumes[i] != 0 {
			mPrice[i] = turnovers[i] / volumes[i]
		}
	}
	return mPrice
}

// ==================== WT (WaveTrend) ====================

func WT(closes, mPrice []float64) ([]float64, []float64) {
	n := len(closes)
	esa := EMA(mPrice, 10)
	CleanNaN(esa)

	absDiff := make([]float64, n)
	for i := 0; i < n; i++ {
		absDiff[i] = math.Abs(mPrice[i] - esa[i])
	}

	esaD := EMA(absDiff, 10)
	CleanNaN(esaD)

	esaCi := make([]float64, n)
	for i := 0; i < n; i++ {
		denom := 0.015 * esaD[i]
		if denom != 0 && isFinite(denom) {
			esaCi[i] = (mPrice[i] - esa[i]) / denom
		} else {
			esaCi[i] = math.NaN()
		}
	}
	// CleanNaN here: esaD is 0 (leading warm-up) wherever EMA hasn't started,
	// so esaCi would be NaN and poison EMA(esaCi,21)'s SMA seed window,
	// zeroing the whole WT1/WT2 columns.
	CleanInf(esaCi)
	CleanNaN(esaCi)

	wt1 := EMA(esaCi, 21)
	CleanNaN(wt1)

	wt2 := SMA(wt1, 4)
	CleanNaN(wt2)

	return wt1, wt2
}

// ==================== Supertrend ====================

func Supertrend(highs, lows, closes, atr []float64) ([]float64, []float64, []float64) {
	n := len(highs)
	if n == 0 {
		return nil, nil, nil
	}

	mAtr := make([]float64, n)
	hlAvg := make([]float64, n)
	bUb := make([]float64, n)
	bLb := make([]float64, n)
	for i := 0; i < n; i++ {
		mAtr[i] = atr[i] * 3
		hlAvg[i] = (highs[i] + lows[i]) / 2
		bUb[i] = hlAvg[i] + mAtr[i]
		bLb[i] = hlAvg[i] - mAtr[i]
	}

	ub := make([]float64, n)
	lb := make([]float64, n)
	st := make([]float64, n)

	ub[0] = bUb[0]
	lb[0] = bLb[0]
	if closes[0] <= ub[0] {
		st[0] = ub[0]
	} else {
		st[0] = lb[0]
	}

	for i := 1; i < n; i++ {
		if bUb[i] < ub[i-1] || closes[i-1] > ub[i-1] {
			ub[i] = bUb[i]
		} else {
			ub[i] = ub[i-1]
		}
		if bLb[i] > lb[i-1] || closes[i-1] < lb[i-1] {
			lb[i] = bLb[i]
		} else {
			lb[i] = lb[i-1]
		}

		if math.Abs(st[i-1]-ub[i-1]) < 1e-10 {
			if closes[i] <= ub[i] {
				st[i] = ub[i]
			} else {
				st[i] = lb[i]
			}
		} else {
			if closes[i] > lb[i] {
				st[i] = lb[i]
			} else {
				st[i] = ub[i]
			}
		}
	}

	return ub, lb, st
}

// ==================== DPO ====================

func DPO(closes []float64) ([]float64, []float64) {
	n := len(closes)
	ma11 := SMA(closes, 11)

	dpoOut := make([]float64, n)
	for i := 0; i < n; i++ {
		dpoOut[i] = closes[i] - SafeShift(ma11, i, 1)
	}

	madpo := SMA(dpoOut, 6)
	CleanNaN(madpo)

	return dpoOut, madpo
}

// ==================== VHF ====================

func VHF(closes, prevCloses []float64) []float64 {
	n := len(closes)
	maxClose28 := talib.Max(closes, 28)
	minClose28 := talib.Min(closes, 28)

	hcpLcp := make([]float64, n)
	for i := 0; i < n; i++ {
		hcpLcp[i] = maxClose28[i] - minClose28[i]
	}

	absDiffClose := make([]float64, n)
	for i := 0; i < n; i++ {
		absDiffClose[i] = math.Abs(closes[i] - prevCloses[i])
	}

	sumAbs := talib.Sum(absDiffClose, 28)
	vhfOut := make([]float64, n)
	for i := 0; i < n; i++ {
		if sumAbs[i] != 0 {
			vhfOut[i] = hcpLcp[i] / sumAbs[i]
		}
	}
	CleanInf(vhfOut)

	return vhfOut
}

// ==================== RVI ====================

func RVI(closes, highs, lows, opens, prevCloses []float64) ([]float64, []float64) {
	n := len(closes)
	prevHigh := Shift(highs, 1, 0)
	prevLow := Shift(lows, 1, 0)

	rviX := make([]float64, n)
	rviY := make([]float64, n)
	for i := 0; i < n; i++ {
		openS1 := SafeShift(opens, i, 1)
		closeS2 := SafeShift(closes, i, 2)
		openS2 := SafeShift(opens, i, 2)
		closeS3 := SafeShift(closes, i, 3)
		openS3 := SafeShift(opens, i, 3)
		highS2 := SafeShift(highs, i, 2)
		lowS2 := SafeShift(lows, i, 2)
		highS3 := SafeShift(highs, i, 3)
		lowS3 := SafeShift(lows, i, 3)

		rviX[i] = ((closes[i] - opens[i]) +
			2*(prevCloses[i]-openS1) +
			2*(closeS2-openS2) +
			(closeS3-openS3)) / 6

		rviY[i] = ((highs[i] - lows[i]) +
			2*(prevHigh[i]-prevLow[i]) +
			2*(highS2-lowS2) +
			(highS3-lowS3)) / 6
	}

	rviSumX := talib.Sum(rviX, 10)
	rviSumY := talib.Sum(rviY, 10)

	rviOut := make([]float64, n)
	for i := 0; i < n; i++ {
		if rviSumY[i] != 0 {
			rviOut[i] = rviSumX[i] / rviSumY[i]
		}
	}
	CleanInf(rviOut)

	rvis := make([]float64, n)
	for i := 0; i < n; i++ {
		v0 := rviOut[i]
		v1 := SafeShift(rviOut, i, 1)
		v2 := SafeShift(rviOut, i, 2)
		v3 := SafeShift(rviOut, i, 3)
		rvis[i] = (v0 + 2*v1 + 2*v2 + v3) / 6
	}
	CleanNaN(rvis)

	return rviOut, rvis
}

// ==================== FI (Force Index) ====================

func FI(closes, volumes []float64) ([]float64, []float64, []float64) {
	n := len(closes)
	fiOut := make([]float64, n)
	for i := 1; i < n; i++ {
		fiOut[i] = (closes[i] - closes[i-1]) * volumes[i]
	}

	force2 := EMA(fiOut, 2)
	force13 := EMA(fiOut, 13)
	CleanNaN(force2)
	CleanNaN(force13)

	return fiOut, force2, force13
}

// ==================== ENE ====================

func ENE(closes []float64) ([]float64, []float64, []float64) {
	n := len(closes)
	ma10 := SMA(closes, 10)

	eneUe := make([]float64, n)
	eneLe := make([]float64, n)
	eneMid := make([]float64, n)
	for i := 0; i < n; i++ {
		eneUe[i] = 1.11 * ma10[i]
		eneLe[i] = 0.91 * ma10[i]
		eneMid[i] = (eneUe[i] + eneLe[i]) / 2
	}

	return eneUe, eneMid, eneLe
}

// ==================== BBI ====================

func BBI(closes []float64) []float64 {
	n := len(closes)
	ma3 := SMA(closes, 3)
	ma6 := SMA(closes, 6)
	ma12 := SMA(closes, 12)
	ma24 := SMA(closes, 24)

	bbiOut := make([]float64, n)
	for i := 0; i < n; i++ {
		if isFinite(ma3[i]) && isFinite(ma6[i]) && isFinite(ma12[i]) && isFinite(ma24[i]) {
			bbiOut[i] = (ma3[i] + ma6[i] + ma12[i] + ma24[i]) / 4
		}
	}
	CleanNaN(bbiOut)

	return bbiOut
}

// ==================== StochRSI ====================

func StochRSI(closes, rsi []float64) ([]float64, []float64) {
	n := len(closes)
	rsiMin, rsiMax := talib.MinMax(rsi, 14)

	stochRsiK := make([]float64, n)
	for i := 0; i < n; i++ {
		diff := rsiMax[i] - rsiMin[i]
		if diff != 0 && isFinite(diff) {
			stochRsiK[i] = (rsi[i] - rsiMin[i]) / diff * 100
		} else {
			stochRsiK[i] = math.NaN()
		}
	}
	CleanInf(stochRsiK)
	// CleanNaN here: K is NaN while the RSI window is flat (max==min, i.e.
	// leading warm-up); NaN would poison SMA(K,3)'s seed window and zero out
	// the whole StochRSI_D column.
	CleanNaN(stochRsiK)

	stochRsiD := SMA(stochRsiK, 3)
	CleanNaN(stochRsiD)

	return stochRsiK, stochRsiD
}

// ==================== Utility & Scoring ====================

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func computeBuyScore(row IndicatorRowOut) int {
	score := 0
	if row.RSI > 0 && row.RSI < 30 {
		score += 2
	} else if row.RSI > 0 && row.RSI < 40 {
		score += 1
	}
	if row.MACDH > 0 {
		score += 1
	}
	if row.KDJK > 0 && row.KDJK < 30 {
		score += 1
	}
	if row.CCI < -100 {
		score += 1
	}
	return score
}

func computeSellScore(row IndicatorRowOut) int {
	score := 0
	if row.RSI > 70 {
		score += 2
	} else if row.RSI > 60 {
		score += 1
	}
	if row.MACDH < 0 {
		score += 1
	}
	if row.KDJK > 70 {
		score += 1
	}
	if row.CCI > 100 {
		score += 1
	}
	return score
}

func computeAdvice(row IndicatorRowOut) string {
	buy := row.BuyScore
	sell := row.SellScore
	if buy >= 2 && buy > sell {
		return "买入"
	}
	if sell >= 2 && sell > buy {
		return "卖出"
	}
	if buy > sell {
		return "关注"
	}
	if sell > buy {
		return "回避"
	}
	return "持有"
}
