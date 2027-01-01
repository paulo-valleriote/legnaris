package proof_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"legnaris/scripts/ci/proof"
)

func TestVerdict(t *testing.T) {
	tests := []struct {
		name string
		base proof.Outcome
		head proof.Outcome
		want proof.Verdict
	}{
		{"Happy path: red on base and green on branch", proof.Failed, proof.Passed, proof.Proved},
		{"Edge: passes without the change", proof.Passed, proof.Passed, proof.NotProving},
		{"Edge: does not compile on base", proof.NoCompile, proof.Passed, proof.Inconclusive},
		{"Edge: skipped on base", proof.Skipped, proof.Passed, proof.NotVerified},
		{"Edge: did not run on base", proof.NotRun, proof.Passed, proof.NotVerified},
		{"Edge: skipped on branch", proof.Failed, proof.Skipped, proof.NotVerified},
		{"Error: fails on branch", proof.Failed, proof.Failed, proof.Broken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, proof.Result{Base: tc.base, Head: tc.head}.Verdict())
		})
	}
}

func TestChangedTests(t *testing.T) {
	const base = "package a\nfunc TestKept(t *testing.T) {}\nfunc TestEdited(t *testing.T) {}\n"
	tests := []struct {
		name string
		base string
		head string
		want []string
	}{
		{"Happy path: new and edited tests", base, "package a\nfunc TestKept(t *testing.T) {}\nfunc TestEdited(t *testing.T) { t.Fail() }\nfunc TestNew(t *testing.T) {}\n", []string{"TestEdited", "TestNew"}},
		{"Edge: new file", "", "package a\nfunc Test(t *testing.T) {}\nfunc Test_under(t *testing.T) {}\n", []string{"Test", "Test_under"}},
		{"Edge: formatting only", base, "package a\n\nfunc TestKept(t *testing.T) {}\n\nfunc TestEdited(t *testing.T) {}\n", nil},
		{"Edge: not tests", "", "package a\nfunc TestMain(m *testing.M) {}\nfunc Testify(t *testing.T) {}\nfunc (s S) TestMethod(t *testing.T) {}\nfunc TestHelper(t *testing.T, n int) {}\n", nil},
		{"Edge: deleted file", base, "", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before, err := proof.Tests([]byte(tc.base))
			require.NoError(t, err)
			after, err := proof.Tests([]byte(tc.head))
			require.NoError(t, err)

			assert.Equal(t, tc.want, proof.Changed(before, after))
		})
	}
}

func TestUnparsableSource(t *testing.T) {
	_, err := proof.Tests([]byte("package"))

	require.Error(t, err)
}

func TestOutcomes(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   proof.Outcome
	}{
		{"Happy path: passed", `{"Action":"pass","Test":"TestA"}`, proof.Passed},
		{"Edge: skipped", `{"Action":"skip","Test":"TestA"}`, proof.Skipped},
		{"Edge: only a subtest reported", `{"Action":"fail","Test":"TestA/case"}`, proof.NotRun},
		{"Edge: build failure", "{\"Action\":\"build-fail\"}\n{\"Action\":\"fail\",\"FailedBuild\":\"p\"}", proof.NoCompile},
		{"Edge: no output", "", proof.NotRun},
		{"Error: failed, after a line that is not JSON", "go: downloading\n{\"Action\":\"fail\",\"Test\":\"TestA\"}", proof.Failed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, proof.Outcomes([]byte(tc.output), []string{"TestA"})["TestA"])
		})
	}
}

func TestMarkdown(t *testing.T) {
	tests := []struct {
		name      string
		results   []proof.Result
		uncovered []string
		want      []string
	}{
		{"Happy path: table and count", []proof.Result{{Package: "p", Test: "TestA", Base: proof.Failed, Head: proof.Passed}}, nil, []string{"**1 of 1**", "| `TestA` | `p` | failed | passed | proved |"}},
		{"Edge: nothing to run", nil, []string{"web changes."}, []string{"blocks the merge", "no new or changed Go test", "**Not covered:** web changes."}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := proof.Markdown(tc.results, tc.uncovered)

			for _, fragment := range tc.want {
				assert.Contains(t, report, fragment)
			}
		})
	}
}

func TestBlocks(t *testing.T) {
	result := func(base, head proof.Outcome) proof.Result { return proof.Result{Base: base, Head: head} }
	tests := []struct {
		name    string
		results []proof.Result
		want    bool
	}{
		{name: "Edge: no changed test"},
		{name: "Edge: a new symbol is inconclusive", results: []proof.Result{result(proof.NoCompile, proof.Passed)}},
		{name: "Edge: a skipped test is not verified", results: []proof.Result{result(proof.Passed, proof.Skipped)}},
		{name: "Edge: a broken test is for the test suite", results: []proof.Result{result(proof.Passed, proof.Failed)}},
		{name: "Error: one unproven test among proven ones", results: []proof.Result{result(proof.Failed, proof.Passed), result(proof.Passed, proof.Passed)}, want: true},
		{name: "Happy path: every test proves the change", results: []proof.Result{result(proof.Failed, proof.Passed)}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, proof.Blocks(tc.results))
		})
	}
}

func TestWebOutcome(t *testing.T) {
	test := proof.WebTest{Start: 2, End: 4}
	loaded := func(statuses ...string) map[string]proof.WebFile {
		file := proof.WebFile{Loaded: true, Cases: []proof.WebCase{{Line: 9, Status: "failed"}}}
		for _, status := range statuses {
			file.Cases = append(file.Cases, proof.WebCase{Line: 3, Status: status})
		}
		return map[string]proof.WebFile{"f": file}
	}
	tests := []struct {
		name  string
		files map[string]proof.WebFile
		want  proof.Outcome
	}{
		{"Happy path: every row passes", loaded("passed", "passed"), proof.Passed},
		{"Edge: one row of a table fails", loaded("passed", "failed"), proof.Failed},
		{"Edge: a skipped row among passing ones", loaded("skipped", "passed"), proof.Passed},
		{"Edge: only todo rows", loaded("todo"), proof.Skipped},
		{"Edge: no row in the test's lines", loaded(), proof.NotRun},
		{"Edge: no report", nil, proof.NotRun},
		{"Error: the file did not load", map[string]proof.WebFile{"f": {}}, proof.NotLoaded},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, proof.WebOutcome(tc.files, "f", test))
		})
	}
}

func TestWebMarkdownKeepsTheTableShape(t *testing.T) {
	report := proof.WebMarkdown([]proof.Result{{Package: "f", Test: "a|`b`\nc", Base: proof.NotLoaded, Head: proof.Passed}}, nil)

	assert.Contains(t, report, "| `a\\|'b' c` | `f` | did not load | passed | inconclusive |")
}

func TestChangedWeb(t *testing.T) {
	kept, moved, edited := proof.WebTest{ID: "kept"}, proof.WebTest{ID: "moved"}, proof.WebTest{ID: "edited"}

	got := proof.ChangedWeb([]proof.WebTest{kept}, []proof.WebTest{moved}, []proof.WebTest{kept, moved, edited})

	assert.Equal(t, []proof.WebTest{edited}, got)
}
