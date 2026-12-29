package template

import (
	"testing"

	"legnaris/backend/internal/engine"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDAG_CalculateSave_FieldTypes(t *testing.T) {
	fields := FieldGroup{
		"inspired": {Schema: &FieldSchema{Type: fieldTypeBool, IsEditable: true}},
		"inventory": {Children: FieldGroup{
			"items": {List: &ListSchema{Label: "Items", Columns: []string{"name"}, Capacity: 2, Shape: recordShape()}},
		}},
	}
	dag, err := BuildDAG("field_types_test_v1", fields, engine.NewFormulaEngine())
	require.NoError(t, err)
	const record = "inventory.items.r0123456789abcdef0123456789abcdef."

	tests := []struct {
		name      string
		key       string
		value     any
		wantError bool
	}{
		{name: "Error: a text in a record number field is rejected", key: record + "quantity", value: "3", wantError: true},
		{name: "Error: a boolean in a record number field is rejected", key: record + "quantity", value: true, wantError: true},
		{name: "Error: a number in a record text field is rejected", key: record + "name", value: 3, wantError: true},
		{name: "Error: a number in a bool field is rejected", key: "inspired", value: 1, wantError: true},
		{name: "Error: a text in a bool field is rejected", key: "inspired", value: "true", wantError: true},
		{name: "Happy path: a number in a record number field", key: record + "quantity", value: 3.0},
		{name: "Happy path: a text in a record text field", key: record + "name", value: "rope"},
		{name: "Happy path: a boolean in a bool field", key: "inspired", value: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := dag.CalculateSave(map[string]any{}, map[string]any{tc.key: tc.value})

			if !tc.wantError {
				require.NoError(t, err)
				return
			}
			var typeErr *FieldTypeError
			require.ErrorAs(t, err, &typeErr)
			assert.Equal(t, tc.key, typeErr.Key)
		})
	}
}
