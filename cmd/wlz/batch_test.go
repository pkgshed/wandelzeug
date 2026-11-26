package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// planned runs "next --json" with the arguments and decodes its release.
func (w *workspace) planned(args ...string) (releaseJSON, string) {
	w.t.Helper()
	got := w.mustRun(append([]string{"next", "--json"}, args...)...)
	var release releaseJSON
	if err := json.Unmarshal([]byte(got.stdout), &release); err != nil {
		w.t.Fatalf("decode %q: %v", got.stdout, err)
	}
	return release, got.stdout
}

// files reads every file of the workspace, by path.
func (w *workspace) files() map[string]string {
	w.t.Helper()
	contents := map[string]string{}
	err := filepath.WalkDir(w.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		contents[path] = string(content)
		return err
	})
	if err != nil {
		w.t.Fatal(err)
	}
	return contents
}

// withTwoChanges sets up a project on the baseline 1.4.2 with two change
// files under fixed names, so two such projects hold the same inputs.
func withTwoChanges(t *testing.T) *workspace {
	t.Helper()
	w := onBaseline(t)
	w.write(".changes/unreleased/001-aaaaa-added-toml.md", "---\nkind: Added\n---\n* Support for TOML config files\n")
	w.write(".changes/unreleased/002-bbbbb-fixed-crash.md", "---\nkind: Fixed\npr: 42\n---\n* A crash on an empty config file\n")
	return w
}

func TestBatchWithThePlanOfNextWritesWhatNextPredicted(t *testing.T) {
	for _, override := range [][]string{nil, {"major"}} {
		w := withTwoChanges(t)
		release, plan := w.planned(override...)
		args := append(append([]string{"batch"}, override...), "--expect-state", release.State, "--expect-version", *release.Version, "--json", "--date", "2026-11-17")
		got := w.run(args...)
		if got.status != 0 || got.stdout != plan || got.stderr != "" {
			t.Errorf("%v = %+v, want the plan %q", args, got, plan)
		}
		if !strings.Contains(w.read("CHANGELOG.md"), "## ["+*release.Version+"] (2026-11-17)") {
			t.Errorf("%v: the changelog lacks %s:\n%s", args, *release.Version, w.read("CHANGELOG.md"))
		}
	}
}

func TestBatchJSONGivesTheDateOfTheWrittenRelease(t *testing.T) {
	w := withTwoChanges(t)
	release, _ := w.planned()
	got := w.mustRun("batch", "--expect-state", release.State, "--json", "--date", "2026-01-02")
	want := `{"version":"1.5.0","tag":"v1.5.0","date":"2026-01-02","bump":"minor","previousVersion":"1.4.2","previousTag":"v1.4.2","state":"` + release.State + `"}` + "\n"
	if got.stdout != want {
		t.Errorf("batch --json = %q, want %q", got.stdout, want)
	}
	if latest := w.mustRun("latest", "--json").stdout; !strings.Contains(latest, `"date":"2026-01-02"`) {
		t.Errorf("latest --json = %q, want the date 2026-01-02", latest)
	}
}

func TestAChangeAddedAfterThePlanFailsWithStatus4AndChangesNothing(t *testing.T) {
	w := withTwoChanges(t)
	release, _ := w.planned()
	w.write(".changes/unreleased/003-ccccc-added-yaml.md", "---\nkind: Added\n---\n* Support for YAML\n")
	before := w.files()

	got := w.run("batch", "--expect-state", release.State, "--json", "--date", "2026-11-17")
	if got.status != 4 || got.stdout != "" || !strings.Contains(got.stderr, "batch: the inputs changed since the plan") || !strings.Contains(got.stderr, `help: plan again with "wlz next --json"`) {
		t.Errorf("batch = %+v", got)
	}
	if after := w.files(); !reflect.DeepEqual(after, before) {
		t.Error("the failed batch changed files")
	}
}

func TestAnUnexpectedVersionFailsWithStatus5AndChangesNothing(t *testing.T) {
	w := withTwoChanges(t)
	before := w.files()
	got := w.run("batch", "--expect-version", "9.9.9", "--date", "2026-11-17")
	if got.status != 5 || got.stdout != "" || !strings.Contains(got.stderr, "batch: the release would be 1.5.0 instead of 9.9.9") {
		t.Errorf("batch = %+v", got)
	}
	if after := w.files(); !reflect.DeepEqual(after, before) {
		t.Error("the failed batch changed files")
	}
}

func TestBatchWithNothingToReleaseFailsWithStatus3(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	assertFails(t, w.run("batch", "--json"), 3, "batch: no unreleased changes in .changes/unreleased")
}

func TestBatchIsByteForByteDeterministic(t *testing.T) {
	// Each workspace changes into its directory, so they run one after the
	// other.
	outputs := make([]string, 2)
	changelogs := make([]string, 2)
	for index := range outputs {
		w := withTwoChanges(t)
		outputs[index] = w.mustRun("batch", "--json", "--date", "2026-11-17").stdout
		changelogs[index] = w.read("CHANGELOG.md")
	}
	if outputs[0] != outputs[1] || changelogs[0] != changelogs[1] {
		t.Errorf("two batches of the same inputs differ:\n%s\n%s\n---\n%s\n---\n%s", outputs[0], outputs[1], changelogs[0], changelogs[1])
	}
}

func TestBatchChecksTheStateBeforeNothingToRelease(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	release, _ := w.planned()
	assertFails(t, w.run("batch", "--expect-state", "wlz1:stale"), 4, "batch: the inputs changed since the plan")
	assertFails(t, w.run("batch", "--expect-state", release.State), 3, "batch: no unreleased changes")
}
