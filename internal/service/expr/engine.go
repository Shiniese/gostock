package expr

import (
	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

func compile(exprStr string) (*vm.Program, error) {
	return expr.Compile(exprStr,
		expr.Env(ScreenEnv{}),
		expr.AsBool(),
	)
}

func run(program *vm.Program, env *ScreenEnv) (any, error) {
	return expr.Run(program, env)
}
