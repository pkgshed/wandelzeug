package main

import (
	"strings"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/terminal"
)

// painted paints text as the reports do on a terminal.
var painted = terminal.ActivePainter().Paint

func TestCommandsPaintTheirReportsForATerminal(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init", "--repository", "https://example.com/o/r")
	w.painter = terminal.ActivePainter()

	path := func(path string) string { return painted(path, terminal.Cyan) }
	number := func(number string) string { return painted(number, terminal.Red) }
	tests := []struct {
		args []string
		want []string
	}{
		{
			[]string{"new", "-k", "Added", "-b", "* A feature"},
			[]string{painted("created", terminal.Bold, terminal.Green) + " " + path(".changes/unreleased/001-<id>-added-a-feature.md")},
		},
		{
			[]string{"check"},
			[]string{painted("checked", terminal.Bold, terminal.Green) + " " + number("1") + " change"},
		},
		{
			[]string{"batch", "minor", "--date", "2026-11-17"},
			[]string{painted("updated", terminal.Bold, terminal.Yellow) + " " + path("CHANGELOG.md") + " from " + number("1") + " change"},
		},
		{
			[]string{"render"},
			[]string{painted("rendered", terminal.Bold, terminal.Yellow) + " " + number("1") + " release in " + path("CHANGELOG.md")},
		},
		{
			[]string{"offboard"},
			[]string{
				painted("kept", terminal.Faint) + " the markers in " + path("CHANGELOG.md") + ", which " + painted("--strip-markers", terminal.Cyan) + " removes",
				painted("removed", terminal.Bold, terminal.Red) + " " + path(".changes"),
			},
		},
	}
	for _, test := range tests {
		got := w.run(test.args...)
		want := strings.Join(test.want, "\n") + "\n"
		assertResult(t, result{masked(got.stdout), got.stderr, got.status}, 0, want)
	}
}

func TestReleasePaintsTheVersionAndTheCommit(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithFakeHelper()
	w.painter = terminal.ActivePainter()

	got := w.mustRun("release", "auto", "--date", "2026-11-17")
	commit := strings.TrimSpace(w.git("rev-parse", "--short", "HEAD"))
	want := painted("released", terminal.Bold, terminal.Green) + " " + painted("0.1.0", terminal.Red) + " in commit " + painted(commit, terminal.Cyan) + "\n"
	assertResult(t, got, 0, want)
}

func TestErrorsArePaintedForATerminal(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.startRepository()
	w.git("switch", "--quiet", "--create", "feature")
	w.painter = terminal.ActivePainter()

	errorLabel := painted("error:", terminal.Bold, terminal.Red)
	helpLabel := "  " + painted("help:", terminal.Bold, terminal.Cyan)
	command := func(command string) string { return `"` + painted(command, terminal.Cyan) + `"` }

	got := w.run("check", "--since", "main")
	want := "wlz: " + errorLabel + " check: 1 problem\n" +
		"  " + painted(".changes/unreleased", terminal.Cyan) + ": no change file added or modified since main\n" +
		helpLabel + " record one with " + command("wlz new") + ", or an empty one with " + command("wlz new --empty") + "\n"
	if got.status != 1 || got.stderr != want {
		t.Errorf("check = %d, stderr %q, want 1 and %q", got.status, got.stderr, want)
	}

	misused := w.run("frobnicate")
	wantHelp := helpLabel + " run " + command("wlz --help") + " for usage\n"
	if misused.status != 2 || !strings.HasPrefix(misused.stderr, "wlz: "+errorLabel+" unexpected argument frobnicate\n") || !strings.HasSuffix(misused.stderr, wantHelp) {
		t.Errorf("frobnicate = %d, stderr %q, want 2 with %q and %q", misused.status, misused.stderr, errorLabel, wantHelp)
	}
}
