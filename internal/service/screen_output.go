package service

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/toon-format/toon-go"
)

// SortCandidates sorts candidates ascending by the given field.
// Unknown fields fall back to RSI.
func SortCandidates(candidates []Candidate, field string) {
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidateFieldValue(&candidates[i], field) < candidateFieldValue(&candidates[j], field)
	})
}

// candidateGetters maps every supported field name to its value getter.
// Field names use the same snake_case as the expression engine and
// indicatorFieldsMap.
var candidateGetters = map[string]func(c *Candidate) float64{
	"rsi": func(c *Candidate) float64 { return c.Cur.RSI },
	"rsi6": func(c *Candidate) float64 {
		return c.Cur.RSI6
	},
	"rsi12":  func(c *Candidate) float64 { return c.Cur.RSI12 },
	"rsi24":  func(c *Candidate) float64 { return c.Cur.RSI24 },
	"macd":   func(c *Candidate) float64 { return c.Cur.MACD },
	"macd_signal": func(c *Candidate) float64 {
		return c.Cur.MACDS
	},
	"macd_hist": func(c *Candidate) float64 { return c.Cur.MACDH },
	"cci":       func(c *Candidate) float64 { return c.Cur.CCI },
	"cci84":     func(c *Candidate) float64 { return c.Cur.CCI84 },
	"kdj_k":     func(c *Candidate) float64 { return c.Cur.KDJK },
	"kdj_d":     func(c *Candidate) float64 { return c.Cur.KDJD },
	"kdj_j":     func(c *Candidate) float64 { return c.Cur.KDJJ },
	"boll_upper": func(c *Candidate) float64 {
		return c.Cur.BOLLUB
	},
	"boll_mid":   func(c *Candidate) float64 { return c.Cur.BOLL },
	"boll_lower": func(c *Candidate) float64 { return c.Cur.BOLLLB },
	"ma5":        func(c *Candidate) float64 { return c.Cur.MA5 },
	"ma10":       func(c *Candidate) float64 { return c.Cur.MA10 },
	"ma20":       func(c *Candidate) float64 { return c.Cur.MA20 },
	"ma30":       func(c *Candidate) float64 { return c.Cur.MA30 },
	"ma60":       func(c *Candidate) float64 { return c.Cur.MA60 },
	"ma200":      func(c *Candidate) float64 { return c.Cur.MA200 },
	"vol5":       func(c *Candidate) float64 { return c.Cur.VOL5 },
	"vol10":      func(c *Candidate) float64 { return c.Cur.VOL10 },
	"obv":        func(c *Candidate) float64 { return c.Cur.OBV },
	"obv_ma":     func(c *Candidate) float64 { return c.Cur.OBVMA },
	"buy_score":  func(c *Candidate) float64 { return float64(c.Cur.BuyScore) },
	"sell_score": func(c *Candidate) float64 { return float64(c.Cur.SellScore) },
	"trix":       func(c *Candidate) float64 { return c.Cur.TRIX },
	"trix_20_sma": func(c *Candidate) float64 {
		return c.Cur.TRIX20SMA
	},
	"tema": func(c *Candidate) float64 { return c.Cur.TEMA },
	"cr":   func(c *Candidate) float64 { return c.Cur.CR },
	"cr_ma1": func(c *Candidate) float64 {
		return c.Cur.CRMA1
	},
	"cr_ma2":  func(c *Candidate) float64 { return c.Cur.CRMA2 },
	"cr_ma3":  func(c *Candidate) float64 { return c.Cur.CRMA3 },
	"vr":      func(c *Candidate) float64 { return c.Cur.VR },
	"vr_6_sma": func(c *Candidate) float64 {
		return c.Cur.VR6SMA
	},
	"roc": func(c *Candidate) float64 { return c.Cur.ROC },
	"rocma": func(c *Candidate) float64 {
		return c.Cur.ROCMA
	},
	"rocema":   func(c *Candidate) float64 { return c.Cur.ROCEMA },
	"dmi_pdi":  func(c *Candidate) float64 { return c.Cur.PDI },
	"dmi_mdi":  func(c *Candidate) float64 { return c.Cur.MDI },
	"dmi_dx":   func(c *Candidate) float64 { return c.Cur.DX },
	"dmi_adx":  func(c *Candidate) float64 { return c.Cur.ADX },
	"dmi_adxr": func(c *Candidate) float64 { return c.Cur.ADXR },
	"wr6":      func(c *Candidate) float64 { return c.Cur.WR6 },
	"wr10":     func(c *Candidate) float64 { return c.Cur.WR10 },
	"wr14":     func(c *Candidate) float64 { return c.Cur.WR14 },
	"tr":       func(c *Candidate) float64 { return c.Cur.TR },
	"atr":      func(c *Candidate) float64 { return c.Cur.ATR },
	"dma":      func(c *Candidate) float64 { return c.Cur.DMA },
	"dma_10_sma": func(c *Candidate) float64 {
		return c.Cur.DMA10SMA
	},
	"sar":   func(c *Candidate) float64 { return c.Cur.SAR },
	"psy":   func(c *Candidate) float64 { return c.Cur.PSY },
	"psyma": func(c *Candidate) float64 { return c.Cur.PSYMA },
	"br":    func(c *Candidate) float64 { return c.Cur.BR },
	"ar":    func(c *Candidate) float64 { return c.Cur.AR },
	"emv":   func(c *Candidate) float64 { return c.Cur.EMV },
	"emva":  func(c *Candidate) float64 { return c.Cur.EMVA },
	"bias":  func(c *Candidate) float64 { return c.Cur.BIAS },
	"bias12": func(c *Candidate) float64 {
		return c.Cur.BIAS12
	},
	"bias24":  func(c *Candidate) float64 { return c.Cur.BIAS24 },
	"mfi":     func(c *Candidate) float64 { return c.Cur.MFI },
	"mfisma":  func(c *Candidate) float64 { return c.Cur.MFISMA },
	"vwma":    func(c *Candidate) float64 { return c.Cur.VWMA },
	"mvwma":   func(c *Candidate) float64 { return c.Cur.MVWMA },
	"ppo":     func(c *Candidate) float64 { return c.Cur.PPO },
	"ppo_signal": func(c *Candidate) float64 {
		return c.Cur.PPOS
	},
	"ppo_hist": func(c *Candidate) float64 { return c.Cur.PPOH },
	"wt1":      func(c *Candidate) float64 { return c.Cur.WT1 },
	"wt2":      func(c *Candidate) float64 { return c.Cur.WT2 },
	"supertrend_ub": func(c *Candidate) float64 {
		return c.Cur.SupertrendUB
	},
	"supertrend": func(c *Candidate) float64 { return c.Cur.Supertrend },
	"supertrend_lb": func(c *Candidate) float64 {
		return c.Cur.SupertrendLB
	},
	"dpo":    func(c *Candidate) float64 { return c.Cur.DPO },
	"madpo":  func(c *Candidate) float64 { return c.Cur.MADPO },
	"vhf":    func(c *Candidate) float64 { return c.Cur.VHF },
	"rvi":    func(c *Candidate) float64 { return c.Cur.RVI },
	"rvis":   func(c *Candidate) float64 { return c.Cur.RVIS },
	"fi":     func(c *Candidate) float64 { return c.Cur.FI },
	"force_2": func(c *Candidate) float64 {
		return c.Cur.Force2
	},
	"force_13": func(c *Candidate) float64 {
		return c.Cur.Force13
	},
	"ene_ue":   func(c *Candidate) float64 { return c.Cur.ENEUE },
	"ene":      func(c *Candidate) float64 { return c.Cur.ENE },
	"ene_le":   func(c *Candidate) float64 { return c.Cur.ENELE },
	"expma12":  func(c *Candidate) float64 { return c.Cur.EXPMA12 },
	"expma50":  func(c *Candidate) float64 { return c.Cur.EXPMA50 },
	"bbi":      func(c *Candidate) float64 { return c.Cur.BBI },
	"stochrsi_k": func(c *Candidate) float64 {
		return c.Cur.StochRSIK
	},
	"stochrsi_d": func(c *Candidate) float64 {
		return c.Cur.StochRSID
	},
	"close":        func(c *Candidate) float64 { return c.Kline.Close },
	"open":         func(c *Candidate) float64 { return c.Kline.Open },
	"high":         func(c *Candidate) float64 { return c.Kline.High },
	"low":          func(c *Candidate) float64 { return c.Kline.Low },
	"change_pct":   func(c *Candidate) float64 { return c.Kline.ChangePct },
	"volume":       func(c *Candidate) float64 { return c.Kline.Volume },
	"turnover":     func(c *Candidate) float64 { return c.Kline.Turnover },
	"amplitude":    func(c *Candidate) float64 { return c.Kline.Amplitude },
	"change_amt":   func(c *Candidate) float64 { return c.Kline.ChangeAmt },
	"turnover_rate": func(c *Candidate) float64 {
		return c.Kline.TurnoverRate
	},
}

func candidateFieldValue(c *Candidate, field string) float64 {
	if c.Cur == nil || c.Kline == nil {
		return 0
	}
	if g, ok := candidateGetters[field]; ok {
		return g(c)
	}
	return c.Cur.RSI
}

// defaultScreenFields are the default output columns when --fields is empty:
// kline fields only.
var defaultScreenFields = []string{
	"open", "close", "high", "low", "volume", "turnover",
	"change_pct", "amplitude", "change_amt", "turnover_rate",
}

// resolveScreenFields returns the effective field list for output. code and
// date are always included and placed first.
func resolveScreenFields(fields []string) []string {
	if len(fields) == 0 {
		fields = defaultScreenFields
	}
	seen := map[string]bool{"code": true, "date": true}
	out := []string{"code", "date"}
	for _, f := range fields {
		if seen[f] {
			continue
		}
		seen[f] = true
		if _, ok := candidateGetters[f]; ok {
			out = append(out, f)
		}
	}
	return out
}

func candidateMap(c *Candidate, fields []string) map[string]interface{} {
	fs := resolveScreenFields(fields)
	m := make(map[string]interface{}, len(fs))
	for _, f := range fs {
		switch f {
		case "code":
			m[f] = c.Code
		case "date":
			m[f] = c.Date
		default:
			m[f] = candidateFieldValue(c, f)
		}
	}
	return m
}

// WriteScreenCSV writes screening results in CSV format.
func WriteScreenCSV(w io.Writer, candidates []Candidate, fields []string) error {
	fs := resolveScreenFields(fields)
	if _, err := fmt.Fprintln(w, strings.Join(fs, ",")); err != nil {
		return err
	}
	for i := range candidates {
		c := &candidates[i]
		vals := make([]string, 0, len(fs))
		for _, f := range fs {
			switch f {
			case "code":
				vals = append(vals, c.Code)
			case "date":
				vals = append(vals, c.Date)
			default:
				vals = append(vals, fmtFloat(candidateFieldValue(c, f)))
			}
		}
		if _, err := fmt.Fprintln(w, strings.Join(vals, ",")); err != nil {
			return err
		}
	}
	return nil
}

// candidateMaps converts candidates to maps for structured (JSON/TOON) output.
func candidateMaps(candidates []Candidate, fields []string) []map[string]interface{} {
	arr := make([]map[string]interface{}, len(candidates))
	for i := range candidates {
		arr[i] = candidateMap(&candidates[i], fields)
	}
	return arr
}

// WriteScreenJSON writes screening results as a JSON array.
func WriteScreenJSON(w io.Writer, candidates []Candidate, fields []string) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(candidateMaps(candidates, fields))
}

// WriteScreenTOON writes screening results as a TOON document (compact, token-efficient).
func WriteScreenTOON(w io.Writer, candidates []Candidate, fields []string) error {
	b, err := toon.Marshal(candidateMaps(candidates, fields), toon.WithLengthMarkers(true))
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = w.Write(b)
	return err
}

// WriteScreenTable writes screening results as an aligned table.
func WriteScreenTable(w io.Writer, candidates []Candidate, fields []string) error {
	fs := resolveScreenFields(fields)
	header := make([]string, 0, len(fs))
	for _, f := range fs {
		header = append(header, strings.ToUpper(f))
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, strings.Join(header, "\t")); err != nil {
		return err
	}
	for i := range candidates {
		c := &candidates[i]
		vals := make([]string, 0, len(fs))
		for _, f := range fs {
			switch f {
			case "code":
				vals = append(vals, c.Code)
			case "date":
				vals = append(vals, c.Date)
			default:
				vals = append(vals, fmtFloat(candidateFieldValue(c, f)))
			}
		}
		if _, err := fmt.Fprintln(tw, strings.Join(vals, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}
