package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Judgment-Pack/judgment-pack-runtime/internal/result"
)

// Core 0.6.0 carries Core 0.5.0's rules, so a pack of one is admitted by every
// surface that admits the other, and a pack whose selector alone moves from
// 0.5.0 to 0.6.0 gets what it got: the same verdict, the same disposition,
// the same refusal. Anything else a surface reports (the pack's digest, its
// specVersion) is the pack's own bytes.

func withSelector(pack, version string) string {
	return strings.Replace(pack, `"specVersion": "0.2.0-draft"`, `"specVersion": "`+version+`"`, 1)
}

// scrub removes what names the pack's own bytes or selector from an output, so
// that the outputs for two selectors can be compared.
func scrub(output, version string) string {
	output = strings.ReplaceAll(output, version, "SELECTOR")
	var document any
	if json.Unmarshal([]byte(output), &document) != nil {
		return output
	}
	var walk func(any) any
	walk = func(value any) any {
		switch typed := value.(type) {
		case map[string]any:
			for key, member := range typed {
				if strings.Contains(strings.ToLower(key), "digest") || key == "path" || key == "packPath" {
					typed[key] = "-"
					continue
				}
				typed[key] = walk(member)
			}
		case []any:
			for index, member := range typed {
				typed[index] = walk(member)
			}
		}
		return value
	}
	encoded, _ := json.Marshal(walk(document))
	return string(encoded)
}

func TestCore060PackIsAdmittedAsCore050Is(t *testing.T) {
	facts := writeDocument(t, "facts.json", `{"expense":{"amount":"6000"}}`)
	matrix := writeDocument(t, "matrix.json", `{"matrixVersion":"1","cases":[
	  {"id":"small","facts":{"expense":{"amount":"100"}},"expectedDisposition":{"kind":"outcome","outcomeId":"approve","reasons":[],"handoff":{"state":"none"}}},
	  {"id":"large","facts":{"expense":{"amount":"6000"}},"expectedDisposition":{"kind":"outcome","outcomeId":"decline","reasons":[],"handoff":{"state":"none"}}}
	]}`)
	packs := map[string][2]string{}
	for _, version := range []string{"0.5.0", "0.6.0"} {
		packs[version] = [2]string{
			writeDocument(t, "old.json", withSelector(expensePack("5000", "Finance reviewer"), version)),
			writeDocument(t, "new.json", withSelector(expensePack("4000", "Finance lead"), version)),
		}
	}
	commands := map[string]func(old, new string) []string{
		"spec validate": func(old, _ string) []string { return []string{"spec", "validate", old, "--format", "json"} },
		"experimental evaluate": func(old, _ string) []string {
			return []string{"experimental", "evaluate", old, "--facts", facts, "--format", "json"}
		},
		"experimental compare": func(old, new string) []string {
			return []string{"experimental", "compare", old, new, "--inputs", matrix, "--format", "json"}
		},
	}
	for name, args := range commands {
		t.Run(name, func(t *testing.T) {
			outputs := map[string]string{}
			for version, pair := range packs {
				code, stdout, stderr := runTest(t, args(pair[0], pair[1]), "")
				if code != 0 || stderr != "" {
					t.Fatalf("%s: exit %d\nstdout %s\nstderr %s", version, code, stdout, stderr)
				}
				if !strings.Contains(stdout, version) {
					t.Fatalf("%s: the output names no %s: %s", name, version, stdout)
				}
				outputs[version] = scrub(stdout, version)
			}
			if outputs["0.5.0"] != outputs["0.6.0"] {
				t.Errorf("a selector moved from 0.5.0 to 0.6.0 changes the result of %s:\n 0.5.0: %s\n 0.6.0: %s", name, outputs["0.5.0"], outputs["0.6.0"])
			}
		})
	}
}

// A selector Core does not define is refused as it was: 0.6.1 and 0.7.0 are
// not specVersions, whatever release tag carries 0.6.0 unchanged.
func TestUnknownSelectorsAreStillRefused(t *testing.T) {
	facts := writeDocument(t, "facts.json", `{"expense":{"amount":"6000"}}`)
	for _, version := range []string{"0.6.1", "0.7.0", "0.6.0-draft"} {
		pack := writeDocument(t, "pack.json", withSelector(expensePack("5000", "Finance reviewer"), version))
		code, stdout, _ := runTest(t, []string{"spec", "validate", pack, "--format", "json"}, "")
		var report struct {
			Status      string
			Diagnostics []struct{ Code, Message string }
		}
		if err := json.Unmarshal([]byte(stdout), &report); err != nil || code == 0 || report.Status != "unsupported" || len(report.Diagnostics) != 1 || report.Diagnostics[0].Code != "JPS-CAPABILITY-SPEC-VERSION" {
			t.Errorf("%s validate: exit %d %s", version, code, stdout)
		}
		code, stdout, _ = runTest(t, []string{"experimental", "evaluate", pack, "--facts", facts, "--format", "json"}, "")
		if code == 0 || !strings.Contains(stdout, "JPS-CAPABILITY-SPEC-VERSION") {
			t.Errorf("%s evaluate: exit %d %s", version, code, stdout)
		}
	}
}

// A graph refuses a node of Core 0.6.0 as it refuses one of 0.5.0.
func TestGraphRefusesACore060NodeAsItRefusesCore050(t *testing.T) {
	const pack = `{"specVersion":"%s","id":"https://example.com/packs/graph","version":"1.0.0","title":"Graph","decision":{"intent":"Review","question":"Review?"},"outcomes":[{"id":"yes","label":"Yes"},{"id":"no","label":"No"}],"rules":[{"id":"one","description":"One","when":{"op":"literal","value":false},"outcome":"yes","onUnknown":"ignore"}]}`
	for _, version := range []string{"0.5.0", "0.6.0"} {
		configPath := writeProjectFixture(t, `{"configVersion":"1","packs":{"q":{"path":"q.json"}}}`, map[string]string{
			"q.json":     strings.Replace(pack, "%s", version, 1),
			"graph.json": `{"formatVersion":"1","id":"routes","version":"1.0.0","nodes":{"b":{"pack":"q"}},"edges":[],"result":"b"}`,
		})
		graphPath := filepath.Join(filepath.Dir(configPath), "graph.json")
		code, stdout, _ := runTest(t, []string{"experimental", "graph", "validate", graphPath, "--config", configPath, "--format", "json"}, "")
		if code != result.ExitUnsupported || !strings.Contains(stdout, "JPS-SURFACE-SPEC-VERSION-UNSUPPORTED") || !strings.Contains(stdout, `specVersion \"`+version+`\"`) {
			t.Errorf("%s: exit %d %s", version, code, stdout)
		}
	}
}

// registry check-pack reads a pack of Core 0.6.0 as it reads one of 0.5.0.
func TestRegistryCheckPackReadsCore060(t *testing.T) {
	registryPath, kinds := factsInputs(t, "14")
	contractPath := filepath.Join(t.TempDir(), "queue.contract.json")
	if code, _, stderr := runTest(t, []string{"registry", "facts", "--registry", registryPath, "--kinds", kinds, "--kind", "queue", "--environment", "dev", "--contract", contractPath}, ""); code != 0 {
		t.Fatalf("facts: %d %q", code, stderr)
	}
	for _, version := range []string{"0.5.0", "0.6.0"} {
		pack := writeDocument(t, "pack.json", strings.Replace(queuePack, `"specVersion":"0.2.0-draft"`, `"specVersion":"`+version+`"`, 1))
		code, out, stderr := runTest(t, []string{"registry", "check-pack", pack, "--contract", contractPath}, "")
		if code != 0 || stderr != "" || !strings.HasSuffix(out, `"diagnostics":[]}`+"\n") {
			t.Errorf("%s: %d %q %q", version, code, out, stderr)
		}
	}
}
