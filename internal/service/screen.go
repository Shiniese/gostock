package service

import (
	"fmt"

	"github.com/Shiniese/GoStock/internal/db"
	sexpr "github.com/Shiniese/GoStock/internal/service/expr"
	"github.com/expr-lang/expr/vm"
)

// Candidate is one stock's screening snapshot: full current/previous indicator
// rows plus the latest kline row.
type Candidate struct {
	Code  string
	Date  string
	Cur   *db.IndicatorRow
	Prev  *db.IndicatorRow
	Kline *db.KlineRow
}

// ScreenByExpr filters candidates by evaluating the compiled expression for
// each candidate. Candidates without a previous day (insufficient history) are
// skipped.
func ScreenByExpr(candidates []Candidate, program *vm.Program, engine *sexpr.Engine) ([]Candidate, error) {
	result := make([]Candidate, 0, len(candidates))
	for i := range candidates {
		c := &candidates[i]
		env := sexpr.BuildEnv(c.Cur, c.Prev, c.Kline)
		ok, err := engine.Eval(program, env)
		if err != nil {
			return nil, fmt.Errorf("evaluate for %s: %w", c.Code, err)
		}
		if ok {
			result = append(result, *c)
		}
	}
	return result, nil
}
