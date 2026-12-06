package main

import (
	"strings"
	"testing"
)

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
