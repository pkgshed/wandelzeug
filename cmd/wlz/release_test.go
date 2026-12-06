package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// fakeHelper is a tag helper that logs its arguments with the RELEASE_NOTE
// variable from env, copies the tag message, and fails at the check or at
// the creation when FAIL_CHECK or FAIL_TAG is set.
type fakeHelper struct {
	directory string
}

func (h fakeHelper) calls(t *testing.T) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(h.directory, "calls.log"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(content), "\n"), "\n")
}

func (h fakeHelper) message(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(h.directory, "message.md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

var tagHelperSetting = regexp.MustCompile(`(?m)^tagHelper:\n(?: {2}.*\n)*`)

// setTagHelper replaces the tagHelper setting that init wrote.
func (w *workspace) setTagHelper(yaml string) {
	w.write(".changes/wandelzeug.yaml", tagHelperSetting.ReplaceAllLiteralString(w.read(".changes/wandelzeug.yaml"), yaml+"\n"))
}

// projectWithFakeHelper sets up a committed project whose tag helper is
// fake and whose package.json follows each release.
func (w *workspace) projectWithFakeHelper() fakeHelper {
	helper := fakeHelper{directory: w.t.TempDir()}
	script := filepath.Join(helper.directory, "helper.sh")
	calls := filepath.Join(helper.directory, "calls.log")
	message := filepath.Join(helper.directory, "message.md")
	if err := os.WriteFile(script, []byte(strings.Join([]string{
		`printf '%s %s\n' "$*" "$RELEASE_NOTE" >> "` + calls + `"`,
		`case "$1" in`,
		`  check) [ -z "$FAIL_CHECK" ] || { echo "unexpected version" >&2; exit 1; } ;;`,
		`  create) [ -z "$FAIL_TAG" ] || { echo "signing failed" >&2; exit 1; }; cp "$5" "` + message + `" ;;`,
		"esac",
		"",
	}, "\n")), 0o644); err != nil {
		w.t.Fatal(err)
	}

	w.projectWithPackageVersion()
	w.setTagHelper(strings.Join([]string{
		"tagHelper:",
		`  check: [sh, "` + script + `", check, "{{bump}}", "{{version}}", "{{tag}}"]`,
		`  create: [sh, "` + script + `", create, "{{bump}}", "{{tag}}", "{{commit}}", "{{messageFile}}"]`,
		"  env:",
		`    RELEASE_NOTE: "for {{tag}}"`,
	}, "\n"))
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.startRepository()
	return helper
}

func (w *workspace) headSubject() string {
	return strings.TrimSpace(w.git("log", "-1", "--format=%s"))
}

func (w *workspace) assertClean() {
	w.t.Helper()
	if status := w.git("status", "--porcelain"); status != "" {
		w.t.Errorf("git status = %q", status)
	}
}

func TestReleaseCommitsTheReleaseAndTagsTheCommitThroughTheHelper(t *testing.T) {
	w := newWorkspace(t)
	helper := w.projectWithFakeHelper()
	got := w.mustRun("release", "auto", "--date", "2026-11-17")
	if !regexp.MustCompile(`^released 0\.1\.0 in commit [0-9a-f]+\n$`).MatchString(got.stdout) {
		t.Errorf("stdout = %q", got.stdout)
	}

	head := strings.TrimSpace(w.git("rev-parse", "HEAD"))
	calls := helper.calls(t)
	if len(calls) != 2 || calls[0] != "check minor 0.1.0 v0.1.0 for v0.1.0" {
		t.Fatalf("calls = %q", calls)
	}
	if !regexp.MustCompile(`^create minor v0\.1\.0 ` + head + ` \S+message\.txt for v0\.1\.0$`).MatchString(calls[1]) {
		t.Errorf("create call = %q", calls[1])
	}
	if message := helper.message(t); message != "release v0.1.0\n\nAdded:\n* Feature\n" {
		t.Errorf("message = %q", message)
	}
	if subject := w.headSubject(); subject != "release 0.1.0" {
		t.Errorf("subject = %q", subject)
	}
	changed := masked(w.git("show", "--name-status", "--format=", "HEAD"))
	if changed != "D\t.changes/unreleased/001-<id>-added-feature.md\nM\tCHANGELOG.md\nM\tpackage.json\n" {
		t.Errorf("changed = %q", changed)
	}
	w.assertClean()
}

func TestTheReleaseCommitDeletesEmptyChangesToo(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithFakeHelper()
	w.mustRun("new", "--empty")
	w.commitAll("skip the changelog")
	w.mustRun("release", "auto")
	if changed := masked(w.git("show", "--name-status", "--format=", "HEAD")); !strings.Contains(changed, "D\t.changes/unreleased/002-<id>-empty.md\n") {
		t.Errorf("changed = %q", changed)
	}
	w.assertClean()
}

func TestTheTagHelperGetsTheBumpAfterTheBumpStrategy(t *testing.T) {
	w := newWorkspace(t)
	helper := w.projectWithFakeHelper()
	w.mustRun("new", "-k", "Changed", "--breaking", "-b", "* Format")
	w.commitAll("record a breaking change")
	w.mustRun("release", "auto", "--date", "2026-11-17")
	calls := helper.calls(t)
	if calls[0] != "check minor 0.1.0 v0.1.0 for v0.1.0" || !strings.HasPrefix(calls[1], "create minor v0.1.0 ") {
		t.Errorf("calls = %q", calls)
	}
}

func TestTheTagMessageDefinesTheReferencesOfTheNotes(t *testing.T) {
	w := newWorkspace(t)
	helper := w.projectWithFakeHelper()
	w.editConfig("extraFields: []", "extraFields:\n  - key: issue\n    pattern: 'FOO-\\d+'\n    url: \"https://jira.corp.com/browse/{{issue}}\"")
	w.mustRun("new", "-k", "Fixed", "--no-breaking", "-b", "* Fixes [FOO-1]")
	w.commitAll("link issues")
	w.mustRun("release", "auto")
	want := "release v0.1.0\n\nAdded:\n* Feature\n\nFixed:\n* Fixes [FOO-1]\n\n[FOO-1]: <https://jira.corp.com/browse/FOO-1>\n"
	if message := helper.message(t); message != want {
		t.Errorf("message = %q", message)
	}
}

func TestACheckThatFailsChangesNothing(t *testing.T) {
	w := newWorkspace(t)
	helper := w.projectWithFakeHelper()
	t.Setenv("FAIL_CHECK", "1")
	assertFails(t, w.run("release", "minor"), 1, "wlz: error: tag helper: check: \"sh\" exited with status 1\n")
	if calls := helper.calls(t); len(calls) != 1 || w.headSubject() != "base" {
		t.Errorf("calls = %q, subject = %q", calls, w.headSubject())
	}
	w.assertClean()
}

func TestReleaseForceAllowsABumpBelowTheFloor(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithFakeHelper()
	assertFails(t, w.run("release", "patch", "--date", "2026-11-17"), 6, "help: release with auto, or pass --force to release with the bump anyway")
	got := w.mustRun("release", "patch", "--force", "--date", "2026-11-17")
	if !strings.HasPrefix(got.stdout, "released 0.0.1 in commit ") {
		t.Errorf("release patch --force = %q", got.stdout)
	}
}

func TestAFailedCreationNamesTheCommitKeepsTheMessageAndShowsTheCommand(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithFakeHelper()
	t.Setenv("FAIL_TAG", "1")
	got := w.run("release", "minor")
	pattern := regexp.MustCompile(`\n  help: the release commit [0-9a-f]+ stays untagged, and the tag message stays in (\S+message\.txt)\. Fix the problem, then tag the commit, for example with: sh \S+helper\.sh create minor v0\.1\.0 [0-9a-f]{40} \S+message\.txt`)
	match := pattern.FindStringSubmatch(got.stderr)
	if got.status != 1 || match == nil {
		t.Fatalf("result = %d, %q", got.status, got.stderr)
	}
	if first := "wlz: error: tag helper: create: \"sh\" exited with status 1\n"; !strings.HasPrefix(got.stderr, first) {
		t.Errorf("stderr = %q, want it to start with %q", got.stderr, first)
	}
	message, err := os.ReadFile(match[1])
	if err != nil || !strings.HasPrefix(string(message), "release v0.1.0\n") {
		t.Errorf("message = %q, %v", message, err)
	}
	if subject := w.headSubject(); subject != "release 0.1.0" {
		t.Errorf("subject = %q", subject)
	}
}

func TestReleaseDryRunChecksTheTagAndChangesNothing(t *testing.T) {
	w := newWorkspace(t)
	helper := w.projectWithFakeHelper()
	got := w.mustRun("release", "minor", "--dry-run")
	if !strings.Contains(got.stdout, "<!-- END wlz:release 0.1.0 -->") {
		t.Errorf("stdout = %q", got.stdout)
	}
	if calls := helper.calls(t); len(calls) != 1 || calls[0] != "check minor 0.1.0 v0.1.0 for v0.1.0" || w.headSubject() != "base" {
		t.Errorf("calls = %q", calls)
	}
	w.assertClean()
}

// projectWithGitTag sets up a committed project that tags with the
// default, git tag.
func (w *workspace) projectWithGitTag() {
	w.mustRun("init")
	w.mustRun("new", "-k", "Added", "-b", "* Feature")
	w.startRepository()
}

func TestByDefaultGitCreatesAnAnnotatedTagWithTheTagMessage(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithGitTag()
	w.mustRun("release", "auto")
	tag := w.git("for-each-ref", "--format=%(objecttype) %(*objectname) %(contents)", "refs/tags/v0.1.0")
	head := strings.TrimSpace(w.git("rev-parse", "HEAD"))
	if want := "tag " + head + " release v0.1.0\n\nAdded:\n* Feature\n\n"; tag != want {
		t.Errorf("tag = %q, want %q", tag, want)
	}
}

func TestAnExistingTagStopsTheReleaseBeforeAnythingChanges(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithGitTag()
	w.git("tag", "v0.1.0")
	assertFails(t, w.run("release", "minor"), 1, "wlz: error: release: the tag v0.1.0 exists already\n")
	if subject := w.headSubject(); subject != "base" {
		t.Errorf("subject = %q", subject)
	}
}

func TestReleaseWithNothingToReleaseNamesItself(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.startRepository()
	assertFails(t, w.run("release", "minor"), 3, "wlz: error: release: no unreleased changes in .changes/unreleased\n")
}

func TestUncommittedChangesToTheChangelogStopTheRelease(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithGitTag()
	w.write("CHANGELOG.md", w.read("CHANGELOG.md")+"\nA note by hand.\n")
	assertFails(t, w.run("release", "minor"), 1, "wlz: error: release: commit or undo the changes to CHANGELOG.md first\n")
	if subject := w.headSubject(); subject != "base" {
		t.Errorf("subject = %q", subject)
	}
}

func TestACheckProgramThatDoesNotExistNamesItself(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithGitTag()
	w.setTagHelper("tagHelper:\n  check: [no-such-checker]\n  create: [git, tag, \"{{tag}}\"]")
	w.commitAll("check with a missing program")
	assertFails(t, w.run("release", "minor"), 1, `wlz: error: tag helper: check: run "no-such-checker":`)
	if subject := w.headSubject(); subject != "check with a missing program" {
		t.Errorf("subject = %q", subject)
	}
}

func TestAnExplicitVersionIsAUsageErrorForRelease(t *testing.T) {
	w := newWorkspace(t)
	w.projectWithFakeHelper()
	assertFails(t, w.run("release", "1.2.3"), 2, `<bump> must be one of "major","minor","patch","auto" but got "1.2.3"`)
}
