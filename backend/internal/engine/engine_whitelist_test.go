package engine

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAllowedFormulaFunctions(t *testing.T) {
	assert.Equal(t,
		[]string{"abs", "ceil", "clamp", "floor", "lookup", "max", "min", "round"},
		slices.Sorted(maps.Keys(allowedFormulaFunctions)),
	)
}

func TestCompileWhitelist(t *testing.T) {
	eng := NewFormulaEngine()

	allowed := []string{
		"abs(-1)",
		"ceil(1.2)",
		"clamp(1, 0, 2)",
		"floor(1.2)",
		"lookup(1, 0, 10, 2, 20)",
		"max(1, 2)",
		"min(1, 2)",
		"round(1.2)",
	}

	for _, formula := range allowed {
		t.Run("Happy path: "+formula, func(t *testing.T) {
			_, err := eng.Compile(formula, map[string]any{})
			require.NoError(t, err)
		})
	}

	rejected := []string{
		"now()",
		"len([1, 2])",
		"upper(\"text\")",
		"get([1, 2], 0)",
		"toJSON(1)",
		"fromJSON(\"{}\")",
		"date(\"2026-01-01\")",
		"duration(\"1h\")",
		"mean([1, 2])",
		"first([1, 2])",
		"sort([2, 1])",
		"sin(0)",
		"pow(2, 3)",
		"sqrt(4)",
		"random()",
		"rand()",
	}

	for _, formula := range rejected {
		t.Run("Error: "+formula, func(t *testing.T) {
			_, err := eng.Compile(formula, map[string]any{})
			require.ErrorIs(t, err, ErrFunctionNotAllowed)
		})
	}

	t.Run("Error: a method call is not allowed", func(t *testing.T) {
		_, err := eng.Compile("'text'.upper()", map[string]any{})
		require.ErrorIs(t, err, ErrFunctionNotAllowed)
	})
}

func TestEvaluateRejectsNonFiniteResults(t *testing.T) {
	eng := NewFormulaEngine()

	tests := []struct {
		name    string
		formula string
		env     map[string]any
	}{
		{
			name:    "Error: infinite result is refused",
			formula: "1.0 / zero",
			env:     map[string]any{"zero": 0.0},
		},
		{
			name:    "Error: NaN result is refused",
			formula: "zero / zero",
			env:     map[string]any{"zero": 0.0},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			program, err := eng.Compile(tc.formula, tc.env)
			require.NoError(t, err)

			result, err := eng.Evaluate(program, tc.env)
			require.ErrorIs(t, err, ErrNonFiniteResult)
			assert.Nil(t, result)
		})
	}
}

func TestWhitelistedFunctions(t *testing.T) {
	eng := NewFormulaEngine()

	tests := []struct {
		name       string
		formula    string
		env        map[string]any
		expected   any
		wantErr    error
		errMessage string
	}{
		{
			name:     "Happy path: abs returns the magnitude",
			formula:  "abs(-3.5)",
			expected: 3.5,
		},
		{
			name:     "Happy path: ceil rounds up",
			formula:  "ceil(1.2)",
			expected: 2.0,
		},
		{
			name:     "Happy path: floor rounds down",
			formula:  "floor(1.8)",
			expected: 1.0,
		},
		{
			name:     "Happy path: round rounds half away from zero",
			formula:  "round(1.5)",
			expected: 2.0,
		},
		{
			name:     "Happy path: min returns the smaller value",
			formula:  "min(4, 2)",
			expected: 2.0,
		},
		{
			name:     "Happy path: max returns the larger value",
			formula:  "max(4, 2)",
			expected: 4.0,
		},
		{
			name:     "Happy path: lookup returns the greatest key at or below the input",
			formula:  "lookup(1.5, 0, 10, 2, 20)",
			expected: 10.0,
		},
		{
			name:     "Happy path: clamp keeps a value inside the range",
			formula:  "clamp(2, 1, 3)",
			expected: 2.0,
		},
		{
			name:     "Happy path: clamp raises a value below the range",
			formula:  "clamp(-5, 1, 3)",
			expected: 1.0,
		},
		{
			name:     "Happy path: clamp lowers a value above the range",
			formula:  "clamp(9, 1, 3)",
			expected: 3.0,
		},
		{
			name:     "Edge: clamp accepts an int value and float bounds",
			formula:  "clamp(v, 0.5, 10.5)",
			env:      map[string]any{"v": 7},
			expected: 7.0,
		},
		{
			name:       "Error: abs rejects a second argument",
			formula:    "abs(1, 2)",
			wantErr:    ErrInvalidFloat,
			errMessage: "abs expects exactly 1 argument",
		},
		{
			name:       "Error: ceil rejects a string",
			formula:    "ceil(text)",
			env:        map[string]any{"text": "not-a-number"},
			wantErr:    ErrInvalidFloat,
			errMessage: "expected a numeric type",
		},
		{
			name:       "Error: clamp rejects two arguments",
			formula:    "clamp(1, 2)",
			wantErr:    ErrInvalidFloat,
			errMessage: "clamp expects exactly 3 arguments",
		},
		{
			name:       "Error: clamp rejects a reversed range",
			formula:    "clamp(2, 3, 1)",
			wantErr:    ErrInvalidClampRange,
			errMessage: "greater than upper bound",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := tc.env
			if env == nil {
				env = map[string]any{}
			}

			program, err := eng.Compile(tc.formula, env)
			require.NoError(t, err)

			result, err := eng.Evaluate(program, env)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				assert.ErrorContains(t, err, tc.errMessage)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}
