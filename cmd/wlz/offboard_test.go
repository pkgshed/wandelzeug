package main

import (
	"strings"
	"testing"
)

// projectWithRelease sets up a project with a release, so the changelog
// holds markers and a data block.
func (w *workspace) projectWithRelease() {
	w.mustRun("init", "--repository", "https://github.com/o/r")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.mustRun("batch", "minor", "--date", "2026-11-19")
}

func TestOffboardRemovesChangesAndKeepsTheChangelogWithItsMarkers(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithRelease()
	before := w.read("CHANGELOG.md")
	assertResult(t, w.run("offboard"), 0, "kept the markers in CHANGELOG.md, which --strip-markers removes\nremoved .changes\n")
	if w.exists(".changes/wandelzeug.yaml") || w.read("CHANGELOG.md") != before {
		t.Error("offboard kept .changes or changed the changelog")
	}
}

func TestOffboardRefusesToDeleteUnreleasedChangesAndAKeptDraft(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.write(".changes/.draft.md", "---\nkind:\n---\n* \n")
	assertFails(t, w.run("offboard"), 1, `offboard: .changes holds 1 unreleased change and a draft. To keep that work, release the changes with "frz release" or "wlz batch" and record the draft with "wlz new --resume" first. To delete it, pass --force`)
	if !w.exists(".changes/wandelzeug.yaml") {
		t.Error("the refused offboard removed .changes")
	}
}

func TestOffboardDryRunListsWhatItWouldDoAndChangesNothing(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithRelease()
	w.mustRun("new", "-k", "Added", "-b", "* Another")
	before := w.read("CHANGELOG.md")
	want := "would update CHANGELOG.md (remove 5 markers and 1 data block)\nwould remove .changes with 1 unreleased change\n"
	assertResult(t, w.run("offboard", "--strip-markers", "--force", "--dry-run"), 0, want)
	if !w.exists(".changes/wandelzeug.yaml") || w.read("CHANGELOG.md") != before {
		t.Error("the dry run changed something")
	}
}

func TestOffboardStripMarkersLeavesAPlainChangelog(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithRelease()
	w.mustRun("new", "-k", "Added", "-b", "* Another")
	want := "updated CHANGELOG.md (removed 5 markers and 1 data block)\nremoved .changes with 1 unreleased change\n"
	assertResult(t, w.run("offboard", "--strip-markers", "--force"), 0, want)

	text := w.read("CHANGELOG.md")
	ending := strings.Join([]string{"", "## [0.1.0] (2026-11-19)", "", "### Added", "", "* Feature", "", "[0.1.0]: https://github.com/o/r/releases/tag/v0.1.0", ""}, "\n")
	if w.exists(".changes/wandelzeug.yaml") || !strings.HasSuffix(text, ending) || strings.Contains(text, "wlz:") {
		t.Errorf("changelog =\n%s", text)
	}
}

func TestOffboardDeletesEmptyChangesWithoutAskingForForce(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "--empty")
	assertResult(t, w.run("offboard"), 0, "kept the markers in CHANGELOG.md, which --strip-markers removes\nremoved .changes\n")
}

func TestOtherToolsShareChangesAndKeepTheirEntries(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	state := w.token()
	w.write(".changes/frz.yaml", "::: not even YAML")
	w.write(".changes/frz/state.json", "{}")
	w.write(".changes/.gitignore", w.read(".changes/.gitignore")+"/frz/cache/\n")

	// wlz neither reads nor checks the entries of other tools, and they
	// stay out of the state token.
	assertResult(t, w.run("check"), 0, "checked 1 change\n")
	if got := w.token(); got != state {
		t.Errorf("token = %s with the entries of other tools, want %s", got, state)
	}

	w.mustRun("batch", "--date", "2026-11-17")
	assertResult(t, w.run("offboard"), 0, "kept the markers in CHANGELOG.md, which --strip-markers removes\n"+
		"removed the entries of wandelzeug in .changes\n"+
		"kept .changes for the entries of other tools: .gitignore, frz, frz.yaml\n")
	for _, path := range []string{".changes/frz.yaml", ".changes/frz/state.json", ".changes/.gitignore"} {
		if !w.exists(path) {
			t.Errorf("offboard deleted %s", path)
		}
	}
	for _, path := range []string{".changes/wandelzeug.yaml", ".changes/unreleased"} {
		if w.exists(path) {
			t.Errorf("offboard kept %s", path)
		}
	}
}
