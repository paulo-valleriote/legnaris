package engine

import "errors"

var (
	ErrNilProgram            = errors.New("compiled program is nil")
	ErrInvalidFloat          = errors.New("invalid float received on function")
	ErrInvalidLookupArity    = errors.New("lookup received an invalid number of arguments")
	ErrInvalidLookupKeyOrder = errors.New("lookup keys must be strictly ascending")
	ErrInvalidClampRange     = errors.New("clamp lower bound is greater than the upper bound")
	ErrFunctionNotAllowed    = errors.New("function is not allowed in formulas")
	ErrNonFiniteResult       = errors.New("formula returned a non-finite number")
	ErrCompile               = errors.New("failed to compile formula")
	ErrEvaluate              = errors.New("failed to evaluate formula")
)
