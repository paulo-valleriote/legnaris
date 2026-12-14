package sheet

import "legnaris/backend/internal/sheet/template"

func validateSubmittedRanges(dag *template.DAG, flat map[string]any) error {
	static, records, err := dag.SplitRecordUpdates(flat)
	if err != nil {
		return translateDAGErr(err)
	}
	return checkSubmittedRanges(dag, static, records)
}

func checkSubmittedRanges(dag *template.DAG, static map[string]any, records []template.RecordUpdate) error {
	if err := dag.ValidateNumberRanges(static); err != nil {
		return translateDAGErr(err)
	}
	if err := dag.ValidateRecordNumberRanges(records); err != nil {
		return translateDAGErr(err)
	}
	return nil
}
