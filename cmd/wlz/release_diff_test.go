package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// releaseBranch sets up main with two committed change files and switches
// to a branch named release, as a bot prepares a release.
func releaseBranch(t *testing.T) *workspace {
	t.Helper()
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/unreleased/001-aaaaa-added-toml.md", "---\nkind: Added\n---\n* Support for TOML config files\n")
	w.write(".changes/unreleased/002-bbbbb-fixed-crash.md", "---\nkind: Fixed\npr: 42\n---\n* A crash on an empty config file\n")
	w.startRepository()
	w.git("switch", "--quiet", "--create", "release")
	return w
}

func (w *workspace) remove(path string) {
	w.t.Helper()
	if err := os.Remove(filepath.Join(w.root, filepath.FromSlash(path))); err != nil {
		w.t.Fatal(err)
	}
}

func TestCheckSinceAcceptsAReleaseOfExactlyTheDeletedChangeFiles(t *testing.T) {
	w := releaseBranch(t)
	w.mustRun("batch", "--date", "2026-11-17")
	w.commitAll("release 0.1.0")
	assertResult(t, w.run("check", "--since", "main"), 0, "checked 0 changes\nchecked the release of 0.1.0 against 2 deleted change files\n")
}

func TestCheckSinceRejectsAReleaseThatDropsAnEntry(t *testing.T) {
	w := releaseBranch(t)
	w.remove(".changes/unreleased/002-bbbbb-fixed-crash.md")
	w.mustRun("batch", "--date", "2026-11-17")
	w.commitAll("release 0.1.0 without the fix")

	got := w.run("check", "--since", "main")
	want := "wlz: error: check: 1 problem\n  .changes/unreleased/002-bbbbb-fixed-crash.md: deleted, but release 0.1.0 lacks its entry\n"
	if got.status != 1 || got.stderr != want {
		t.Errorf("check = %d, stderr %q, want 1 and %q", got.status, got.stderr, want)
	}
}

func TestCheckSinceRejectsAReleaseThatAltersAnEntry(t *testing.T) {
	w := releaseBranch(t)
	w.write(".changes/unreleased/001-aaaaa-added-toml.md", "---\nkind: Added\n---\n* Support for TOML\n")
	w.mustRun("batch", "--date", "2026-11-17")
	w.commitAll("release 0.1.0 with another text")

	got := w.run("check", "--since", "main")
	for _, message := range []string{
		"wlz: error: check: 2 problems\n",
		`  CHANGELOG.md: line 9: release 0.1.0 holds an entry of kind "Added" that no deleted change file records: "* Support for TOML"` + "\n",
		"  .changes/unreleased/001-aaaaa-added-toml.md: deleted, but release 0.1.0 lacks its entry\n",
	} {
		if got.status != 1 || !strings.Contains(got.stderr, message) {
			t.Errorf("check = %d, stderr %q, want 1 with %q", got.status, got.stderr, message)
		}
	}
}

func TestCheckSinceStillAsksForAChangeFileWhenChangeFilesGoWithoutARelease(t *testing.T) {
	w := releaseBranch(t)
	w.remove(".changes/unreleased/001-aaaaa-added-toml.md")
	w.remove(".changes/unreleased/002-bbbbb-fixed-crash.md")
	w.commitAll("drop the changes")
	got := w.run("check", "--since", "main")
	assertFails(t, got, 1, "  .changes/unreleased: no change file added or modified since main\n")
	assertFails(t, got, 1, `help: record one with "wlz new", or an empty one with "wlz new --empty"`)
}

func TestCheckSinceFailsForARevisionThatDoesNotResolve(t *testing.T) {
	w := releaseBranch(t)
	got := w.run("check", "--since", "nope")
	assertFails(t, got, 1, "wlz: error: check: --since: resolve nope: git merge-base nope HEAD: ")
	assertFails(t, got, 1, "help: name a revision that exists here, and fetch its history, as with fetch-depth: 0 in actions/checkout")
}

func TestCheckSinceFailsForARevisionWithoutSharedHistory(t *testing.T) {
	w := releaseBranch(t)
	w.git("switch", "--quiet", "--orphan", "lonely")
	w.write("lonely.txt", "no shared history\n")
	w.git("add", "lonely.txt")
	w.git("commit", "--quiet", "--message", "lonely")
	w.git("switch", "--quiet", "release")

	got := w.run("check", "--since", "lonely")
	want := "wlz: error: check: --since: lonely and HEAD share no history\n  help: fetch the full history, as with fetch-depth: 0 in actions/checkout\n"
	if got.status != 1 || got.stderr != want {
		t.Errorf("check = %d, stderr %q, want 1 and %q", got.status, got.stderr, want)
	}
}
