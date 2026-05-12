package indicators

import (
	"sort"
	"time"

	"gostock/internal"

	"github.com/markcheno/go-talib"
)

// 计算K线列表对应的全量技术指标，并根据日期范围、计算窗口、返回窗口参数对结果进行裁剪
//
// 入参说明:
//
//	kLines:       原始K线数据列表，需按日期升序排列（旧数据在前，新数据在后），若为空则直接返回nil
//	endDate:      指标计算的截止日期，格式为"20060102"，为空则使用全部传入的K线数据；非空时仅保留日期小于等于该截止日的K线
//	threshold:    返回结果的窗口大小，若大于0且小于K线总长度，则仅返回最新的threshold条带指标的K线数据，否则返回全部计算结果
//	calcThreshold:指标计算的窗口大小，若大于0且小于K线总长度，则仅使用最新的calcThreshold条K线计算指标，减少不必要的历史计算
//
// 返回值说明:
//
//	[]internal.Kline: 附加了计算完成的技术指标的K线列表，每条K线的StockIndicator字段会被赋值为对应的指标结构体
//	error:            当endDate格式非法时返回解析错误，其余场景返回nil
//
// 支持计算的技术指标列表:
//
//	趋势类: MACD、BOLL、TRIX、DMA、TEMA、PPO、ROC、SAR、ENE、MA(20/200)、SUPERTREND
//	震荡类: KDJ、RSI(6/12/24)、WR(6/10/14)、CCI、StochRSI、WT、BIAS、DPO、VHF、PSY、AR/BR
//	量能类: OBV、MFI、VR、VOL(5/10)、VWMA、EMV、CR、RVI、FI、Force Index(2/13)
//	其他类: ATR、DMI(PDI/MDI/DX/ADX/ADXR)
//
// 注意事项:
//  1. 输入K线必须严格按日期升序排列，否则指标计算结果会出现错误
//  2. 所有指标计算过程中产生的NaN值会被自动清洗为0
//  3. 指标计算依赖的历史窗口默认按对应指标通用参数实现（如MACD默认12/26/9，RSI默认周期6/12/24等）
//  4. 当calcThreshold小于指标所需的最小回溯周期时，指标前N条（不足窗口的部分）会返回0值，符合金融指标计算惯例
func CalcIndicators(kLines []internal.Kline, endDate string, threshold, calcThreshold int) ([]internal.Kline, error) {
	n := len(kLines)

	if n == 0 {
		return nil, nil
	}

	if endDate != "" {
		t, err := time.Parse("20060102", endDate)
		if err != nil {
			return nil, err
		}
		idx := sort.Search(n, func(i int) bool {
			d, _ := time.Parse("20060102", kLines[i].Date)
			return d.After(t)
		})
		kLines = kLines[:idx]
	}

	if calcThreshold > 0 && calcThreshold < n {
		kLines = kLines[n-calcThreshold:]
	}

	opens := make([]float64, n)
	highs := make([]float64, n)
	lows := make([]float64, n)
	closes := make([]float64, n)
	volumes := make([]float64, n)
	turnovers := make([]float64, n)
	changePcts := make([]float64, n)

	prevCloses := shift(closes, 1, 0)

	for i, k := range kLines {
		opens[i] = k.Open
		highs[i] = k.High
		lows[i] = k.Low
		closes[i] = k.Close
		volumes[i] = k.Volume
		turnovers[i] = k.Turnover
		changePcts[i] = k.ChangePct
	}

	indicators := make([]internal.StockIndicator, len(kLines))

	for i := range kLines {
		kLines[i].StockIndicator = &indicators[i]
	}

	mPrice, _ := mPrice(turnovers, volumes)

	macd, macds, macdh := Macd(closes)
	kdjk, kdjd, kdjj := Stoch(highs, lows, closes)
	bollUb, boll, bollLb := Boll(closes)
	trix, trix20Sma := Trix(closes)
	cr, crMa1, crMa2, crMa3 := Cr(closes, highs, lows)
	rsi, rsi6, rsi12, rsi24 := Rsi(closes)
	vr, vr6Sma := Vr(closes, volumes, changePcts)
	atr, tr := Atr(highs, lows, closes)
	pdi, mdi, dx, adx, adxr := Dmi(highs, lows, closes, atr)
	wr6, wr10, wr14 := Wr(highs, lows, closes)
	cci, cci84 := Cci(highs, lows, closes)
	dma, dma10Sma := Dma(closes)
	tema := Tema(closes)
	mfi, mfisma := Mfi(highs, lows, closes, volumes)
	vwma, mvwma := Vwma(closes, volumes, turnovers)
	ppo, ppos, ppoh := Ppo(closes)
	stochrsiK, stochrsiD := Stochrsi(closes, rsi)
	wt1, wt2 := Wt(closes, mPrice)
	supertrendUb, supertrendLb, supertrend := Supertrend(highs, lows, closes, atr)
	roc, rocma, rocema := Roc(closes)
	obv := talib.Obv(closes, volumes)
	cleanNan(obv)
	sar := talib.Sar(highs, lows, 0.02, 0.2)
	cleanNan(sar)
	psy, psyma := Psy(closes, prevCloses)
	br, ar := Brar(closes, highs, lows, opens, prevCloses)
	emv, emva := Emv(closes, highs, lows, turnovers)
	bias, bias12, bias24 := Bias(closes)
	dpo, madpo := Dpo(closes)
	vhf := Vhf(closes, prevCloses)
	rvi, rvis := Rvi(closes, highs, lows, opens, prevCloses)
	fi, force2, force13 := Fi(closes, volumes)
	eneUe, eneLe, ene := Ene(closes)
	vol5, vol10 := Vol(closes, volumes)
	ma20, ma200 := Ma(closes)

	for i := range indicators {
		indicators[i] = internal.StockIndicator{
			Macd:         macd[i],
			Macds:        macds[i],
			Macdh:        macdh[i],
			Kdjk:         kdjk[i],
			Kdjd:         kdjd[i],
			Kdjj:         kdjj[i],
			BollUb:       bollUb[i],
			Boll:         boll[i],
			BollLb:       bollLb[i],
			Trix:         trix[i],
			Trix20Sma:    trix20Sma[i],
			Cr:           cr[i],
			CrMa1:        crMa1[i],
			CrMa2:        crMa2[i],
			CrMa3:        crMa3[i],
			Rsi6:         rsi6[i],
			Rsi12:        rsi12[i],
			Rsi:          rsi[i],
			Rsi24:        rsi24[i],
			Vr:           vr[i],
			Vr6Sma:       vr6Sma[i],
			Tr:           tr[i],
			Atr:          atr[i],
			Pdi:          pdi[i],
			Mdi:          mdi[i],
			Dx:           dx[i],
			Adx:          adx[i],
			Adxr:         adxr[i],
			Wr6:          wr6[i],
			Wr10:         wr10[i],
			Wr14:         wr14[i],
			Cci:          cci[i],
			Cci84:        cci84[i],
			Dma:          dma[i],
			Dma10Sma:     dma10Sma[i],
			Tema:         tema[i],
			Mfi:          mfi[i],
			Mfisma:       mfisma[i],
			Vwma:         vwma[i],
			Mvwma:        mvwma[i],
			Ppo:          ppo[i],
			Ppos:         ppos[i],
			Ppoh:         ppoh[i],
			StochrsiK:    stochrsiK[i],
			StochrsiD:    stochrsiD[i],
			Wt1:          wt1[i],
			Wt2:          wt2[i],
			SupertrendUb: supertrendUb[i],
			Supertrend:   supertrend[i],
			SupertrendLb: supertrendLb[i],
			Roc:          roc[i],
			Rocma:        rocma[i],
			Rocema:       rocema[i],
			Obv:          obv[i],
			Sar:          sar[i],
			Psy:          psy[i],
			Psyma:        psyma[i],
			Ar:           ar[i],
			Br:           br[i],
			Emv:          emv[i],
			Emva:         emva[i],
			Bias:         bias[i],
			Bias12:       bias12[i],
			Bias24:       bias24[i],
			Dpo:          dpo[i],
			Madpo:        madpo[i],
			Vhf:          vhf[i],
			Rvi:          rvi[i],
			Rvis:         rvis[i],
			Fi:           fi[i],
			Force2:       force2[i],
			Force13:      force13[i],
			EneUe:        eneUe[i],
			Ene:          ene[i],
			EneLe:        eneLe[i],
			Vol5:         vol5[i],
			Vol10:        vol10[i],
			Ma20:         ma20[i],
			Ma200:        ma200[i],
		}
	}

	for i := range kLines {
		isBuy, buyScore := GuessBuy(kLines[i])
		isSell, sellScore := GuessSell(kLines[i])
		kLines[i].BuyScore = buyScore
		kLines[i].SellScore = sellScore

		if isBuy {
			kLines[i].IndicatorAdvice = "buy"
		} else if isSell {
			kLines[i].IndicatorAdvice = "sell"
		} else {
			kLines[i].IndicatorAdvice = "hold"
		}
	}

	if threshold > 0 && threshold < n {
		kLines = kLines[n-threshold:]
	}
	return kLines, nil
}
