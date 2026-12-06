package main

import (
	"strings"
	"testing"
)

func TestNotesRenderAReleaseFromItsDataBlockAfterBatch(t *testing.T) {
	w := withTwoChanges(t)
	w.editConfig(`repositoryUrl: ""`, `repositoryUrl: "https://example.com/o/r"`)
	w.mustRun("batch", "--date", "2026-11-17")
	if files := w.unreleasedFiles(); len(files) != 1 {
		t.Fatalf("batch kept change files: %q", files)
	}

	markdown := w.mustRun("notes", "1.5.0")
	if markdown.stdout != w.mustRun("show", "1.5.0").stdout {
		t.Errorf("notes = %q, want what show prints of a release that nobody edited:\n%s", markdown.stdout, w.mustRun("show", "1.5.0").stdout)
	}
	if !strings.Contains(markdown.stdout, "[1.5.0]: https://example.com/o/r/compare/v1.4.2...v1.5.0\n") {
		t.Errorf("notes lack the link of the release:\n%s", markdown.stdout)
	}
	assertResult(t, w.run("notes", "1.5.0", "--format", "markdown"), 0, markdown.stdout)

	tag := w.mustRun("notes", "1.5.0", "--format", "tag")
	want := "release v1.5.0\n\nAdded:\n* Support for TOML config files\n\nFixed:\n* A crash on an empty config file\n"
	if tag.stdout != want {
		t.Errorf("notes --format tag = %q, want %q", tag.stdout, want)
	}
}

func TestNotesFollowTheCurrentTemplatesAndNeverTheTextOfTheChangelog(t *testing.T) {
	w := withTwoChanges(t)
	w.mustRun("batch", "--date", "2026-11-17")
	w.editConfig(`kindFormat: "### {{kind}}"`, `kindFormat: "#### {{kind}}"`)
	got := w.mustRun("notes", "1.5.0")
	if !strings.Contains(got.stdout, "\n#### Added\n") || strings.Contains(w.read("CHANGELOG.md"), "#### Added") {
		t.Errorf("notes = %q", got.stdout)
	}
}

func TestNotesFailForAnUnknownVersionOrAMissingDataBlock(t *testing.T) {
	w := onBaseline(t)
	assertFails(t, w.run("notes", "9.9.9"), 7, "wlz: error: notes: no release 9.9.9 in CHANGELOG.md\n")
	baseline := w.run("notes", "1.4.2")
	assertFails(t, baseline, 7, "wlz: error: notes: release 1.4.2 predates wandelzeug and has no data block\n")
	assertFails(t, baseline, 7, `help: give it a data block with "wlz import"`)

	w.editConfig("releaseData: true", "releaseData: false")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.mustRun("batch", "--date", "2026-11-17")
	missing := w.run("notes", "1.5.0")
	assertFails(t, missing, 7, "wlz: error: notes: release 1.5.0 has no data block\n")
	assertFails(t, missing, 7, `help: give it a data block with "wlz import"`)
}

func TestNotesFailForAKindThatTheConfigurationNoLongerLists(t *testing.T) {
	w := withTwoChanges(t)
	w.mustRun("batch", "--date", "2026-11-17")
	w.editConfig("  - label: Fixed\n", "  - label: Repaired\n")
	assertFails(t, w.run("notes", "1.5.0"), 1, `notes: line 9: release 1.5.0 has changes of kind "Fixed", which the configuration lacks`)
}
