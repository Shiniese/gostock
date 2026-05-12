package indicators

import (
	"math"

	"github.com/iamjinlei/go-tart"
	"github.com/markcheno/go-talib"
)

func Macd(closes []float64) (macd, macds, macdh []float64) {
	macd, macds, macdh = tart.MacdArr(closes, 12, 26, 9)

	cleanNan(macd)
	cleanNan(macds)
	cleanNan(macdh)
	cleanInf(macd)
	cleanInf(macds)
	cleanInf(macdh)

	return
}

// Macd - 东方财富版本
func MacdEM(closes []float64) (macd, macds, macdh []float64) {
	macd, macds, macdh = Macd(closes)

	// 保持结果与东方财富一致
	for i := range macdh {
		macdh[i] = macdh[i] * 2
	}

	return
}

func Stoch(highs, lows, closes []float64) (kdjk, kdjd, kdjj []float64) {
	kdjk, kdjd = talib.Stoch(highs, lows, closes, 9, 5, 1, 5, 1)

	kdjj = make([]float64, len(highs))
	for i := range kdjj {
		kdjj[i] = 3*kdjk[i] - 2*kdjd[i]
	}

	cleanNan(kdjk)
	cleanNan(kdjd)

	return
}

func Boll(closes []float64) (bollUb, boll, bollLb []float64) {
	bollUb, boll, bollLb = talib.BBands(closes, 20, 2, 2, 0)

	cleanNan(bollUb)
	cleanNan(boll)
	cleanNan(bollLb)

	return
}

func Trix(closes []float64) (trix, trix20Sma []float64) {
	trix = talib.Trix(closes, 12)
	trix20Sma = talib.Sma(trix, 20)

	cleanNan(trix)
	cleanNan(trix20Sma)

	return
}

// mPrice 计算基于成交额和成交量的均价序列，并生成滞后一期的均价序列。
//
// 参数:
//   - turnovers: 成交额序列，每个元素代表对应周期的成交金额。
//   - volumes: 成交量序列，每个元素代表对应周期的成交数量。
//
// 返回值:
//   - mPrice: 计算得到的均价序列。当成交量为0时，对应位置的均价保持为零值。
//   - mPriceSf1: 将 mPrice 序列向后滞后一个单位（shift by 1）后的序列，缺失值以0填充。
func mPrice(turnovers, volumes []float64) (mPrice, mPriceSf1 []float64) {
	mPrice = make([]float64, len(turnovers))
	for i := range mPrice {
		if volumes[i] != 0 {
			mPrice[i] = turnovers[i] / volumes[i]
		}
	}
	mPriceSf1 = shift(mPrice, 1, 0)

	return
}
func Cr(closes, highs, lows []float64) (cr, crMa1, crMa2, crMa3 []float64) {
	n := len(closes)

	mPrice := make([]float64, n)
	for i := range mPrice {
		mPrice[i] = (highs[i] + lows[i]) / 2
	}
	mPriceSf1 := shift(mPrice, 1, mPrice[0])

	hM := make([]float64, n)
	mL := make([]float64, n)
	for i := range hM {
		hM[i] = highs[i] - math.Min(mPriceSf1[i], highs[i])
		mL[i] = mPriceSf1[i] - math.Min(mPriceSf1[i], lows[i])
	}
	hMSum := talib.Sum(hM, 26)
	mLSum := talib.Sum(mL, 26)

	cr = make([]float64, n)
	for i := range cr {
		if mLSum[i] != 0 {
			cr[i] = hMSum[i] / mLSum[i] * 100
		}
	}

	cleanNan(cr)
	cleanInf(cr)

	crMa1 = talib.Sma(cr, 10)
	crMa2 = talib.Sma(cr, 20)
	crMa3 = talib.Sma(cr, 40)

	cleanNan(crMa1)
	cleanNan(crMa2)
	cleanNan(crMa3)

	return
}

func Rsi(closes []float64) (rsi, rsi6, rsi12, rsi24 []float64) {
	rsi = talib.Rsi(closes, 14)
	rsi6 = talib.Rsi(closes, 6)
	rsi12 = talib.Rsi(closes, 12)
	rsi24 = talib.Rsi(closes, 24)

	cleanNan(rsi6)
	cleanNan(rsi12)
	cleanNan(rsi)
	cleanNan(rsi24)

	return
}

func Vr(closes, volumes, changePcts []float64) (vr, vr6Sma []float64) {
	n := len(closes)

	av := make([]float64, n)
	bv := make([]float64, n)
	cv := make([]float64, n)
	for i := range av {
		if changePcts[i] > 0 {
			av[i] = volumes[i]
		} else if changePcts[i] < 0 {
			bv[i] = volumes[i]
		} else {
			cv[i] = volumes[i]
		}
	}

	avs := talib.Sum(av, 26)
	bvs := talib.Sum(bv, 26)
	cvs := talib.Sum(cv, 26)

	vr = make([]float64, n)
	for i := range vr {
		denom := bvs[i] + cvs[i]/2
		if denom != 0 {
			vr[i] = (avs[i] + cvs[i]/2) / denom * 100
		}
	}

	cleanNan(vr)
	cleanInf(vr)

	vr6Sma = talib.Sma(vr, 6)

	cleanNan(vr6Sma)

	return
}

func Atr(highs, lows, closes []float64) (atr, tr []float64) {
	atr = talib.Atr(highs, lows, closes, 14)

	cleanNan(atr)

	tr = talib.TRange(highs, lows, closes)

	return
}

func Dmi(highs, lows, closes, atr []float64) (pdi, mdi, dx, adx, adxr []float64) {
	pdi = talib.PlusDI(highs, lows, closes, 14)
	mdi = talib.MinusDI(highs, lows, closes, 14)
	dx = talib.Dx(highs, lows, closes, 14)
	adx = talib.Adx(highs, lows, closes, 6)
	adxr = talib.AdxR(highs, lows, closes, 6)

	cleanNan(pdi)
	cleanNan(mdi)
	cleanNan(dx)
	cleanNan(adx)
	cleanNan(adxr)

	return
}

// Dmi的 StockStats 版本实现
func DmiStockStats(highs, lows, closes, atr []float64) (pdi, mdi, dx, adx, adxr []float64) {
	n := len(highs)

	highDelta := diff(highs)
	lowDelta := diff(lows)
	for i := range lowDelta {
		lowDelta[i] = -lowDelta[i]
	}
	highM := make([]float64, n)
	lowM := make([]float64, n)
	for i := range highM {
		highM[i] = (math.Abs(highDelta[i]) + highDelta[i]) / 2
		lowM[i] = (math.Abs(lowDelta[i]) + lowDelta[i]) / 2
	}
	pdm := talib.Ema(whereGreater(highM, lowM), 14)
	mdm := talib.Ema(whereGreater(lowM, highM), 14)
	cleanNan(pdm)
	cleanNan(mdm)
	pdi = make([]float64, n)
	mdi = make([]float64, n)

	for i := range pdi {
		if atr[i] != 0 {
			pdi[i] = pdm[i] / atr[i] * 100
			mdi[i] = mdm[i] / atr[i] * 100
		}
	}
	cleanInf(pdi)
	cleanInf(mdi)
	dx = make([]float64, n)
	for i := range dx {
		sum := pdi[i] + mdi[i]
		if sum != 0 {
			dx[i] = math.Abs(pdi[i]-mdi[i]) / sum * 100
		}
	}
	cleanInf(dx)
	adx = talib.Ema(dx, 6)
	adxr = talib.Ema(adx, 6)
	cleanNan(adx)
	cleanNan(adxr)

	return
}

func Wr(highs, lows, closes []float64) (wr6, wr10, wr14 []float64) {
	wr6 = talib.WillR(highs, lows, closes, 6)
	wr10 = talib.WillR(highs, lows, closes, 10)
	wr14 = talib.WillR(highs, lows, closes, 14)
	cleanNan(wr6)
	cleanNan(wr10)
	cleanNan(wr14)

	return
}

// WillR - 东方财富版本
func WrEM(highs, lows, closes []float64) (wr6, wr10, wr14 []float64) {
	wr6, wr10, wr14 = Wr(highs, lows, closes)

	// 保持结果与东方财富一致
	for i := range wr6 {
		wr6[i] = -wr6[i]
		wr10[i] = -wr10[i]
		wr14[i] = -wr14[i]
	}

	return
}

func Cci(highs, lows, closes []float64) (cci, cci84 []float64) {
	cci = talib.Cci(highs, lows, closes, 14)
	cci84 = talib.Cci(highs, lows, closes, 84)
	cleanNan(cci)
	cleanNan(cci84)

	return
}

func Dma(closes []float64) (dma, dma10Sma []float64) {
	ma10 := talib.Sma(closes, 10)
	ma50 := talib.Sma(closes, 50)
	cleanNan(ma10)
	cleanNan(ma50)
	dma = make([]float64, len(closes))
	for i := range dma {
		dma[i] = ma10[i] - ma50[i]
	}
	dma10Sma = talib.Sma(dma, 10)
	cleanNan(dma10Sma)

	return
}

func Tema(closes []float64) (tema []float64) {
	tema = talib.Tema(closes, 14)
	cleanNan(tema)

	return
}

func Mfi(highs, lows, closes, volumes []float64) (mfi, mfisma []float64) {
	mfi = talib.Mfi(highs, lows, closes, volumes, 14)
	cleanNan(mfi)
	mfisma = talib.Sma(mfi, 6)
	cleanNan(mfisma)

	return
}

func Vwma(closes, volumes, turnovers []float64) (vwma, mvwma []float64) {
	tpv14 := talib.Sum(turnovers, 14)
	vol14 := talib.Sum(volumes, 14)
	vwma = make([]float64, len(closes))
	for i := range vwma {
		if vol14[i] != 0 {
			vwma[i] = tpv14[i] / vol14[i]
		}
	}
	cleanInf(vwma)
	mvwma = talib.Sma(vwma, 6)
	cleanNan(mvwma)

	return
}

func Ppo(closes []float64) (ppo, ppos, ppoh []float64) {
	ppo = talib.Ppo(closes, 12, 26, 1)
	cleanNan(ppo)
	ppos = talib.Ema(ppo, 9)
	cleanNan(ppos)
	ppoh = make([]float64, len(closes))
	for i := range ppoh {
		ppoh[i] = ppo[i] - ppos[i]
	}

	return
}

func Stochrsi(closes, rsi []float64) (stochrsiK, stochrsiD []float64) {
	rsiMin := talib.Min(rsi, 14)
	rsiMax := talib.Max(rsi, 14)
	stochrsiK = make([]float64, len(closes))
	for i := range stochrsiK {
		diff := rsiMax[i] - rsiMin[i]
		if diff != 0 {
			stochrsiK[i] = (rsi[i] - rsiMin[i]) / diff * 100
		}
	}
	cleanInf(stochrsiK)
	stochrsiD = talib.Sma(stochrsiK, 3)
	cleanNan(stochrsiD)

	return
}

func Wt(closes, mPrice []float64) (wt1, wt2 []float64) {
	n := len(closes)

	esa := talib.Ema(mPrice, 10)
	cleanNan(esa)
	absDiff := make([]float64, n)
	for i := range absDiff {
		absDiff[i] = math.Abs(mPrice[i] - esa[i])
	}
	esaD := talib.Ema(absDiff, 10)
	cleanNan(esaD)
	esaCi := make([]float64, n)
	for i := range esaCi {
		denom := 0.015 * esaD[i]
		if denom != 0 {
			esaCi[i] = (mPrice[i] - esa[i]) / denom
		}
	}
	cleanInf(esaCi)
	wt1 = talib.Ema(esaCi, 21)
	cleanNan(wt1)
	wt2 = talib.Sma(wt1, 4)
	cleanNan(wt2)

	return
}

func Supertrend(highs, lows, closes, atr []float64) (ub, lb, st []float64) {
	n := len(highs)
	mAtr := make([]float64, n)
	hlAvg := make([]float64, n)
	bUb := make([]float64, n)
	bLb := make([]float64, n)
	for i := range highs {
		mAtr[i] = atr[i] * 3
		hlAvg[i] = (highs[i] + lows[i]) / 2
		bUb[i] = hlAvg[i] + mAtr[i]
		bLb[i] = hlAvg[i] - mAtr[i]
	}

	ub = make([]float64, n)
	lb = make([]float64, n)
	st = make([]float64, n)

	if n == 0 {
		return
	}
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

		const epsilon = 1e-10
		if math.Abs(st[i-1]-ub[i-1]) < epsilon {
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
	return
}

func Roc(closes []float64) (roc, rocma, rocema []float64) {
	roc = talib.Roc(closes, 12)
	rocma = talib.Sma(roc, 6)
	rocema = talib.Ema(roc, 9)

	cleanNan(roc)
	cleanNan(rocma)
	cleanNan(rocema)

	return
}

func Psy(closes, prevCloses []float64) (psy, psyma []float64) {
	n := len(closes)

	priceUp := make([]float64, n)
	for i := range priceUp {
		if closes[i] > prevCloses[i] {
			priceUp[i] = 1
		}
	}
	priceUpSum := talib.Sum(priceUp, 12)
	psy = make([]float64, n)
	for i := range psy {
		psy[i] = priceUpSum[i] / 12 * 100
	}
	psyma = talib.Sma(psy, 6)
	cleanNan(psyma)

	return
}

func Brar(closes, highs, lows, opens, prevCloses []float64) (br, ar []float64) {
	n := len(closes)

	hO := make([]float64, n)
	oL := make([]float64, n)
	hCy := make([]float64, n)
	cyL := make([]float64, n)
	for i := range hO {
		hO[i] = highs[i] - opens[i]
		oL[i] = opens[i] - lows[i]
		hCy[i] = highs[i] - prevCloses[i]
		cyL[i] = prevCloses[i] - lows[i]
	}
	hOSum := talib.Sum(hO, 26)
	oLSum := talib.Sum(oL, 26)
	ar = make([]float64, n)
	for i := range ar {
		if oLSum[i] != 0 {
			ar[i] = hOSum[i] / oLSum[i] * 100
		}
	}
	cleanInf(ar)
	hCySum := talib.Sum(hCy, 26)
	cyLSum := talib.Sum(cyL, 26)
	br = make([]float64, n)
	for i := range br {
		if cyLSum[i] != 0 {
			br[i] = hCySum[i] / cyLSum[i] * 100
		}
	}
	cleanInf(br)

	return
}

func Emv(closes, highs, lows, turnovers []float64) (emv, emva []float64) {
	n := len(closes)

	prevHigh := shift(highs, 1, 0)
	prevLow := shift(lows, 1, 0)
	hlAvg := make([]float64, n)
	phlAvg := make([]float64, n)
	for i := range hlAvg {
		hlAvg[i] = (highs[i] + lows[i]) / 2
		phlAvg[i] = (prevHigh[i] + prevLow[i]) / 2
	}
	hL := make([]float64, n)
	for i := range hL {
		hL[i] = highs[i] - lows[i]
	}
	emvaEm := make([]float64, n)
	for i := range emvaEm {
		if turnovers[i] != 0 {
			emvaEm[i] = (hlAvg[i] - phlAvg[i]) * hL[i] / turnovers[i]
		}
	}
	emv = talib.Sum(emvaEm, 14)
	cleanNan(emv)
	emva = talib.Sma(emv, 9)
	cleanNan(emva)

	return
}

func Bias(closes []float64) (bias, bias12, bias24 []float64) {
	n := len(closes)

	ma6 := talib.Sma(closes, 6)
	ma12 := talib.Sma(closes, 12)
	ma24 := talib.Sma(closes, 24)
	cleanNan(ma6)
	cleanNan(ma12)
	cleanNan(ma24)
	bias = make([]float64, n)
	bias12 = make([]float64, n)
	bias24 = make([]float64, n)
	for i := range bias {
		if ma6[i] != 0 {
			bias[i] = (closes[i] - ma6[i]) / ma6[i] * 100
		}
		if ma12[i] != 0 {
			bias12[i] = (closes[i] - ma12[i]) / ma12[i] * 100
		}
		if ma24[i] != 0 {
			bias24[i] = (closes[i] - ma24[i]) / ma24[i] * 100
		}
	}
	cleanInf(bias)
	cleanInf(bias12)
	cleanInf(bias24)

	return
}

func Dpo(closes []float64) (dpo, madpo []float64) {
	cM11 := talib.Sma(closes, 11)
	cleanNan(cM11)
	shiftedCM11 := shift(cM11, 1, 0)
	dpo = make([]float64, len(closes))
	for i := range dpo {
		dpo[i] = closes[i] - shiftedCM11[i]
	}
	madpo = talib.Sma(dpo, 6)
	cleanNan(madpo)

	return
}

func Vhf(closes, prevCloses []float64) (vhf []float64) {
	n := len(closes)

	maxClose28 := talib.Max(closes, 28)
	minClose28 := talib.Min(closes, 28)
	hcpLcp := make([]float64, n)
	for i := range hcpLcp {
		hcpLcp[i] = maxClose28[i] - minClose28[i]
	}
	absDiffClose := make([]float64, n)
	for i := range absDiffClose {
		absDiffClose[i] = math.Abs(closes[i] - prevCloses[i])
	}
	sumAbs := talib.Sum(absDiffClose, 28)
	vhf = make([]float64, n)
	for i := range vhf {
		if sumAbs[i] != 0 {
			vhf[i] = hcpLcp[i] / sumAbs[i]
		}
	}
	cleanInf(vhf)

	return
}

func Rvi(closes, highs, lows, opens, prevCloses []float64) (rvi, rvis []float64) {
	n := len(closes)

	prevHigh := shift(highs, 1, 0)
	prevLow := shift(lows, 1, 0)

	rviX := make([]float64, n)
	rviY := make([]float64, n)
	for i := 0; i < n; i++ {

		openShift1 := safeShift(opens, i, 1)
		closeShift2 := safeShift(closes, i, 2)
		openShift2 := safeShift(opens, i, 2)
		closeShift3 := safeShift(closes, i, 3)
		openShift3 := safeShift(opens, i, 3)
		highShift2 := safeShift(highs, i, 2)
		lowShift2 := safeShift(lows, i, 2)
		highShift3 := safeShift(highs, i, 3)
		lowShift3 := safeShift(lows, i, 3)

		rviX[i] = ((closes[i] - opens[i]) +
			2*(prevCloses[i]-openShift1) +
			2*(closeShift2-openShift2) +
			(closeShift3 - openShift3)) / 6
		rviY[i] = ((highs[i] - lows[i]) +
			2*(prevHigh[i]-prevLow[i]) +
			2*(highShift2-lowShift2) +
			(highShift3 - lowShift3)) / 6
	}
	rviMa10X := talib.Sma(rviX, 10)
	rviMa10Y := talib.Sma(rviY, 10)
	rvi = make([]float64, n)
	for i := range rvi {
		if rviMa10Y[i] != 0 {
			rvi[i] = rviMa10X[i] / rviMa10Y[i]
		}
	}
	cleanInf(rvi)

	rvis = make([]float64, n)
	for i := 0; i < n; i++ {
		v0 := rvi[i]
		v1 := safeShift(rvi, i, 1)
		v2 := safeShift(rvi, i, 2)
		v3 := safeShift(rvi, i, 3)
		rvis[i] = (v0 + 2*v1 + 2*v2 + v3) / 6
	}

	cleanNan(rvis)

	return
}

func Fi(closes, volumes []float64) (fi, force2, force13 []float64) {
	n := len(closes)

	fi = make([]float64, n)
	fi[0] = 0
	for i := 1; i < n; i++ {
		fi[i] = (closes[i] - closes[i-1]) * volumes[i]
	}
	force2 = talib.Ema(fi, 2)
	force13 = talib.Ema(fi, 13)
	cleanNan(force2)
	cleanNan(force13)

	return
}

func Ene(closes []float64) (eneUe, ene, eneLe []float64) {
	n := len(closes)

	ma10 := talib.Sma(closes, 10)

	eneUe = make([]float64, n)
	eneLe = make([]float64, n)
	ene = make([]float64, n)
	for i := range eneUe {
		eneUe[i] = 1.11 * ma10[i]
		eneLe[i] = 0.91 * ma10[i]
		ene[i] = (eneUe[i] + eneLe[i]) / 2
	}

	return
}

func Vol(closes, volumes []float64) (vol5, vol10 []float64) {
	vol5 = talib.Sma(volumes, 5)
	vol10 = talib.Sma(volumes, 10)
	cleanNan(vol5)
	cleanNan(vol10)

	return
}

func Ma(closes []float64) (ma20, ma200 []float64) {
	ma20 = talib.Sma(closes, 20)
	ma200 = talib.Sma(closes, 200)
	cleanNan(ma20)
	cleanNan(ma200)

	return
}
