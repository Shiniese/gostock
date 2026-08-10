package expr

import (
	"fmt"
	"math"
	"sync"

	"github.com/Shiniese/GoStock/internal/db"
	"github.com/expr-lang/expr/vm"
)

// PrevEnv is the previous trading day's snapshot. Field names must match
// ScreenEnv so expressions can use prev.<field> uniformly.
type PrevEnv struct {
	MACD  float64 `expr:"macd"`
	MACDS float64 `expr:"macd_signal"`
	MACDH float64 `expr:"macd_hist"`
	KDJK  float64 `expr:"kdj_k"`
	KDJD  float64 `expr:"kdj_d"`
	KDJJ  float64 `expr:"kdj_j"`

	BOLLUB float64 `expr:"boll_upper"`
	BOLL   float64 `expr:"boll_mid"`
	BOLLLB float64 `expr:"boll_lower"`

	TRIX      float64 `expr:"trix"`
	TRIX20SMA float64 `expr:"trix_20_sma"`
	TEMA      float64 `expr:"tema"`
	CR        float64 `expr:"cr"`
	CRMA1     float64 `expr:"cr_ma1"`
	CRMA2     float64 `expr:"cr_ma2"`
	CRMA3     float64 `expr:"cr_ma3"`

	RSI   float64 `expr:"rsi"`
	RSI6  float64 `expr:"rsi6"`
	RSI12 float64 `expr:"rsi12"`
	RSI24 float64 `expr:"rsi24"`
	VR    float64 `expr:"vr"`
	VR6   float64 `expr:"vr_6_sma"`
	ROC   float64 `expr:"roc"`
	ROCMA float64 `expr:"rocma"`
	ROCEMA float64 `expr:"rocema"`

	PDI  float64 `expr:"dmi_pdi"`
	MDI  float64 `expr:"dmi_mdi"`
	DX   float64 `expr:"dmi_dx"`
	ADX  float64 `expr:"dmi_adx"`
	ADXR float64 `expr:"dmi_adxr"`

	WR6  float64 `expr:"wr6"`
	WR10 float64 `expr:"wr10"`
	WR14 float64 `expr:"wr14"`
	CCI  float64 `expr:"cci"`
	CCI84 float64 `expr:"cci84"`

	TR    float64 `expr:"tr"`
	ATR   float64 `expr:"atr"`
	DMA   float64 `expr:"dma"`
	DMA10 float64 `expr:"dma_10_sma"`
	OBV   float64 `expr:"obv"`
	SAR   float64 `expr:"sar"`
	PSY   float64 `expr:"psy"`
	PSYMA float64 `expr:"psyma"`
	BR    float64 `expr:"br"`
	AR    float64 `expr:"ar"`
	EMV   float64 `expr:"emv"`
	EMVA  float64 `expr:"emva"`
	BIAS  float64 `expr:"bias"`
	BIAS12 float64 `expr:"bias12"`
	BIAS24 float64 `expr:"bias24"`

	MFI    float64 `expr:"mfi"`
	MFISMA float64 `expr:"mfisma"`
	VWMA   float64 `expr:"vwma"`
	MVWMA  float64 `expr:"mvwma"`
	PPO    float64 `expr:"ppo"`
	PPOS   float64 `expr:"ppo_signal"`
	PPOH   float64 `expr:"ppo_hist"`
	WT1    float64 `expr:"wt1"`
	WT2    float64 `expr:"wt2"`

	SupertrendUB float64 `expr:"supertrend_ub"`
	Supertrend   float64 `expr:"supertrend"`
	SupertrendLB float64 `expr:"supertrend_lb"`

	DPO   float64 `expr:"dpo"`
	MADPO float64 `expr:"madpo"`
	VHF   float64 `expr:"vhf"`
	RVI   float64 `expr:"rvi"`
	RVIS  float64 `expr:"rvis"`
	FI    float64 `expr:"fi"`
	Force2 float64 `expr:"force_2"`
	Force13 float64 `expr:"force_13"`

	ENEUE float64 `expr:"ene_ue"`
	ENE   float64 `expr:"ene"`
	ENELE float64 `expr:"ene_le"`

	VOL5  float64 `expr:"vol5"`
	VOL10 float64 `expr:"vol10"`
	MA5   float64 `expr:"ma5"`
	MA10  float64 `expr:"ma10"`
	MA20  float64 `expr:"ma20"`
	MA30  float64 `expr:"ma30"`
	MA60  float64 `expr:"ma60"`
	MA200 float64 `expr:"ma200"`

	EXPMA12  float64 `expr:"expma12"`
	EXPMA50  float64 `expr:"expma50"`
	OBVMA    float64 `expr:"obv_ma"`
	BBI      float64 `expr:"bbi"`
	StochRSIK float64 `expr:"stochrsi_k"`
	StochRSID float64 `expr:"stochrsi_d"`

	// Kline fields
	Open         float64 `expr:"open"`
	High         float64 `expr:"high"`
	Low          float64 `expr:"low"`
	Close        float64 `expr:"close"`
	Volume       float64 `expr:"volume"`
	Turnover     float64 `expr:"turnover"`
	ChangePct    float64 `expr:"change_pct"`
	Amplitude    float64 `expr:"amplitude"`
	ChangeAmt    float64 `expr:"change_amt"`
	TurnoverRate float64 `expr:"turnover_rate"`
}

// ScreenEnv is the expression evaluation environment: current day values are
// flat fields, previous day values are under prev., and cross_up/cross_down
// are provided as closures carrying HasPrev state.
type ScreenEnv struct {
	PrevEnv // embed current-day fields (same names as prev)

	BuyScore  int    `expr:"buy_score"`
	SellScore int    `expr:"sell_score"`
	Advice    string `expr:"advice"`
	Date      string `expr:"date"`

	Prev    *PrevEnv `expr:"prev"`
	HasPrev bool     `expr:"has_prev"`

	CrossUp   func(aCur, aPrev, bCur, bPrev float64) bool `expr:"cross_up"`
	CrossDown func(aCur, aPrev, bCur, bPrev float64) bool `expr:"cross_down"`
}

// BuildEnv constructs a ScreenEnv from current/previous indicator rows and the
// current kline row. NaN/Inf values are converted to 0.
func BuildEnv(cur *db.IndicatorRow, prev *db.IndicatorRow, kline *db.KlineRow) *ScreenEnv {
	e := &ScreenEnv{
		Prev:    nil,
		HasPrev: false,
	}
	if cur != nil {
		indToPrevEnv(&e.PrevEnv, cur)
		e.BuyScore = cur.BuyScore
		e.SellScore = cur.SellScore
		e.Advice = cur.Advice
		e.Date = cur.Date
	}
	if kline != nil {
		e.PrevEnv.Open = kline.Open
		e.PrevEnv.High = kline.High
		e.PrevEnv.Low = kline.Low
		e.PrevEnv.Close = kline.Close
		e.PrevEnv.Volume = kline.Volume
		e.PrevEnv.Turnover = kline.Turnover
		e.PrevEnv.ChangePct = kline.ChangePct
		e.PrevEnv.Amplitude = kline.Amplitude
		e.PrevEnv.ChangeAmt = kline.ChangeAmt
		e.PrevEnv.TurnoverRate = kline.TurnoverRate
		if e.Date == "" {
			e.Date = kline.Date
		}
	}
	if prev != nil {
		pe := &PrevEnv{}
		indToPrevEnv(pe, prev)
		e.Prev = pe
		e.HasPrev = true
	} else {
		e.Prev = &PrevEnv{}
	}
	e.CrossUp = e.makeCross(true)
	e.CrossDown = e.makeCross(false)
	return e
}

func (e *ScreenEnv) makeCross(up bool) func(aCur, aPrev, bCur, bPrev float64) bool {
	return func(aCur, aPrev, bCur, bPrev float64) bool {
		if !e.HasPrev {
			return false
		}
		if up {
			return aPrev <= bPrev && aCur > bCur
		}
		return aPrev >= bPrev && aCur < bCur
	}
}

func indToPrevEnv(dst *PrevEnv, r *db.IndicatorRow) {
	dst.MACD = finite(r.MACD)
	dst.MACDS = finite(r.MACDS)
	dst.MACDH = finite(r.MACDH)
	dst.KDJK = finite(r.KDJK)
	dst.KDJD = finite(r.KDJD)
	dst.KDJJ = finite(r.KDJJ)

	dst.BOLLUB = finite(r.BOLLUB)
	dst.BOLL = finite(r.BOLL)
	dst.BOLLLB = finite(r.BOLLLB)

	dst.TRIX = finite(r.TRIX)
	dst.TRIX20SMA = finite(r.TRIX20SMA)
	dst.TEMA = finite(r.TEMA)
	dst.CR = finite(r.CR)
	dst.CRMA1 = finite(r.CRMA1)
	dst.CRMA2 = finite(r.CRMA2)
	dst.CRMA3 = finite(r.CRMA3)

	dst.RSI = finite(r.RSI)
	dst.RSI6 = finite(r.RSI6)
	dst.RSI12 = finite(r.RSI12)
	dst.RSI24 = finite(r.RSI24)
	dst.VR = finite(r.VR)
	dst.VR6 = finite(r.VR6SMA)
	dst.ROC = finite(r.ROC)
	dst.ROCMA = finite(r.ROCMA)
	dst.ROCEMA = finite(r.ROCEMA)

	dst.PDI = finite(r.PDI)
	dst.MDI = finite(r.MDI)
	dst.DX = finite(r.DX)
	dst.ADX = finite(r.ADX)
	dst.ADXR = finite(r.ADXR)

	dst.WR6 = finite(r.WR6)
	dst.WR10 = finite(r.WR10)
	dst.WR14 = finite(r.WR14)
	dst.CCI = finite(r.CCI)
	dst.CCI84 = finite(r.CCI84)

	dst.TR = finite(r.TR)
	dst.ATR = finite(r.ATR)
	dst.DMA = finite(r.DMA)
	dst.DMA10 = finite(r.DMA10SMA)
	dst.OBV = finite(r.OBV)
	dst.SAR = finite(r.SAR)
	dst.PSY = finite(r.PSY)
	dst.PSYMA = finite(r.PSYMA)
	dst.BR = finite(r.BR)
	dst.AR = finite(r.AR)
	dst.EMV = finite(r.EMV)
	dst.EMVA = finite(r.EMVA)
	dst.BIAS = finite(r.BIAS)
	dst.BIAS12 = finite(r.BIAS12)
	dst.BIAS24 = finite(r.BIAS24)

	dst.MFI = finite(r.MFI)
	dst.MFISMA = finite(r.MFISMA)
	dst.VWMA = finite(r.VWMA)
	dst.MVWMA = finite(r.MVWMA)
	dst.PPO = finite(r.PPO)
	dst.PPOS = finite(r.PPOS)
	dst.PPOH = finite(r.PPOH)
	dst.WT1 = finite(r.WT1)
	dst.WT2 = finite(r.WT2)

	dst.SupertrendUB = finite(r.SupertrendUB)
	dst.Supertrend = finite(r.Supertrend)
	dst.SupertrendLB = finite(r.SupertrendLB)

	dst.DPO = finite(r.DPO)
	dst.MADPO = finite(r.MADPO)
	dst.VHF = finite(r.VHF)
	dst.RVI = finite(r.RVI)
	dst.RVIS = finite(r.RVIS)
	dst.FI = finite(r.FI)
	dst.Force2 = finite(r.Force2)
	dst.Force13 = finite(r.Force13)

	dst.ENEUE = finite(r.ENEUE)
	dst.ENE = finite(r.ENE)
	dst.ENELE = finite(r.ENELE)

	dst.VOL5 = finite(r.VOL5)
	dst.VOL10 = finite(r.VOL10)
	dst.MA5 = finite(r.MA5)
	dst.MA10 = finite(r.MA10)
	dst.MA20 = finite(r.MA20)
	dst.MA30 = finite(r.MA30)
	dst.MA60 = finite(r.MA60)
	dst.MA200 = finite(r.MA200)

	dst.EXPMA12 = finite(r.EXPMA12)
	dst.EXPMA50 = finite(r.EXPMA50)
	dst.OBVMA = finite(r.OBVMA)
	dst.BBI = finite(r.BBI)
	dst.StochRSIK = finite(r.StochRSIK)
	dst.StochRSID = finite(r.StochRSID)
}

func finite(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// Engine compiles and caches expression programs.
type Engine struct {
	cache map[string]*vm.Program
	mu    sync.RWMutex
}

// NewEngine creates an engine with an empty compile cache.
func NewEngine() *Engine {
	return &Engine{cache: make(map[string]*vm.Program)}
}

// Compile parses/type-checks an expression and returns a cached program.
func (e *Engine) Compile(exprStr string) (*vm.Program, error) {
	e.mu.RLock()
	p, ok := e.cache[exprStr]
	e.mu.RUnlock()
	if ok {
		return p, nil
	}

	program, err := compile(exprStr)
	if err != nil {
		return nil, err
	}

	e.mu.Lock()
	e.cache[exprStr] = program
	e.mu.Unlock()
	return program, nil
}

// Eval runs a compiled program against an env, returning the bool result.
func (e *Engine) Eval(program *vm.Program, env *ScreenEnv) (bool, error) {
	out, err := run(program, env)
	if err != nil {
		return false, err
	}
	b, ok := out.(bool)
	if !ok {
		return false, fmt.Errorf("expression result is %T, expected bool", out)
	}
	return b, nil
}
