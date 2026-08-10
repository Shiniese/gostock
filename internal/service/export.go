package service

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/Shiniese/GoStock/internal/indicators"
	"github.com/toon-format/toon-go"
)

// ExportRow holds one K-line row with optional indicator data.
type ExportRow struct {
	Kline     db.KlineRow
	Indicator *indicators.IndicatorRowOut
}

// klineHeader returns the standard K-line CSV header fields.
var klineHeader = []string{"code", "date", "open", "close", "high", "low", "volume", "turnover",
	"change_pct", "amplitude", "change_amt", "turnover_rate"}

// indicatorHeaders returns all indicator header field names in schema order.
var indicatorHeaders = []string{
	"macd", "macds", "macdh", "kdjk", "kdjd", "kdjj",
	"boll_ub", "boll", "boll_lb",
	"trix", "trix_20_sma", "tema", "cr", "cr_ma1", "cr_ma2", "cr_ma3",
	"rsi", "rsi6", "rsi12", "rsi24",
	"vr", "vr_6_sma", "roc", "rocma", "rocema",
	"pdi", "mdi", "dx", "adx", "adxr",
	"wr_6", "wr_10", "wr_14", "cci", "cci_84",
	"tr", "atr", "dma", "dma_10_sma", "obv", "sar",
	"psy", "psyma", "br", "ar", "emv", "emva",
	"bias", "bias_12", "bias_24", "mfi", "mfisma",
	"vwma", "mvwma", "ppo", "ppos", "ppoh",
	"wt1", "wt2", "supertrend_ub", "supertrend", "supertrend_lb",
	"dpo", "madpo", "vhf", "rvi", "rvis",
	"fi", "force_2", "force_13",
	"ene_ue", "ene", "ene_le",
	"vol5", "vol10", "ma20", "ma200", "ma5", "ma10", "ma30", "ma60",
	"expma12", "expma50", "obv_ma", "bbi", "stochrsi_k", "stochrsi_d",
	"buy_score", "sell_score", "advice",
}

// BuildExportRows builds export rows for given codes (or all if codes is empty).
func BuildExportRows(database *db.Database, codes []string, period db.Period, from, to string, includeIndicators bool) ([]ExportRow, error) {
	klineDAO := db.NewKlineDAO(database.DB)

	targetCodes := codes
	if len(targetCodes) == 0 {
		var err error
		targetCodes, err = klineDAO.DistinctCodes(period)
		if err != nil {
			return nil, fmt.Errorf("get distinct codes: %w", err)
		}
	}

	var rows []ExportRow
	for _, code := range targetCodes {
		klines, err := klineDAO.GetKlines(code, period, from, to)
		if err != nil {
			return nil, fmt.Errorf("get klines for %s: %w", code, err)
		}
		for _, k := range klines {
			r := ExportRow{Kline: k}
			if includeIndicators {
				indDAO := db.NewIndicatorsDAO(database.DB)
				indRow, err := indDAO.GetRow(code, k.Date, period)
				if err == nil && indRow != nil {
					r.Indicator = indicatorRowToOut(indRow)
				}
			}
			rows = append(rows, r)
		}
	}
	return rows, nil
}

func indicatorRowToOut(in *db.IndicatorRow) *indicators.IndicatorRowOut {
	if in == nil {
		return nil
	}
	return &indicators.IndicatorRowOut{
		Code: in.Code, Date: in.Date,
		MACD: in.MACD, MACDS: in.MACDS, MACDH: in.MACDH,
		KDJK: in.KDJK, KDJD: in.KDJD, KDJJ: in.KDJJ,
		BOLLUB: in.BOLLUB, BOLL: in.BOLL, BOLLLB: in.BOLLLB,
		TRIX: in.TRIX, TRIX20SMA: in.TRIX20SMA, TEMA: in.TEMA,
		CR: in.CR, CRMA1: in.CRMA1, CRMA2: in.CRMA2, CRMA3: in.CRMA3,
		RSI: in.RSI, RSI6: in.RSI6, RSI12: in.RSI12, RSI24: in.RSI24,
		VR: in.VR, VR6SMA: in.VR6SMA,
		ROC: in.ROC, ROCMA: in.ROCMA, ROCEMA: in.ROCEMA,
		PDI: in.PDI, MDI: in.MDI, DX: in.DX, ADX: in.ADX, ADXR: in.ADXR,
		WR6: in.WR6, WR10: in.WR10, WR14: in.WR14,
		CCI: in.CCI, CCI84: in.CCI84,
		TR: in.TR, ATR: in.ATR, DMA: in.DMA, DMA10SMA: in.DMA10SMA,
		OBV: in.OBV, SAR: in.SAR,
		PSY: in.PSY, PSYMA: in.PSYMA,
		BR: in.BR, AR: in.AR,
		EMV: in.EMV, EMVA: in.EMVA,
		BIAS: in.BIAS, BIAS12: in.BIAS12, BIAS24: in.BIAS24,
		MFI: in.MFI, MFISMA: in.MFISMA,
		VWMA: in.VWMA, MVWMA: in.MVWMA,
		PPO: in.PPO, PPOS: in.PPOS, PPOH: in.PPOH,
		WT1: in.WT1, WT2: in.WT2,
		SupertrendUB: in.SupertrendUB, Supertrend: in.Supertrend, SupertrendLB: in.SupertrendLB,
		DPO: in.DPO, MADPO: in.MADPO,
		VHF: in.VHF, RVI: in.RVI, RVIS: in.RVIS,
		FI: in.FI, Force2: in.Force2, Force13: in.Force13,
		ENEUE: in.ENEUE, ENE: in.ENE, ENELE: in.ENELE,
		VOL5: in.VOL5, VOL10: in.VOL10,
		MA20: in.MA20, MA200: in.MA200,
		MA5: in.MA5, MA10: in.MA10, MA30: in.MA30, MA60: in.MA60,
		EXPMA12: in.EXPMA12, EXPMA50: in.EXPMA50,
		OBVMA: in.OBVMA, BBI: in.BBI,
		StochRSIK: in.StochRSIK, StochRSID: in.StochRSID,
		BuyScore: in.BuyScore, SellScore: in.SellScore, Advice: in.Advice,
	}
}

// indicatorValue extracts a named indicator value from an ExportRow.
func indicatorValue(r *ExportRow, col string) float64 {
	ind := r.Indicator
	if ind == nil {
		return 0
	}
	switch col {
	case "macd":
		return ind.MACD
	case "macds":
		return ind.MACDS
	case "macdh":
		return ind.MACDH
	case "kdjk":
		return ind.KDJK
	case "kdjd":
		return ind.KDJD
	case "kdjj":
		return ind.KDJJ
	case "boll_ub":
		return ind.BOLLUB
	case "boll":
		return ind.BOLL
	case "boll_lb":
		return ind.BOLLLB
	case "trix":
		return ind.TRIX
	case "tema":
		return ind.TEMA
	case "rsi":
		return ind.RSI
	case "vr":
		return ind.VR
	case "roc":
		return ind.ROC
	case "pdi":
		return ind.PDI
	case "mdi":
		return ind.MDI
	case "adx":
		return ind.ADX
	case "wr_14":
		return ind.WR14
	case "cci":
		return ind.CCI
	case "atr":
		return ind.ATR
	case "dma":
		return ind.DMA
	case "psy":
		return ind.PSY
	case "br":
		return ind.BR
	case "ar":
		return ind.AR
	case "emv":
		return ind.EMV
	case "bias":
		return ind.BIAS
	case "mfi":
		return ind.MFI
	case "vwma":
		return ind.VWMA
	case "ppo":
		return ind.PPO
	case "wt1":
		return ind.WT1
	case "wt2":
		return ind.WT2
	case "supertrend":
		return ind.Supertrend
	case "dpo":
		return ind.DPO
	case "vhf":
		return ind.VHF
	case "rvi":
		return ind.RVI
	case "ene":
		return ind.ENE
	case "vol5":
		return ind.VOL5
	case "vol10":
		return ind.VOL10
	case "ma5":
		return ind.MA5
	case "ma10":
		return ind.MA10
	case "ma20":
		return ind.MA20
	case "ma30":
		return ind.MA30
	case "ma60":
		return ind.MA60
	case "ma200":
		return ind.MA200
	case "expma12":
		return ind.EXPMA12
	case "expma50":
		return ind.EXPMA50
	case "obv":
		return ind.OBV
	case "obv_ma":
		return ind.OBVMA
	case "sar":
		return ind.SAR
	case "bbi":
		return ind.BBI
	case "stochrsi_k":
		return ind.StochRSIK
	case "stochrsi_d":
		return ind.StochRSID
	case "buy_score":
		return float64(ind.BuyScore)
	case "sell_score":
		return float64(ind.SellScore)
	default:
		return 0
	}
}

// WriteCSV writes export rows in CSV format.
func WriteCSV(w io.Writer, rows []ExportRow, includeIndicators bool) error {
	header := make([]string, len(klineHeader))
	copy(header, klineHeader)
	if includeIndicators {
		header = append(header, indicatorHeaders...)
	}
	if _, err := fmt.Fprintln(w, strings.Join(header, ",")); err != nil {
		return err
	}

	for _, r := range rows {
		fields := klineRowFields(&r.Kline)
		if includeIndicators {
			for _, col := range indicatorHeaders {
				fields = append(fields, fmtFloat(indicatorValue(&r, col)))
			}
		}
		if _, err := fmt.Fprintln(w, strings.Join(fields, ",")); err != nil {
			return err
		}
	}
	return nil
}

// WriteTable writes export rows as an aligned table.
func WriteTable(w io.Writer, rows []ExportRow, includeIndicators bool) error {
	header := make([]string, len(klineHeader))
	copy(header, klineHeader)
	if includeIndicators {
		header = append(header, indicatorHeaders...)
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, strings.Join(header, "\t")); err != nil {
		return err
	}

	for _, r := range rows {
		fields := klineRowFields(&r.Kline)
		if includeIndicators {
			for _, col := range indicatorHeaders {
				fields = append(fields, fmtFloat(indicatorValue(&r, col)))
			}
		}
		if _, err := fmt.Fprintln(tw, strings.Join(fields, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// exportRowMaps converts export rows to maps for structured (JSON/TOON) output.
func exportRowMaps(rows []ExportRow, includeIndicators bool) []map[string]interface{} {
	arr := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		obj := klineRowMap(&r.Kline)
		if includeIndicators && r.Indicator != nil {
			for _, col := range indicatorHeaders {
				obj[col] = indicatorValue(&r, col)
			}
		}
		arr = append(arr, obj)
	}
	return arr
}

// WriteJSON writes export rows as a JSON array.
func WriteJSON(w io.Writer, rows []ExportRow, includeIndicators bool) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(exportRowMaps(rows, includeIndicators))
}

// WriteTOON writes export rows as a TOON document (compact, token-efficient).
func WriteTOON(w io.Writer, rows []ExportRow, includeIndicators bool) error {
	b, err := toon.Marshal(exportRowMaps(rows, includeIndicators), toon.WithLengthMarkers(true))
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = w.Write(b)
	return err
}

// klineRowFields returns string fields for a KlineRow in CSV order.
func klineRowFields(k *db.KlineRow) []string {
	return []string{
		k.Code, k.Date,
		fmtFloat(k.Open), fmtFloat(k.Close), fmtFloat(k.High), fmtFloat(k.Low),
		fmtFloat(k.Volume), fmtFloat(k.Turnover),
		fmtFloat(k.ChangePct), fmtFloat(k.Amplitude), fmtFloat(k.ChangeAmt), fmtFloat(k.TurnoverRate),
	}
}

// klineRowMap returns a map of kline fields for JSON output.
func klineRowMap(k *db.KlineRow) map[string]interface{} {
	return map[string]interface{}{
		"code":          k.Code,
		"date":          k.Date,
		"open":          k.Open,
		"close":         k.Close,
		"high":          k.High,
		"low":           k.Low,
		"volume":        k.Volume,
		"turnover":      k.Turnover,
		"change_pct":    k.ChangePct,
		"amplitude":     k.Amplitude,
		"change_amt":    k.ChangeAmt,
		"turnover_rate": k.TurnoverRate,
	}
}

// fmtFloat formats a float64 as a string. Integer values show no decimal,
// others show 4 decimal places. NaN becomes empty string.
func fmtFloat(v float64) string {
	if math.IsNaN(v) {
		return ""
	}
	if v == float64(int64(v)) {
		return fmt.Sprintf("%d", int64(v))
	}
	return fmt.Sprintf("%.4f", v)
}
