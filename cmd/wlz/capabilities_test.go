package main

import (
	"slices"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/terminal"
)

func TestCapabilitiesJSONPrintsTheInputsCompactly(t *testing.T) {
	w := newWorkspace(t)
	got := w.run("capabilities", "--json")
	if got.status != 0 || got.stdout != `{"inputs":["date","force"]}`+"\n" || got.stderr != "" {
		t.Errorf("capabilities --json = %+v", got)
	}
	assertResult(t, w.run("capabilities"), 0, "inputs: date, force\n")
}

func TestCapabilitiesJSONIsIndentedOnATerminalAndColouredWithoutNoColor(t *testing.T) {
	w := newWorkspace(t)
	w.terminal = true
	assertResult(t, w.run("capabilities", "--json"), 0, "{\n  \"inputs\": [\n    \"date\",\n    \"force\"\n  ]\n}\n")

	w.painter = terminal.ActivePainter()
	key := painted(`"inputs"`, terminal.Cyan) + ":"
	assertResult(t, w.run("capabilities", "--json"), 0, "{\n  "+key+" [\n    \"date\",\n    \"force\"\n  ]\n}\n")
}

func TestNextAndBatchTakeEachInputThatCapabilitiesNames(t *testing.T) {
	options := map[string][]string{
		"date":  {"--date", "2026-01-02"},
		"force": {"--force"},
	}
	for _, input := range takenInputs {
		option, known := options[input]
		if !known {
			t.Fatalf("the test knows no option for the input %q", input)
		}
		w := onBaseline(t)
		w.mustRun("new", "-k", "Added", "-b", "* Feature")
		w.mustRun(slices.Concat([]string{"next"}, option, []string{"--json"})...)
		w.mustRun(slices.Concat([]string{"batch"}, option, []string{"--dry-run", "--json"})...)
	}
}

func TestNextAndBatchTakeTheInputsInAnyOrder(t *testing.T) {
	w := withTwoChanges(t)
	_, plan := w.planned("patch", "--date", "2026-01-02", "--force")
	if _, reordered := w.planned("--force", "patch", "--date", "2026-01-02"); reordered != plan {
		t.Errorf("next --json --force patch --date = %q, want %q", reordered, plan)
	}
	batch := w.mustRun("batch", "--json", "--force", "--dry-run", "--date", "2026-01-02", "patch")
	if batch.stdout != plan {
		t.Errorf("batch with the inputs in another order = %q, want %q", batch.stdout, plan)
	}
}
