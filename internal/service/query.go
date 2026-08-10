package service

import (
	"fmt"
	"math"
	"os"
	"sync"

	"github.com/Shiniese/GoStock/internal/db"
)

const defaultQueryConcurrency = 10
const defaultKlineLimit = 30

// StockSnapshot is the full snapshot of a single stock's latest trading day.
type StockSnapshot struct {
	Code       string                 `json:"code" toon:"code"`
	Name       string                 `json:"name" toon:"name"`
	Industry   string                 `json:"industry" toon:"industry"`
	Market     string                 `json:"market" toon:"market"`
	Date       string                 `json:"date" toon:"date"`
	Kline      map[string]interface{} `json:"kline" toon:"kline"`
	Indicators map[string]interface{} `json:"indicators" toon:"indicators"`
}

// GetStockSnapshot returns the latest snapshot (basic info + kline + indicators) for a stock.
func GetStockSnapshot(database *db.Database, code string, period db.Period) (*StockSnapshot, error) {
	stockDAO := db.NewStockDAO(database.DB)
	stock, err := stockDAO.Get(code)
	if err != nil {
		return nil, fmt.Errorf("get stock %s: %w", code, err)
	}

	klineDAO := db.NewKlineDAO(database.DB)
	klines, err := klineDAO.GetKlines(code, period, "", "")
	if err != nil {
		return nil, fmt.Errorf("get klines for %s: %w", code, err)
	}

	indDAO := db.NewIndicatorsDAO(database.DB)
	cur, _, err := indDAO.GetLatestWithPrev(code, period)
	if err != nil {
		return nil, fmt.Errorf("get indicators for %s: %w", code, err)
	}

	if len(klines) == 0 && cur == nil {
		return nil, fmt.Errorf("股票 %s 无数据（请先运行 sync 拉取）", code)
	}

	snap := &StockSnapshot{
		Code:       code,
		Indicators: map[string]interface{}{},
		Kline:      map[string]interface{}{},
	}
	if stock != nil {
		snap.Name = stock.Name
		snap.Industry = stock.Industry
		snap.Market = stock.Market
	}
	if len(klines) > 0 {
		k := klines[len(klines)-1]
		snap.Date = k.Date
		snap.Kline = klineQueryMap(&k)
	}
	if cur != nil {
		snap.Indicators = indicatorFieldsMap(cur)
	}
	return snap, nil
}

// KlineHistory is a series of kline rows, optionally merged with indicator fields.
type KlineHistory struct {
	Code   string                   `json:"code" toon:"code"`
	Name   string                   `json:"name" toon:"name"`
	Period string                   `json:"period" toon:"period"`
	From   string                   `json:"from" toon:"from"`
	To     string                   `json:"to" toon:"to"`
	Count  int                      `json:"count" toon:"count"`
	Rows   []map[string]interface{} `json:"rows" toon:"rows"`
}

// GetKlineHistory returns kline rows for a stock, optionally with indicator fields.
// If both from/to are empty, the last limit rows are returned (default 30).
func GetKlineHistory(database *db.Database, code string, period db.Period, from, to string, limit int, withIndicators bool, fields []string) (*KlineHistory, error) {
	klineDAO := db.NewKlineDAO(database.DB)
	klines, err := klineDAO.GetKlines(code, period, from, to)
	if err != nil {
		return nil, fmt.Errorf("get klines for %s: %w", code, err)
	}

	limitN := limit
	if limitN <= 0 {
		limitN = defaultKlineLimit
	}
	if len(klines) > limitN {
		klines = klines[len(klines)-limitN:]
	}

	var indicatorByDate map[string]map[string]interface{}
	if withIndicators {
		indDAO := db.NewIndicatorsDAO(database.DB)
		rows, err := indDAO.GetHistory(code, period, from, to)
		if err != nil {
			return nil, fmt.Errorf("get indicator history for %s: %w", code, err)
		}
		indicatorByDate = make(map[string]map[string]interface{}, len(rows))
		for i := range rows {
			m := indicatorFieldsMap(&rows[i])
			filterIndicatorFields(m, fields)
			indicatorByDate[rows[i].Date] = m
		}
	}

	stockDAO := db.NewStockDAO(database.DB)
	stock, err := stockDAO.Get(code)
	if err != nil {
		return nil, fmt.Errorf("get stock %s: %w", code, err)
	}

	hist := &KlineHistory{
		Code:   code,
		Period: periodName(period),
		From:   from,
		To:     to,
		Count:  len(klines),
		Rows:   make([]map[string]interface{}, 0, len(klines)),
	}
	if stock != nil {
		hist.Name = stock.Name
	}
	for i := range klines {
		row := klineQueryMap(&klines[i])
		if inds, ok := indicatorByDate[klines[i].Date]; ok {
			for k, v := range inds {
				row[k] = v
			}
		}
		hist.Rows = append(hist.Rows, row)
	}
	return hist, nil
}

// CandidateOut is one screening result row for JSON output.
type CandidateOut struct {
	Code      string  `json:"code" toon:"code"`
	Name      string  `json:"name,omitempty" toon:"name,omitempty"`
	Date      string  `json:"date" toon:"date"`
	Close     float64 `json:"close" toon:"close"`
	ChangePct float64 `json:"change_pct" toon:"change_pct"`
	Volume    float64 `json:"volume" toon:"volume"`
	MACD      float64 `json:"macd" toon:"macd"`
	RSI       float64 `json:"rsi" toon:"rsi"`
	KDJK      float64 `json:"kdjk" toon:"kdjk"`
	CCI       float64 `json:"cci" toon:"cci"`
	MA20      float64 `json:"ma20" toon:"ma20"`
	BuyScore  int     `json:"buy_score" toon:"buy_score"`
	Advice    string  `json:"advice" toon:"advice"`
}

// ScreenResult is the structured screening result.
type ScreenResult struct {
	Period       string         `json:"period" toon:"period"`
	Date         string         `json:"date" toon:"date"`
	TotalScanned int            `json:"total_scanned" toon:"total_scanned"`
	Matched      int            `json:"matched" toon:"matched"`
	Candidates   []CandidateOut `json:"candidates" toon:"candidates"`
}

// ScreenJSON runs the screener over all stocks and returns a structured result.
func ScreenJSON(database *db.Database, period db.Period, filters []string, sortBy string, limit int, withName bool) (*ScreenResult, error) {
	filter := ParseFilters(filters)

	indDAO := db.NewIndicatorsDAO(database.DB)
	codes, err := indDAO.DistinctCodes(period)
	if err != nil {
		return nil, fmt.Errorf("get codes: %w", err)
	}

	candidates, err := BuildCandidates(database, period, codes, defaultQueryConcurrency)
	if err != nil {
		return nil, err
	}

	result := Screen(candidates, &filter)
	matched := len(result)
	if sortBy != "" {
		SortCandidates(result, sortBy)
	}
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}

	out := &ScreenResult{
		Period:       periodName(period),
		TotalScanned: len(candidates),
		Matched:      matched,
		Candidates:   make([]CandidateOut, 0, len(result)),
	}
	if len(candidates) > 0 {
		out.Date = candidates[0].Date
	}
	for i := range result {
		c := &result[i]
		co := CandidateOut{
			Code:      c.Code,
			Date:      c.Date,
			Close:     c.Kline.Close,
			ChangePct: c.Kline.ChangePct,
			Volume:    c.Kline.Volume,
			MACD:      c.Cur.MACD,
			RSI:       c.Cur.RSI,
			KDJK:      c.Cur.KDJK,
			CCI:       c.Cur.CCI,
			MA20:      c.Cur.MA20,
			BuyScore:  int(c.Cur.BuyScore),
		}
		if withName {
			stockDAO := db.NewStockDAO(database.DB)
			if s, err := stockDAO.Get(c.Code); err == nil && s != nil {
				co.Name = s.Name
			}
		}
		out.Candidates = append(out.Candidates, co)
	}
	return out, nil
}

// BuildCandidates assembles Candidate snapshots for the given codes concurrently.
func BuildCandidates(database *db.Database, period db.Period, codes []string, concurrency int) ([]Candidate, error) {
	if concurrency <= 0 {
		concurrency = defaultQueryConcurrency
	}
	klineDAO := db.NewKlineDAO(database.DB)
	indDAO := db.NewIndicatorsDAO(database.DB)

	var mu sync.Mutex
	candidates := make([]Candidate, 0, len(codes))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for _, code := range codes {
		wg.Add(1)
		go func(c string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			cur, prev, err := indDAO.GetLatestWithPrev(c, period)
			if err != nil || cur == nil {
				return
			}
			klines, err := klineDAO.GetKlines(c, period, "", "")
			if err != nil || len(klines) == 0 {
				return
			}
			lastKline := klines[len(klines)-1]

			cand := Candidate{
				Code: c,
				Date: cur.Date,
				Cur: IndicatorSnapshot{
					MACD: cur.MACD, MACDS: cur.MACDS, MACDH: cur.MACDH,
					KDJK: cur.KDJK, KDJD: cur.KDJD, KDJJ: cur.KDJJ,
					RSI: cur.RSI, CCI: cur.CCI,
					BOLLUB: cur.BOLLUB, BOLLLB: cur.BOLLLB,
					MA20: cur.MA20, VOL5: cur.VOL5,
					BuyScore: cur.BuyScore,
				},
				Kline: KlineSnapshot{
					Close: lastKline.Close, Volume: lastKline.Volume,
					ChangePct: lastKline.ChangePct,
				},
			}
			if prev != nil {
				cand.Prev = &IndicatorSnapshot{
					MACD: prev.MACD, MACDS: prev.MACDS,
					KDJK: prev.KDJK, KDJD: prev.KDJD,
					CCI: prev.CCI,
				}
			}

			mu.Lock()
			candidates = append(candidates, cand)
			mu.Unlock()
		}(code)
	}
	wg.Wait()
	return candidates, nil
}

// PeriodInfo describes the data status of one period.
type PeriodInfo struct {
	KlineRows            int64  `json:"kline_rows" toon:"kline_rows"`
	IndicatorRows        int64  `json:"indicator_rows" toon:"indicator_rows"`
	StocksWithKline      int64  `json:"stocks_with_kline" toon:"stocks_with_kline"`
	StocksWithIndicators int64  `json:"stocks_with_indicators" toon:"stocks_with_indicators"`
	LatestDate           string `json:"latest_date" toon:"latest_date"`
	LatestSyncAt         string `json:"latest_sync_at" toon:"latest_sync_at"`
}

// DBInfo is the database overview for agent metadata queries.
type DBInfo struct {
	DBPath      string                `json:"db_path" toon:"db_path"`
	DBSizeBytes int64                 `json:"db_size_bytes" toon:"db_size_bytes"`
	StocksCount int64                 `json:"stocks_count" toon:"stocks_count"`
	Periods     map[string]PeriodInfo `json:"periods" toon:"periods"`
	Strategies  []string              `json:"strategies" toon:"strategies"`
}

// GetDBInfo returns database metadata. If period is nil, all periods are included.
func GetDBInfo(database *db.Database, period *db.Period) (*DBInfo, error) {
	info := &DBInfo{
		DBPath:  database.Path(),
		Periods: map[string]PeriodInfo{},
	}

	if info.DBPath != "" {
		if st, err := os.Stat(info.DBPath); err == nil {
			info.DBSizeBytes = st.Size()
		}
	}

	stockDAO := db.NewStockDAO(database.DB)
	count, err := stockDAO.Count()
	if err != nil {
		return nil, fmt.Errorf("count stocks: %w", err)
	}
	info.StocksCount = count

	strategyDAO := db.NewStrategyDAO(database.DB)
	strategies, err := strategyDAO.List()
	if err != nil {
		return nil, fmt.Errorf("list strategies: %w", err)
	}
	for _, s := range strategies {
		info.Strategies = append(info.Strategies, s.Name)
	}

	periods := []db.Period{db.Daily, db.Weekly, db.Monthly}
	if period != nil {
		periods = []db.Period{*period}
	}
	for _, p := range periods {
		pi, err := buildPeriodInfo(database, p)
		if err != nil {
			return nil, err
		}
		info.Periods[periodName(p)] = pi
	}
	return info, nil
}

func buildPeriodInfo(database *db.Database, p db.Period) (PeriodInfo, error) {
	var pi PeriodInfo
	klineDAO := db.NewKlineDAO(database.DB)
	indDAO := db.NewIndicatorsDAO(database.DB)

	var err error
	if pi.KlineRows, err = klineDAO.Count(p, ""); err != nil {
		return pi, fmt.Errorf("count klines: %w", err)
	}
	if pi.IndicatorRows, err = indDAO.Count(p, ""); err != nil {
		return pi, fmt.Errorf("count indicators: %w", err)
	}
	klineCodes, err := klineDAO.DistinctCodes(p)
	if err != nil {
		return pi, fmt.Errorf("distinct kline codes: %w", err)
	}
	pi.StocksWithKline = int64(len(klineCodes))
	indCodes, err := indDAO.DistinctCodes(p)
	if err != nil {
		return pi, fmt.Errorf("distinct indicator codes: %w", err)
	}
	pi.StocksWithIndicators = int64(len(indCodes))

	latest, err := indDAO.GetLatestDateAll(p)
	if err != nil {
		return pi, fmt.Errorf("latest indicator date: %w", err)
	}
	if latest != nil {
		pi.LatestDate = *latest
	}

	syncDAO := db.NewSyncLogDAO(database.DB)
	ts, err := syncDAO.LatestFinishedAt("sync daily")
	if err != nil {
		return pi, fmt.Errorf("latest sync time: %w", err)
	}
	if ts != nil {
		pi.LatestSyncAt = *ts
	}
	return pi, nil
}

func periodName(p db.Period) string {
	switch p {
	case db.Daily:
		return "daily"
	case db.Weekly:
		return "weekly"
	case db.Monthly:
		return "monthly"
	}
	return "daily"
}

func klineQueryMap(k *db.KlineRow) map[string]interface{} {
	m := map[string]interface{}{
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
	sanitizeNaN(m)
	return m
}

func indicatorFieldsMap(r *db.IndicatorRow) map[string]interface{} {
	m := map[string]interface{}{
		"macd": r.MACD, "macd_signal": r.MACDS, "macd_hist": r.MACDH,
		"kdj_k": r.KDJK, "kdj_d": r.KDJD, "kdj_j": r.KDJJ,
		"boll_upper": r.BOLLUB, "boll_mid": r.BOLL, "boll_lower": r.BOLLLB,
		"trix": r.TRIX, "trix_20_sma": r.TRIX20SMA, "tema": r.TEMA,
		"cr": r.CR, "cr_ma1": r.CRMA1, "cr_ma2": r.CRMA2, "cr_ma3": r.CRMA3,
		"rsi": r.RSI, "rsi6": r.RSI6, "rsi12": r.RSI12, "rsi24": r.RSI24,
		"vr": r.VR, "vr_6_sma": r.VR6SMA,
		"roc": r.ROC, "rocma": r.ROCMA, "rocema": r.ROCEMA,
		"dmi_pdi": r.PDI, "dmi_mdi": r.MDI, "dmi_dx": r.DX, "dmi_adx": r.ADX, "dmi_adxr": r.ADXR,
		"wr6": r.WR6, "wr10": r.WR10, "wr14": r.WR14,
		"cci": r.CCI, "cci84": r.CCI84,
		"tr": r.TR, "atr": r.ATR,
		"dma": r.DMA, "dma_10_sma": r.DMA10SMA,
		"obv": r.OBV, "sar": r.SAR,
		"psy": r.PSY, "psyma": r.PSYMA,
		"br": r.BR, "ar": r.AR,
		"emv": r.EMV, "emva": r.EMVA,
		"bias": r.BIAS, "bias12": r.BIAS12, "bias24": r.BIAS24,
		"mfi": r.MFI, "mfisma": r.MFISMA,
		"vwma": r.VWMA, "mvwma": r.MVWMA,
		"ppo": r.PPO, "ppo_signal": r.PPOS, "ppo_hist": r.PPOH,
		"wt1": r.WT1, "wt2": r.WT2,
		"supertrend_ub": r.SupertrendUB, "supertrend": r.Supertrend, "supertrend_lb": r.SupertrendLB,
		"dpo": r.DPO, "madpo": r.MADPO,
		"vhf": r.VHF, "rvi": r.RVI, "rvis": r.RVIS,
		"fi": r.FI, "force_2": r.Force2, "force_13": r.Force13,
		"ene_ue": r.ENEUE, "ene": r.ENE, "ene_le": r.ENELE,
		"vol5": r.VOL5, "vol10": r.VOL10,
		"ma5": r.MA5, "ma10": r.MA10, "ma20": r.MA20, "ma30": r.MA30, "ma60": r.MA60, "ma200": r.MA200,
		"expma12": r.EXPMA12, "expma50": r.EXPMA50,
		"obv_ma": r.OBVMA, "bbi": r.BBI,
		"stochrsi_k": r.StochRSIK, "stochrsi_d": r.StochRSID,
		"buy_score": float64(r.BuyScore), "sell_score": float64(r.SellScore), "advice": r.Advice,
	}
	sanitizeNaN(m)
	return m
}

func filterIndicatorFields(m map[string]interface{}, fields []string) {
	if len(fields) == 0 {
		return
	}
	keep := make(map[string]bool, len(fields))
	for _, f := range fields {
		keep[f] = true
	}
	for k := range m {
		if !keep[k] {
			delete(m, k)
		}
	}
}

func sanitizeNaN(m map[string]interface{}) {
	for k, v := range m {
		if f, ok := v.(float64); ok && (math.IsNaN(f) || math.IsInf(f, 0)) {
			m[k] = nil
		}
	}
}
