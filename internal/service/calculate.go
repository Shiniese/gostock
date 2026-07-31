package service

import (
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/indicators"
)

type CalcMode int

const (
	ModeIncremental CalcMode = iota
	ModeFull
)

func computeAndStore(database *db.Database, code string, period db.Period, full bool) error {
	klineDAO := db.NewKlineDAO(database.DB)
	klines, err := klineDAO.GetKlines(code, period, "", "")
	if err != nil {
		return fmt.Errorf("get klines for %s: %w", code, err)
	}
	if len(klines) == 0 {
		return nil
	}

	inputs := klinesToInput(code, klines)
	results := indicators.ComputeIndicators(inputs)
	allRows := resultsToIndicatorRows(code, results)

	if full {
		indDAO := db.NewIndicatorsDAO(database.DB)
		return indDAO.BulkUpsert(period, allRows)
	}

	indDAO := db.NewIndicatorsDAO(database.DB)
	latestDate, err := indDAO.GetLatestDate(code, period)
	if err != nil {
		return fmt.Errorf("get latest indicator date for %s: %w", code, err)
	}
	if latestDate == nil {
		return indDAO.BulkUpsert(period, allRows)
	}
	var newRows []db.IndicatorRow
	for _, r := range allRows {
		if r.Date > *latestDate {
			newRows = append(newRows, r)
		}
	}
	if len(newRows) == 0 {
		return nil
	}
	return indDAO.BulkUpsert(period, newRows)
}

func CalculateAll(database *db.Database, period db.Period, codes []string, concurrency int, mode CalcMode) error {
	return CalculateAllWithProgress(database, period, codes, concurrency, mode, nil)
}

func CalculateAllWithProgress(database *db.Database, period db.Period, codes []string, concurrency int, mode CalcMode, progress ProgressFunc) error {
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	errCh := make(chan error, len(codes))
	var done int64

	for _, code := range codes {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			full := mode == ModeFull
			if err := computeAndStore(database, c, period, full); err != nil {
				errCh <- err
			}
			cur := int(atomic.AddInt64(&done, 1))
			if progress != nil {
				progress(cur, len(codes))
			}
		}(code)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

func klinesToInput(code string, klines []db.KlineRow) []indicators.KlineInput {
	result := make([]indicators.KlineInput, len(klines))
	for i, k := range klines {
		result[i] = indicators.KlineInput{
			Code:         code,
			Date:         k.Date,
			Open:         k.Open,
			Close:        k.Close,
			High:         k.High,
			Low:          k.Low,
			Volume:       k.Volume,
			Turnover:     k.Turnover,
			ChangePct:    k.ChangePct,
			Amplitude:    k.Amplitude,
			ChangeAmt:    k.ChangeAmt,
			TurnoverRate: k.TurnoverRate,
		}
	}
	return result
}

func resultsToIndicatorRows(code string, results []indicators.IndicatorRowOut) []db.IndicatorRow {
	rows := make([]db.IndicatorRow, len(results))
	for i, r := range results {
		rows[i] = db.IndicatorRow{
			Code:   code,
			Date:   r.Date,
			MACD:   r.MACD,
			MACDS:  r.MACDS,
			MACDH:  r.MACDH,
			KDJK:   r.KDJK,
			KDJD:   r.KDJD,
			KDJJ:   r.KDJJ,
			BOLLUB: r.BOLLUB,
			BOLL:   r.BOLL,
			BOLLLB: r.BOLLLB,
			TRIX:   r.TRIX, TRIX20SMA: r.TRIX20SMA, TEMA: r.TEMA,
			CR: r.CR, CRMA1: r.CRMA1, CRMA2: r.CRMA2, CRMA3: r.CRMA3,
			RSI: r.RSI, RSI6: r.RSI6, RSI12: r.RSI12, RSI24: r.RSI24,
			VR: r.VR, VR6SMA: r.VR6SMA,
			ROC: r.ROC, ROCMA: r.ROCMA, ROCEMA: r.ROCEMA,
			PDI: r.PDI, MDI: r.MDI, DX: r.DX, ADX: r.ADX, ADXR: r.ADXR,
			WR6: r.WR6, WR10: r.WR10, WR14: r.WR14,
			CCI: r.CCI, CCI84: r.CCI84,
			TR: r.TR, ATR: r.ATR, DMA: r.DMA, DMA10SMA: r.DMA10SMA,
			OBV: r.OBV, SAR: r.SAR,
			PSY: r.PSY, PSYMA: r.PSYMA,
			BR: r.BR, AR: r.AR,
			EMV: r.EMV, EMVA: r.EMVA,
			BIAS: r.BIAS, BIAS12: r.BIAS12, BIAS24: r.BIAS24,
			MFI: r.MFI, MFISMA: r.MFISMA,
			VWMA: r.VWMA, MVWMA: r.MVWMA,
			PPO: r.PPO, PPOS: r.PPOS, PPOH: r.PPOH,
			WT1: r.WT1, WT2: r.WT2,
			SupertrendUB: r.SupertrendUB, Supertrend: r.Supertrend, SupertrendLB: r.SupertrendLB,
			DPO: r.DPO, MADPO: r.MADPO,
			VHF: r.VHF, RVI: r.RVI, RVIS: r.RVIS,
			FI: r.FI, Force2: r.Force2, Force13: r.Force13,
			ENEUE: r.ENEUE, ENE: r.ENE, ENELE: r.ENELE,
			VOL5: r.VOL5, VOL10: r.VOL10,
			MA20: r.MA20, MA200: r.MA200,
			MA5: r.MA5, MA10: r.MA10, MA30: r.MA30, MA60: r.MA60,
			EXPMA12: r.EXPMA12, EXPMA50: r.EXPMA50,
			OBVMA: r.OBVMA, BBI: r.BBI,
			StochRSIK: r.StochRSIK, StochRSID: r.StochRSID,
			BuyScore: r.BuyScore, SellScore: r.SellScore, Advice: r.Advice,
		}
	}
	return rows
}
