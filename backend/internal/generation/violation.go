package generation

import "fmt"

type Violation struct {
	Field  string
	Reason string
}

func newViolation(field, reason string) Violation {
	return Violation{Field: field, Reason: reason}
}

func (v Violation) String() string {
	return fmt.Sprintf("%s %s", v.Field, v.Reason)
}

func violationMessages(violations []Violation) []string {
	if len(violations) == 0 {
		return nil
	}
	out := make([]string, 0, len(violations))
	for _, violation := range violations {
		out = append(out, violation.String())
	}
	return out
}
