package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pkgshed/wandelzeug/internal/terminal"
)

// onBaseline sets up a project whose changelog has the baseline 1.4.2.
func onBaseline(t *testing.T) *workspace {
	t.Helper()
	w := newWorkspace(t)
	w.mustRun("init")
	w.write("CHANGELOG.md", strings.Replace(w.read("CHANGELOG.md"), "<!-- wlz:releases -->", "<!-- wlz:releases baseline=1.4.2 -->", 1))
	return w
}

func TestNextWithoutABumpTakesTheBumpThatTheChangesNeed(t *testing.T) {
	w := onBaseline(t)
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	assertResult(t, w.run("next"), 0, "1.5.0\n")
	assertResult(t, w.run("next", "auto"), 0, "1.5.0\n")
	assertResult(t, w.run("next", "major"), 0, "2.0.0\n")
}

func TestNextJSONPrintsTheReleaseAndTheStateCompactly(t *testing.T) {
	w := onBaseline(t)
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	want := `{"version":"1.5.0","tag":"v1.5.0","date":"2026-11-17","bump":"minor","previousVersion":"1.4.2","previousTag":"v1.4.2","state":"` + w.token() + `"}` + "\n"
	got := w.run("next", "--json")
	if got.status != 0 || got.stdout != want || got.stderr != "" {
		t.Errorf("next --json = %+v, want %q", got, want)
	}
	if again := w.run("next", "--json"); again.stdout != got.stdout {
		t.Errorf("a second run printed %q, the first %q", again.stdout, got.stdout)
	}

	override := w.run("next", "major", "--json")
	if !strings.HasPrefix(override.stdout, `{"version":"2.0.0","tag":"v2.0.0","date":"2026-11-17","bump":"major",`) {
		t.Errorf("next major --json = %q", override.stdout)
	}
}

func TestNothingToReleaseIsAValue(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	want := `{"version":null,"tag":null,"date":null,"bump":null,"previousVersion":null,"previousTag":null,"state":"` + w.token() + `"}` + "\n"
	assertResult(t, w.run("next", "--json"), 0, want)

	based := onBaseline(t)
	based.mustRun("new", "--empty")
	want = `{"version":null,"tag":null,"date":null,"bump":null,"previousVersion":"1.4.2","previousTag":"v1.4.2","state":"` + based.token() + `"}` + "\n"
	got := based.run("next", "minor", "--json")
	if got.status != 0 || got.stdout != want || got.stderr != "" {
		t.Errorf("next minor --json = %+v, want %q", got, want)
	}

	human := based.run("next")
	if human.status != 0 || human.stdout != "" || human.stderr != "wlz: note: next: nothing to release, no notable changes in .changes/unreleased, only 1 empty change\n" {
		t.Errorf("next = %+v", human)
	}
}

func TestNextJSONDatesTheReleaseTodayInUTC(t *testing.T) {
	w := onBaseline(t)
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	// 23:30 west of Greenwich is the next day in UTC.
	w.now = time.Date(2026, 11, 17, 23, 30, 0, 0, time.FixedZone("UTC-5", -5*60*60))
	release, _ := w.planned()
	if release.Date == nil || *release.Date != "2026-11-18" {
		t.Errorf("date = %v, want 2026-11-18", release.Date)
	}
}

func TestNextJSONIsIndentedOnATerminalAndColouredWithoutNoColor(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.terminal = true
	state := w.token()
	indented := "{\n" +
		"  \"version\": null,\n" +
		"  \"tag\": null,\n" +
		"  \"date\": null,\n" +
		"  \"bump\": null,\n" +
		"  \"previousVersion\": null,\n" +
		"  \"previousTag\": null,\n" +
		"  \"state\": \"" + state + "\"\n" +
		"}\n"
	assertResult(t, w.run("next", "--json"), 0, indented)

	w.painter = terminal.ActivePainter()
	key := func(name string) string { return painted(`"`+name+`"`, terminal.Cyan) + ":" }
	null := painted("null", terminal.Faint)
	coloured := "{\n" +
		"  " + key("version") + " " + null + ",\n" +
		"  " + key("tag") + " " + null + ",\n" +
		"  " + key("date") + " " + null + ",\n" +
		"  " + key("bump") + " " + null + ",\n" +
		"  " + key("previousVersion") + " " + null + ",\n" +
		"  " + key("previousTag") + " " + null + ",\n" +
		"  " + key("state") + " \"" + state + "\"\n" +
		"}\n"
	assertResult(t, w.run("next", "--json"), 0, coloured)
}

func TestNextRefusesABumpBelowTheFloorWithStatus6(t *testing.T) {
	w := onBaseline(t)
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	got := w.run("next", "patch", "--json")
	if got.status != 6 || got.stdout != "" || !strings.Contains(got.stderr, "help: leave the bump out for the bump that the changes need") {
		t.Errorf("next patch --json = %+v", got)
	}
}

func TestLatestJSONPrintsTheLatestReleaseWithItsTag(t *testing.T) {
	w := onBaseline(t)
	assertResult(t, w.run("latest", "--json"), 0, `{"version":"1.4.2","tag":"v1.4.2","date":null,"bump":null,"previousVersion":null,"previousTag":null}`+"\n")
	w.editConfig("tagPrefix: v", "tagPrefix: release-")
	assertResult(t, w.run("latest", "--json"), 0, `{"version":"1.4.2","tag":"release-1.4.2","date":null,"bump":null,"previousVersion":null,"previousTag":null}`+"\n")

	empty := newWorkspace(t)
	empty.mustRun("init")
	assertResult(t, empty.run("latest", "--json"), 0, `{"version":null,"tag":null,"date":null,"bump":null,"previousVersion":null,"previousTag":null}`+"\n")
	assertFails(t, empty.run("latest"), 1, "wlz: error: latest: no release and no baseline in CHANGELOG.md\n")
}

func TestLatestJSONAfterBatchRepeatsTheReleaseThatBatchPrinted(t *testing.T) {
	for _, setup := range []func(*testing.T) *workspace{withTwoChanges, func(t *testing.T) *workspace {
		w := newWorkspace(t)
		w.mustRun("init")
		w.mustRun("new", "-k", "Added", "-b", "* Feature")
		return w
	}} {
		w := setup(t)
		batch := w.mustRun("batch", "--json", "--date", "2026-11-17").stdout
		latest := w.mustRun("latest", "--json").stdout
		before, _, found := strings.Cut(batch, `,"state":`)
		if !found || latest != before+"}\n" {
			t.Errorf("latest --json = %q, want the release of batch %q without its state", latest, batch)
		}
	}
}

func TestLatestJSONBumpsFromTheLatestStableReleaseBelow(t *testing.T) {
	w := onBaseline(t)
	w.mustRun("new", "-k", "Removed", "-b", "* The old format")
	w.mustRun("batch", "2.0.0-rc.1", "--keep", "--date", "2026-11-17")
	assertResult(t, w.run("latest", "--json"), 0, `{"version":"2.0.0-rc.1","tag":"v2.0.0-rc.1","date":"2026-11-17","bump":"major","previousVersion":"1.4.2","previousTag":"v1.4.2"}`+"\n")
	w.mustRun("batch", "2.0.0", "--date", "2026-11-18")
	assertResult(t, w.run("latest", "--json"), 0, `{"version":"2.0.0","tag":"v2.0.0","date":"2026-11-18","bump":"major","previousVersion":"2.0.0-rc.1","previousTag":"v2.0.0-rc.1"}`+"\n")
}

func TestLatestJSONTakesTheDateFromTheHeadingWithoutADataBlock(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.editConfig("releaseData: true", "releaseData: false")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.mustRun("batch", "--date", "2026-11-12")
	assertResult(t, w.run("latest", "--json"), 0, `{"version":"0.1.0","tag":"v0.1.0","date":"2026-11-12","bump":"minor","previousVersion":null,"previousTag":null}`+"\n")

	w.editConfig(`versionFormat: "## [{{version}}] ({{date}})"`, `versionFormat: "## [{{version}}]"`)
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Crash")
	w.mustRun("batch", "--date", "2026-11-13")
	assertResult(t, w.run("latest", "--json"), 0, `{"version":"0.1.1","tag":"v0.1.1","date":null,"bump":"patch","previousVersion":"0.1.0","previousTag":"v0.1.0"}`+"\n")
}

func TestNextDateDatesTheReleaseAsBatchWithTheSameDate(t *testing.T) {
	w := withTwoChanges(t)
	release, plan := w.planned("--date", "2026-01-02")
	if release.Date == nil || *release.Date != "2026-01-02" {
		t.Errorf("date = %v, want 2026-01-02", release.Date)
	}
	got := w.run("batch", "--date", "2026-01-02", "--expect-state", release.State, "--expect-version", *release.Version, "--json")
	if got.status != 0 || got.stdout != plan {
		t.Errorf("batch --date 2026-01-02 = %+v, want the plan %q", got, plan)
	}
	if !strings.Contains(w.read("CHANGELOG.md"), "## [1.5.0] (2026-01-02)") {
		t.Errorf("the changelog lacks the date:\n%s", w.read("CHANGELOG.md"))
	}
}

func TestNextDateWithNothingToReleaseLeavesTheDateNull(t *testing.T) {
	w := onBaseline(t)
	release, _ := w.planned("--date", "2026-01-02")
	if release.Version != nil || release.Date != nil {
		t.Errorf("version = %v, date = %v, want null for both", release.Version, release.Date)
	}
}

func TestNextForceAppliesABumpBelowTheFloor(t *testing.T) {
	w := onBaseline(t)
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	assertFails(t, w.run("next", "patch", "--json"), 6, "help: leave the bump out for the bump that the changes need, or pass --force to apply the bump anyway")
	release, _ := w.planned("patch", "--force")
	if *release.Version != "1.4.3" || *release.Bump != "patch" {
		t.Errorf("next patch --force = %s with the bump %s, want 1.4.3 with patch", *release.Version, *release.Bump)
	}
	assertResult(t, w.run("next", "patch", "--force"), 0, "1.4.3\n")
}

func TestForceWithoutAnOverrideChangesNothing(t *testing.T) {
	w := withTwoChanges(t)
	_, plan := w.planned()
	for _, args := range [][]string{{"--force"}, {"auto", "--force"}} {
		if _, forced := w.planned(args...); forced != plan {
			t.Errorf("next %v --json = %q, want %q", args, forced, plan)
		}
		batch := w.mustRun(slices.Concat([]string{"batch"}, args, []string{"--dry-run", "--json"})...)
		if batch.stdout != plan {
			t.Errorf("batch %v --dry-run --json = %q, want %q", args, batch.stdout, plan)
		}
	}
}

func TestTheDateAndForceStayOutOfTheStateToken(t *testing.T) {
	w := withTwoChanges(t)
	state := w.token()
	for _, args := range [][]string{nil, {"--date", "2026-01-02"}, {"--force"}, {"patch", "--force"}, {"patch", "--date", "2026-01-02", "--force"}} {
		if release, _ := w.planned(args...); release.State != state {
			t.Errorf("next %v --json has the state %s, want %s", args, release.State, state)
		}
		batch := w.mustRun(slices.Concat([]string{"batch"}, args, []string{"--dry-run", "--json"})...)
		if !strings.HasSuffix(batch.stdout, `"state":"`+state+`"}`+"\n") {
			t.Errorf("batch %v --dry-run --json = %q, want the state %s", args, batch.stdout, state)
		}
	}
}
