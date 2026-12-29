package gate_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/scripts/ci/gate"
)

func TestFailures(t *testing.T) {
	tests := []struct {
		name      string
		needs     string
		skippable string
		want      []string
		wantErr   bool
		wantIs    error
	}{
		{name: "Edge: a skipped suite the diff needs fails", needs: `{"changes":{"result":"success"},"go-race":{"result":"skipped"}}`, skippable: "web-e2e", want: []string{`go-race ended as "skipped"`}},
		{name: "Edge: nothing is skippable when the list is blank", needs: `{"changes":{"result":"skipped"}}`, skippable: "   ", want: []string{`changes ended as "skipped"`}},
		{name: "Edge: a skippable name matches whole words only", needs: `{"go-test":{"result":"skipped"}}`, skippable: "go-test-nodb", want: []string{`go-test ended as "skipped"`}},
		{name: "Edge: being skippable does not excuse a failure", needs: `{"go-race":{"result":"failure"}}`, skippable: "go-race", want: []string{`go-race ended as "failure"`}},
		{name: "Edge: being skippable does not excuse a cancellation", needs: `{"go-race":{"result":"cancelled"}}`, skippable: "go-race", want: []string{`go-race ended as "cancelled"`}},
		{name: "Edge: a job without a result fails", needs: `{"go-race":{}}`, want: []string{`go-race ended as ""`}},
		{name: "Edge: every failure is reported in a stable order", needs: `{"web-e2e":{"result":"failure"},"go-lint":{"result":"failure"}}`, want: []string{`go-lint ended as "failure"`, `web-e2e ended as "failure"`}},
		{name: "Error: an empty input fails", needs: "", wantErr: true},
		{name: "Error: malformed JSON fails", needs: "{", wantErr: true},
		{name: "Error: no jobs at all fails", needs: "{}", wantErr: true, wantIs: gate.ErrNoJobs},
		{name: "Error: a null document fails", needs: "null", wantErr: true, wantIs: gate.ErrNoJobs},
		{name: "Happy path: successes and justified skips pass", needs: `{"changes":{"result":"success","outputs":{"go":"false"}},"go-race":{"result":"skipped"},"web-e2e":{"result":"success"}}`, skippable: "go-lint go-race  "},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gate.Failures(tc.needs, tc.skippable)
			if tc.wantErr {
				require.Error(t, err)
				if tc.wantIs != nil {
					require.ErrorIs(t, err, tc.wantIs)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
