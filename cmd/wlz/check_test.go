package main

import (
	"reflect"
	"testing"
)

func TestCheckAcceptsValidChanges(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	assertResult(t, w.run("check"), 0, "checked 1 change\n")
}

func TestCheckListsTheProblemsOfEveryChange(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/unreleased/001-broken.md", "* no front matter\n")
	w.write(".changes/unreleased/002-odd.md", "---\nkind: Odd\n---\n* Odd\n")
	w.write(".changes/unreleased/003-added.md", "---\nkind: Added\nbreaking: true\n---\n* Option\n")
	w.write(".changes/unreleased/004-empty.md", "---\nempty: true\nkind: Added\n---\n")

	got := w.run("check")
	for _, message := range []string{
		".changes/unreleased/001-broken.md: missing front matter",
		`.changes/unreleased/002-odd.md: unknown kind "Odd"`,
		`.changes/unreleased/003-added.md: breaking: true contradicts kind "Added", which never breaks`,
		`.changes/unreleased/004-empty.md: an empty change holds nothing besides its reason, found "kind"`,
		"wlz: error: check: 4 problems",
	} {
		assertFails(t, got, 1, message)
	}
}

func TestCheckSinceRequiresACommittedChangeOnTheBranch(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.startRepository()
	w.git("switch", "--quiet", "--create", "feature")
	got := w.run("check", "--since", "main")
	want := "wlz: error: check: 1 problem\n" +
		"  .changes/unreleased: no change file added or modified since main\n" +
		"  help: record one with \"wlz new\", or an empty one with \"wlz new --empty\"\n"
	if got.status != 1 || got.stdout != "" || got.stderr != want {
		t.Errorf("result = %d, stdout %q, stderr %q, want 1 and stderr %q", got.status, got.stdout, got.stderr, want)
	}

	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Crash")
	w.commitAll("record a change")
	assertResult(t, w.run("check", "--since", "main"), 0, "checked 1 change\n")
}

func TestNewEmptyRecordsAnEmptyChangeWithAnOptionalReason(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	bare := w.mustRun("new", "--empty")
	reasoned := w.mustRun("new", "--empty", "--reason", " Refactoring only ")

	if masked(bare.stdout) != "created .changes/unreleased/001-<id>-empty.md\n" || w.read(w.createdPath(bare.stdout)) != "---\nempty: true\n---\n" {
		t.Errorf("bare = %q", bare.stdout)
	}
	if masked(reasoned.stdout) != "created .changes/unreleased/002-<id>-empty.md\n" || w.read(w.createdPath(reasoned.stdout)) != "---\nempty: true\n---\nRefactoring only\n" {
		t.Errorf("reasoned = %q", reasoned.stdout)
	}
}

func TestAnEmptyChangeSatisfiesCheckSinceAndCountsOnItsOwn(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/wandelzeug.yaml", prFieldConfig)
	w.startRepository()
	w.git("switch", "--quiet", "--create", "feature")
	w.mustRun("new", "--empty", "--reason", "CI only")
	w.commitAll("skip the changelog")
	assertResult(t, w.run("check", "--since", "main"), 0, "checked 0 changes and 1 empty change\n")
}

func TestBatchDropsEmptyChangesAndRefusesToReleaseOnlyThem(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "--empty")

	assertFails(t, w.run("batch", "minor"), 3, "batch: no notable changes in .changes/unreleased, only 1 empty change")
	if files := w.unreleasedFiles(); !reflect.DeepEqual(files, []string{".gitkeep", "001-<id>-empty.md"}) {
		t.Errorf("files = %q", files)
	}
	next := w.run("next")
	if next.status != 0 || next.stdout != "" || next.stderr != "wlz: note: next: nothing to release, no notable changes in .changes/unreleased, only 1 empty change\n" {
		t.Errorf("next = %+v", next)
	}

	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	assertResult(t, w.run("batch", "minor", "--date", "2026-11-19"), 0, "updated CHANGELOG.md from 1 change\nremoved 1 empty change\n")
	if files := w.unreleasedFiles(); !reflect.DeepEqual(files, []string{".gitkeep"}) {
		t.Errorf("files = %q", files)
	}
}
