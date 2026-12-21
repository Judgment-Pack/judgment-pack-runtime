package conformance

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Judgment-Pack/judgment-pack-runtime/internal/artifacts"
	"github.com/Judgment-Pack/judgment-pack-runtime/internal/validation"
)

// The 0.6.0 corpus is 0.5.0's cases with the selector moved (release v0.6.0),
// so it runs as the 0.5.0 corpus does: 369 conformance cases and 5 advisory
// cases, the 18 written for the extended profile reported skipped, and every
// other case passing, under strict too but for core050StrictFindings.
func TestCore060DocumentCasesPassUnderTheBaseReader(t *testing.T) {
	engine, err := validation.NewEngine()
	if err != nil {
		t.Fatal(err)
	}
	for _, strict := range []bool{false, true} {
		t.Run(fmt.Sprintf("strict=%v", strict), func(t *testing.T) {
			output, failure := NewRunner(engine).RunWithOptions("", artifacts.Core060Version, strict)
			if failure != nil {
				t.Fatalf("0.6.0 run refused: %+v", failure)
			}
			if output.SuiteVersion != "0.6.0" || output.SpecVersion != "0.6.0" {
				t.Fatalf("suite=%q spec=%q", output.SuiteVersion, output.SpecVersion)
			}
			want := map[string]bool{}
			if strict {
				want = core050StrictFindings
			}
			if output.Summary.Total != 374 || output.Summary.Skipped != 18 || output.Summary.Mismatched != len(want) || output.Summary.Passed != 374-18-len(want) {
				t.Fatalf("summary %+v", output.Summary)
			}
			for _, item := range output.Cases {
				if item.Status == "mismatch" && !want[item.ID] {
					t.Errorf("%s mismatched", item.ID)
				}
			}
		})
	}
}

// Every 0.6.0 case is a 0.5.0 case of the same id and expectation, and its
// fixture is 0.5.0's but for the selector: the claim of release v0.6.0 that
// the vendored bundle is held to.
func TestCore060CasesAreCore050CasesWithTheSelectorMoved(t *testing.T) {
	older, newer := artifacts.Core050Version, artifacts.Core060Version
	oldSet, err := artifacts.Load(older)
	if err != nil {
		t.Fatal(err)
	}
	newSet, err := artifacts.Load(newer)
	if err != nil {
		t.Fatal(err)
	}
	read := func(set *artifacts.Set) Manifest {
		data, err := set.Manifest()
		if err != nil {
			t.Fatal(err)
		}
		var manifest Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			t.Fatal(err)
		}
		return manifest
	}
	before, after := read(oldSet), read(newSet)
	if len(before.Cases) != len(after.Cases) {
		t.Fatalf("%d cases under 0.5.0, %d under 0.6.0", len(before.Cases), len(after.Cases))
	}
	for index, item := range after.Cases {
		prior := before.Cases[index]
		if item.ID != prior.ID || item.Path != prior.Path || item.ExpectedResult != prior.ExpectedResult {
			t.Fatalf("case %d: %+v and %+v", index, item, prior)
		}
		oldFixture, err := oldSet.Case(prior.Path)
		if err != nil {
			t.Fatal(err)
		}
		newFixture, err := newSet.Case(item.Path)
		if err != nil {
			t.Fatal(err)
		}
		moved := bytes.ReplaceAll(oldFixture, []byte(`"specVersion": "0.5.0"`), []byte(`"specVersion": "0.6.0"`))
		moved = bytes.ReplaceAll(moved, []byte(`"specVersion":"0.5.0"`), []byte(`"specVersion":"0.6.0"`))
		if !bytes.Equal(moved, newFixture) {
			t.Errorf("%s: the 0.6.0 fixture is not 0.5.0's with the selector moved", item.ID)
		}
	}
}
