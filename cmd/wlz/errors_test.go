package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestFurtherLinesOfAMessageAreIndentedBelowIt(t *testing.T) {
	reason := errors.New("git commit: error: pathspec 'a' did not match\nerror: pathspec 'b' did not match")
	got := describeError(palette{}, "release", reason)
	want := []string{
		"wlz: error: release: git commit: error: pathspec 'a' did not match",
		"  error: pathspec 'b' did not match",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("describeError = %q, want %q", got, want)
	}
}

func TestMarkerProblemsOfTheChangelogAreListedBelowACount(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	changelog := strings.Replace(w.read("CHANGELOG.md"), "<!-- wlz:releases -->", "<!-- wlz:releases -->\n<!-- wlz:relase 1.0.0 -->\n<!-- wlz:relase 0.9.0 -->", 1)
	w.write("CHANGELOG.md", changelog)

	got := w.run("batch")
	unknown := "unknown wlz marker, expected an anchor, BEGIN or END wlz:release VERSION, BEGIN or END wlz:links, or a wlz:data block over several lines"
	want := "wlz: error: batch: 2 problems\n" +
		"  CHANGELOG.md: line 8: " + unknown + "\n" +
		"  CHANGELOG.md: line 9: " + unknown + "\n"
	if got.status != 1 || got.stderr != want {
		t.Errorf("batch = %d, stderr %q, want 1 and %q", got.status, got.stderr, want)
	}
}

func TestANoteListsTheLinesThatBelongToItBelowIt(t *testing.T) {
	var stderr strings.Builder
	rt := &runtime{stderr: &stderr, command: "new"}
	rt.noteLines("the draft has problems", []string{`unknown kind "Nope"`, `missing required field "pr"`})
	want := "wlz: note: new: the draft has problems\n" +
		"  unknown kind \"Nope\"\n" +
		"  missing required field \"pr\"\n"
	if stderr.String() != want {
		t.Errorf("stderr = %q, want %q", stderr.String(), want)
	}
}
