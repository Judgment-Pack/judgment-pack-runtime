package evaluation

import (
	"strings"
	"testing"

	"github.com/Judgment-Pack/judgment-pack-runtime/internal/artifacts"
)

// The 0.6.0 evaluation corpus is 0.5.0's rows with the selector moved (release
// v0.6.0): 103 rows, every one passing, under its own suiteVersion.
func TestCore060EvaluationCorpusRuns(t *testing.T) {
	engine := newTestEngine(t)
	output, failure := engine.RunCorpus(artifacts.Core060Version, "experimental evaluate-corpus")
	if failure != nil {
		t.Fatal(failure)
	}
	if output.Status != "passed" || output.SuiteVersion != "0.6.0" || output.SpecVersion != "0.6.0" || output.CorpusStatus != "draft" {
		t.Fatalf("status %q suite %q spec %q corpus %q", output.Status, output.SuiteVersion, output.SpecVersion, output.CorpusStatus)
	}
	if output.Summary.Total != 103 || output.Summary.Passed != 103 || output.Summary.Mismatched != 0 {
		t.Fatalf("summary %+v", output.Summary)
	}
}

// A 0.5.0 pack whose selector alone is changed to 0.6.0 keeps every
// disposition and its trace: evaluation reads the pack as its evaluation form
// under either selector (Core §8.5, §11).
func TestCore060PackEvaluatesAsItsCore050Twin(t *testing.T) {
	engine := newTestEngine(t)
	pack050 := core050PackText("")
	pack060 := strings.Replace(pack050, `"specVersion":"0.5.0"`, `"specVersion":"0.6.0"`, 1)
	if pack050 == pack060 {
		t.Fatal("the fixture's selector was not moved")
	}
	for _, facts := range core050Facts {
		want, wantFailure := engine.EvaluateWith([]byte(pack050), []byte(facts), nil, Options{SpecVersion: artifacts.Core050Version})
		got, gotFailure := engine.EvaluateWith([]byte(pack060), []byte(facts), nil, Options{SpecVersion: artifacts.Core060Version})
		if wantFailure != nil || gotFailure != nil {
			t.Fatalf("facts %s: refusals %+v and %+v", facts, wantFailure, gotFailure)
		}
		if got.EvaluatorSpecVersion != "0.6.0" || want.EvaluatorSpecVersion != "0.5.0" {
			t.Errorf("contracts %q and %q", got.EvaluatorSpecVersion, want.EvaluatorSpecVersion)
		}
		if got.Disposition.OutcomeID != want.Disposition.OutcomeID || got.Disposition.Kind != want.Disposition.Kind {
			t.Errorf("facts %s: %+v under 0.6.0, %+v under 0.5.0", facts, got.Disposition, want.Disposition)
		}
	}
}
