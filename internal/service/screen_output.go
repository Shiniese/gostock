package service

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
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

func candidateFieldValue(c *Candidate, field string) float64 {
	switch field {
	case "rsi":
		return c.Cur.RSI
	case "macd":
		return c.Cur.MACD
	case "cci":
		return c.Cur.CCI
	case "close":
		return c.Kline.Close
	case "change_pct":
		return c.Kline.ChangePct
	case "volume":
		return c.Kline.Volume
	case "ma20":
		return c.Cur.MA20
	default:
		return c.Cur.RSI
	}
}

func candidateMap(c *Candidate) map[string]interface{} {
	return map[string]interface{}{
		"code":       c.Code,
		"date":       c.Date,
		"close":      c.Kline.Close,
		"change_pct": c.Kline.ChangePct,
		"volume":     c.Kline.Volume,
		"macd":       c.Cur.MACD,
		"macds":      c.Cur.MACDS,
		"macdh":      c.Cur.MACDH,
		"rsi":        c.Cur.RSI,
		"kdjk":       c.Cur.KDJK,
		"kdjd":       c.Cur.KDJD,
		"cci":        c.Cur.CCI,
		"ma20":       c.Cur.MA20,
		"boll_ub":    c.Cur.BOLLUB,
		"boll_lb":    c.Cur.BOLLLB,
	}
}

// WriteScreenCSV writes screening results in CSV format.
func WriteScreenCSV(w io.Writer, candidates []Candidate) error {
	header := "code,date,close,change_pct,volume,macd,macds,macdh,rsi,kdjk,kdjd,cci,ma20,boll_ub,boll_lb"
	if _, err := fmt.Fprintln(w, header); err != nil {
		return err
	}
	for _, c := range candidates {
		if _, err := fmt.Fprintf(w, "%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
			c.Code, c.Date,
			fmtFloat(c.Kline.Close), fmtFloat(c.Kline.ChangePct), fmtFloat(c.Kline.Volume),
			fmtFloat(c.Cur.MACD), fmtFloat(c.Cur.MACDS), fmtFloat(c.Cur.MACDH),
			fmtFloat(c.Cur.RSI), fmtFloat(c.Cur.KDJK), fmtFloat(c.Cur.KDJD),
			fmtFloat(c.Cur.CCI), fmtFloat(c.Cur.MA20),
			fmtFloat(c.Cur.BOLLUB), fmtFloat(c.Cur.BOLLLB),
		); err != nil {
			return err
		}
	}
	return nil
}

// candidateMaps converts candidates to maps for structured (JSON/TOON) output.
func candidateMaps(candidates []Candidate) []map[string]interface{} {
	arr := make([]map[string]interface{}, len(candidates))
	for i := range candidates {
		arr[i] = candidateMap(&candidates[i])
	}
	return arr
}

// WriteScreenJSON writes screening results as a JSON array.
func WriteScreenJSON(w io.Writer, candidates []Candidate) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(candidateMaps(candidates))
}

// WriteScreenTOON writes screening results as a TOON document (compact, token-efficient).
func WriteScreenTOON(w io.Writer, candidates []Candidate) error {
	b, err := toon.Marshal(candidateMaps(candidates), toon.WithLengthMarkers(true))
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = w.Write(b)
	return err
}

// WriteScreenTable writes screening results as an aligned table.
func WriteScreenTable(w io.Writer, candidates []Candidate) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "CODE\tDATE\tCLOSE\tCHG%\tVOLUME\tMACD\tRSI\tKDJK\tCCI"); err != nil {
		return err
	}
	for _, c := range candidates {
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			c.Code, c.Date,
			fmtFloat(c.Kline.Close), fmtFloat(c.Kline.ChangePct), fmtFloat(c.Kline.Volume),
			fmtFloat(c.Cur.MACD), fmtFloat(c.Cur.RSI), fmtFloat(c.Cur.KDJK), fmtFloat(c.Cur.CCI),
		); err != nil {
			return err
		}
	}
	return tw.Flush()
}
