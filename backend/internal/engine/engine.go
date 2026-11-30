package engine

import (
	"fmt"
	"math"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/parser"
	"github.com/expr-lang/expr/vm"
)

var allowedFormulaFunctions = map[string]struct{}{
	"abs":    {},
	"ceil":   {},
	"clamp":  {},
	"floor":  {},
	"lookup": {},
	"max":    {},
	"min":    {},
	"round":  {},
}

type functionVisitor struct {
	err error
}

func (v *functionVisitor) Visit(node *ast.Node) {
	if v.err != nil {
		return
	}
	switch n := (*node).(type) {
	case *ast.BuiltinNode:
		if _, ok := allowedFormulaFunctions[n.Name]; !ok {
			v.err = fmt.Errorf("%w: %s", ErrFunctionNotAllowed, n.Name)
		}
	case *ast.CallNode:
		if callee, ok := n.Callee.(*ast.IdentifierNode); ok {
			if _, allowed := allowedFormulaFunctions[callee.Value]; !allowed {
				v.err = fmt.Errorf("%w: %s", ErrFunctionNotAllowed, callee.Value)
			}
			return
		}
		v.err = fmt.Errorf("%w: method or computed call", ErrFunctionNotAllowed)
	}
}

type FormulaEngine struct {
	compileOptions []expr.Option
}

func NewFormulaEngine() *FormulaEngine {
	return &FormulaEngine{
		compileOptions: []expr.Option{
			expr.DisableAllBuiltins(),
			expr.Function("abs", absFunc),
			expr.Function("ceil", ceilFunc),
			expr.Function("clamp", clampFunc),
			expr.Function("floor", floorFunc),
			expr.Function("lookup", lookupFunc),
			expr.Function("max", maxFunc),
			expr.Function("min", minFunc),
			expr.Function("round", roundFunc),
		},
	}
}

func (fe *FormulaEngine) Compile(formula string, mockEnv map[string]any) (*vm.Program, error) {
	if formula == "" {
		return nil, nil
	}

	if tree, err := parser.Parse(formula); err == nil {
		visitor := &functionVisitor{}
		ast.Walk(&tree.Node, visitor)
		if visitor.err != nil {
			return nil, visitor.err
		}
	}

	options := append([]expr.Option{}, fe.compileOptions...)
	options = append(options, expr.Env(mockEnv))

	program, err := expr.Compile(formula, options...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCompile, err)
	}
	return program, nil
}

func (fe *FormulaEngine) Evaluate(program *vm.Program, env map[string]any) (any, error) {
	if program == nil {
		return nil, ErrNilProgram
	}

	result, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrEvaluate, err)
	}

	switch n := result.(type) {
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("%w: %v", ErrNonFiniteResult, n)
		}
	case float32:
		if math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
			return nil, fmt.Errorf("%w: %v", ErrNonFiniteResult, n)
		}
	}

	return result, nil
}

func coerceFloat64(v any) (float64, error) {
	switch n := v.(type) {
	case float64:
		return n, nil
	case float32:
		return float64(n), nil
	case int:
		return float64(n), nil
	case int8:
		return float64(n), nil
	case int16:
		return float64(n), nil
	case int32:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case uint:
		return float64(n), nil
	case uint8:
		return float64(n), nil
	case uint16:
		return float64(n), nil
	case uint32:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	default:
		return 0, fmt.Errorf("%w: expected a numeric type, got %T", ErrInvalidFloat, v)
	}
}

func floorFunc(params ...any) (any, error) {
	return unaryNumeric("floor", math.Floor, params)
}

func ceilFunc(params ...any) (any, error) {
	return unaryNumeric("ceil", math.Ceil, params)
}

func roundFunc(params ...any) (any, error) {
	return unaryNumeric("round", math.Round, params)
}

func absFunc(params ...any) (any, error) {
	return unaryNumeric("abs", math.Abs, params)
}

func unaryNumeric(name string, apply func(float64) float64, params []any) (any, error) {
	if len(params) != 1 {
		return nil, fmt.Errorf("%w: %s expects exactly 1 argument", ErrInvalidFloat, name)
	}

	v, err := coerceFloat64(params[0])
	if err != nil {
		return nil, err
	}
	return apply(v), nil
}

func clampFunc(params ...any) (any, error) {
	if len(params) != 3 {
		return nil, fmt.Errorf("%w: clamp expects exactly 3 arguments", ErrInvalidFloat)
	}

	value, err := coerceFloat64(params[0])
	if err != nil {
		return nil, fmt.Errorf("%w: clamp value must be numeric", ErrInvalidFloat)
	}
	lower, err := coerceFloat64(params[1])
	if err != nil {
		return nil, fmt.Errorf("%w: clamp lower bound must be numeric", ErrInvalidFloat)
	}
	upper, err := coerceFloat64(params[2])
	if err != nil {
		return nil, fmt.Errorf("%w: clamp upper bound must be numeric", ErrInvalidFloat)
	}
	if lower > upper {
		return nil, fmt.Errorf("%w: lower bound %v is greater than upper bound %v", ErrInvalidClampRange, lower, upper)
	}
	return math.Min(math.Max(value, lower), upper), nil
}

func maxFunc(params ...any) (any, error) {
	return numericPair("max", math.Max, params)
}

func minFunc(params ...any) (any, error) {
	return numericPair("min", math.Min, params)
}

func numericPair(name string, combine func(float64, float64) float64, params []any) (any, error) {
	if len(params) != 2 {
		return nil, fmt.Errorf("%w: %s expects exactly 2 arguments", ErrInvalidFloat, name)
	}

	a, err := coerceFloat64(params[0])
	if err != nil {
		return nil, fmt.Errorf("%w: first argument must be numeric", ErrInvalidFloat)
	}

	b, err := coerceFloat64(params[1])
	if err != nil {
		return nil, fmt.Errorf("%w: second argument must be numeric", ErrInvalidFloat)
	}

	return combine(a, b), nil
}

func lookupFunc(params ...any) (any, error) {
	if len(params) < 3 || len(params)%2 == 0 {
		return nil, fmt.Errorf("%w: lookup expects an input and at least one key/value pair", ErrInvalidLookupArity)
	}

	x, err := coerceFloat64(params[0])
	if err != nil {
		return nil, fmt.Errorf("%w: input must be numeric", ErrInvalidFloat)
	}

	result := 0.0
	previousKey := 0.0
	for i := range (len(params) - 1) / 2 {
		key, err := coerceFloat64(params[1+2*i])
		if err != nil {
			return nil, fmt.Errorf("%w: key %d must be numeric", ErrInvalidFloat, i+1)
		}

		value, err := coerceFloat64(params[2+2*i])
		if err != nil {
			return nil, fmt.Errorf("%w: value %d must be numeric", ErrInvalidFloat, i+1)
		}

		if i > 0 && key <= previousKey {
			return nil, fmt.Errorf("%w: key %d is not greater than key %d", ErrInvalidLookupKeyOrder, i+1, i)
		}

		if i == 0 || key <= x {
			result = value
		}
		previousKey = key
	}

	return result, nil
}
