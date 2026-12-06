package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pkgshed/grundzeug/cliapp"
	"github.com/pkgshed/grundzeug/terminal"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/snapshot"
)

// result is what a run of wlz printed, and its exit status.
type result struct {
	stdout string
	stderr string
	status int
}

// errNoTerminal answers every question of a run without a terminal.
var errNoTerminal = errors.New("no terminal in tests")

// noTerminal stands for stdin that is not a terminal.
type noTerminal struct{}

func (noTerminal) Interactive() bool { return false }
func (noTerminal) Text(string, string, func(string) error) (string, error) {
	return "", errNoTerminal
}
func (noTerminal) Lines(string, func(string) error) (string, error) { return "", errNoTerminal }
func (noTerminal) Choice(string, []string) (int, error)             { return 0, errNoTerminal }
func (noTerminal) Choices(string, []string, bool) ([]int, error)    { return nil, errNoTerminal }
func (noTerminal) YesNo(string, bool) (bool, error)                 { return false, errNoTerminal }

// workspace is a temporary directory in which tests run wlz, with git set
// up to ignore the configuration of the machine.
type workspace struct {
	t    *testing.T
	root string
	// env holds the variables that wlz sees, such as EDITOR.
	env map[string]string
	// stdin is what the next run reads from stdin.
	stdin string
	// painter paints the output of runs, as on a terminal, or leaves it
	// plain, which is its zero value.
	painter terminal.Painter
	// now is the moment that runs take as now, or testNow when it is zero.
	now time.Time
	// terminal makes runs take stdout for a terminal, which indents JSON.
	terminal bool
}

// testNow is the moment that runs of wlz take as now.
var testNow = time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)

func newWorkspace(t *testing.T) *workspace {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	for name, value := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME":     "Test",
		"GIT_AUTHOR_EMAIL":    "test@example.invalid",
		"GIT_COMMITTER_NAME":  "Test",
		"GIT_COMMITTER_EMAIL": "test@example.invalid",
	} {
		t.Setenv(name, value)
	}
	return &workspace{t: t, root: root, env: map[string]string{}}
}

// run runs wlz with the arguments in the workspace.
func (w *workspace) run(args ...string) result {
	w.t.Helper()
	var stdout, stderr bytes.Buffer
	rt := newRuntime(&cliapp.Runtime{
		Program:          "wlz",
		Stdout:           &stdout,
		Stderr:           &stderr,
		Stdin:            strings.NewReader(w.stdin),
		Painter:          w.painter,
		StderrPainter:    w.painter,
		StdoutIsTerminal: w.terminal,
		Now:              w.clock,
		Getenv:           func(name string) string { return w.env[name] },
	})
	rt.asker = noTerminal{}
	w.stdin = ""
	status := run(w.t.Context(), args, rt)
	return result{stdout: stdout.String(), stderr: stderr.String(), status: status}
}

// token is the state token of the workspace as wlz computes it.
func (w *workspace) token() string {
	w.t.Helper()
	p, err := project.Load(w.root)
	if err != nil {
		w.t.Fatal(err)
	}
	inputs, err := snapshot.Read(p)
	if err != nil {
		w.t.Fatal(err)
	}
	return inputs.Token(engine())
}

// clock returns the moment that runs take as now.
func (w *workspace) clock() time.Time {
	if w.now.IsZero() {
		return testNow
	}
	return w.now
}

// mustRun runs wlz and fails the test unless it succeeds.
func (w *workspace) mustRun(args ...string) result {
	w.t.Helper()
	got := w.run(args...)
	if got.status != 0 {
		w.t.Fatalf("wlz %s exited with %d:\n%s", strings.Join(args, " "), got.status, got.stderr)
	}
	return got
}

func (w *workspace) path(name string) string {
	return filepath.Join(w.root, filepath.FromSlash(name))
}

func (w *workspace) read(name string) string {
	w.t.Helper()
	content, err := os.ReadFile(w.path(name))
	if err != nil {
		w.t.Fatal(err)
	}
	return string(content)
}

func (w *workspace) write(name, content string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(w.path(name)), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(w.path(name), []byte(content), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

func (w *workspace) exists(name string) bool {
	found, err := files.Exists(w.path(name))
	if err != nil {
		w.t.Fatal(err)
	}
	return found
}

// editConfig replaces text in the configuration that init wrote.
func (w *workspace) editConfig(search, replacement string) {
	w.t.Helper()
	config := w.read(".changes/wandelzeug.yaml")
	if !strings.Contains(config, search) {
		w.t.Fatalf("the configuration lacks %q", search)
	}
	w.write(".changes/wandelzeug.yaml", strings.Replace(config, search, replacement, 1))
}

func (w *workspace) git(args ...string) string {
	w.t.Helper()
	command := exec.Command("git", args...)
	command.Dir = w.root
	output, err := command.CombinedOutput()
	if err != nil {
		w.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return string(output)
}

// startRepository starts a repository on main that holds everything in
// the workspace.
func (w *workspace) startRepository() {
	w.git("init", "--quiet", "--initial-branch=main")
	w.commitAll("base")
}

func (w *workspace) commitAll(message string) {
	w.git("add", "--all")
	w.git("commit", "--quiet", "--message", message)
}

var fragmentID = regexp.MustCompile(`(\d{3})-[0-9a-hjkmnp-tv-z]{5}(-|\.md)`)

// masked replaces the random IDs of change file names with "<id>".
func masked(text string) string {
	return fragmentID.ReplaceAllString(text, "$1-<id>$2")
}

// createdPath reads the path that "wlz new" printed after "created".
func (w *workspace) createdPath(stdout string) string {
	w.t.Helper()
	match := regexp.MustCompile(`(?m)^created (.+)$`).FindStringSubmatch(stdout)
	if match == nil {
		w.t.Fatalf("no created path in %q", stdout)
	}
	return match[1]
}

// unreleasedFiles lists the files of the unreleased directory, with
// "<id>" in place of their random IDs.
func (w *workspace) unreleasedFiles() []string {
	w.t.Helper()
	names, err := files.List(w.path(".changes/unreleased"))
	if err != nil {
		w.t.Fatal(err)
	}
	for index, name := range names {
		names[index] = masked(name)
	}
	slices.Sort(names)
	return names
}

// editorWriting sets EDITOR to a script that saves the draft it sees and
// writes the given text instead.
func (w *workspace) editorWriting(text string) {
	w.write("prepared.md", text)
	w.write("edit.sh", "cp \"$1\" seen-draft.md\ncp prepared.md \"$1\"\n")
	w.env["EDITOR"] = "sh edit.sh"
}

const prFieldConfig = `extraFields:
  - key: pr
    prompt: Pull request number
    type: int
    required: true
`

func packageJSON(version string) string {
	return "{\n  \"name\": \"demo\",\n  \"version\": \"" + version + "\"\n}\n"
}

// projectWithPackageVersion has init set up a project whose package.json
// version follows each release.
func (w *workspace) projectWithPackageVersion() {
	w.mustRun("init")
	w.write("package.json", packageJSON("0.0.0"))
	w.editConfig("replacements: []", strings.Join([]string{
		"replacements:",
		"  - path: package.json",
		`    find: '"version": "[^"]*"'`,
		`    replace: '"version": "{{version}}"'`,
	}, "\n"))
}

func assertResult(t *testing.T, got result, status int, stdout string) {
	t.Helper()
	if got.status != status || got.stdout != stdout {
		t.Errorf("result = %d, stdout %q, stderr %q, want %d and %q", got.status, got.stdout, got.stderr, status, stdout)
	}
}

func assertFails(t *testing.T, got result, status int, message string) {
	t.Helper()
	if got.status != status || !strings.Contains(got.stderr, message) {
		t.Errorf("result = %d, stderr %q, want %d with %q", got.status, got.stderr, status, message)
	}
}
