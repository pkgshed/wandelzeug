//go:build unix

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
)

// escapeSequences match the control sequences, such as colours and cursor
// moves, that the questions draw with.
var escapeSequences = regexp.MustCompile("\x1b(?:\\[[0-?]*[ -/]*[@-~]|\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|[@-Z\\\\-_])")

// Keys as a terminal sends them.
const (
	keyDown      = "\x1b[B"
	keyEnter     = "\r"
	keyInterrupt = "\x03"
	keyBackspace = "\x7f"
)

// patience is how long a test waits for a question before it fails with
// the screen so far.
const patience = 10 * time.Second

// bodyPlaceholder is the placeholder of the question for the body of a
// change. A test waits for it, not for the title "Change": the list of
// kinds holds "Changed" and draws itself again after each key, so a wait
// for the title can return while the list still reads the keys, which then
// get lost.
const bodyPlaceholder = "Support for TOML config"

// terminalRun is a run of wlz in a pseudo-terminal, which waits for each
// question before it answers.
type terminalRun struct {
	t        *testing.T
	terminal *os.File
	command  *exec.Cmd

	mu       sync.Mutex
	output   bytes.Buffer
	closed   bool
	consumed int
	// scanned is how far the run looked for queries in the output.
	scanned int
}

// terminalQuery is a query that the questions send to learn about the
// terminal, with the answer of a terminal on a black background. A
// pseudo-terminal does not answer, so without these answers each run waits
// seconds and loses the keys that the tests type meanwhile.
type terminalQuery struct {
	query  string
	answer string
}

var terminalQueries = []terminalQuery{
	{query: "\x1b]11;?", answer: "\x1b]11;rgb:0000/0000/0000\x1b\\"},
	{query: "\x1b[6n", answer: "\x1b[1;1R"},
}

func runInTerminal(t *testing.T, directory string, args ...string) *terminalRun {
	t.Helper()
	command := exec.Command(os.Args[0], args...)
	command.Dir = directory
	command.Env = append(os.Environ(), runAsWlz+"=1", "VISUAL=", "EDITOR=", "NO_COLOR=1", "TERM=xterm-256color")
	terminal, err := pty.StartWithSize(command, &pty.Winsize{Cols: 100, Rows: 40})
	if err != nil {
		t.Fatal(err)
	}

	session := &terminalRun{t: t, terminal: terminal, command: command}
	go session.collect()
	t.Cleanup(func() {
		_ = command.Process.Kill()
		_ = terminal.Close()
	})
	return session
}

// collect copies the output of the terminal until it closes, and answers
// the queries in it as a terminal would.
func (r *terminalRun) collect() {
	buffer := make([]byte, 4096)
	for {
		count, err := r.terminal.Read(buffer)
		r.mu.Lock()
		r.output.Write(buffer[:count])
		if err != nil {
			r.closed = true
		}
		answers := r.pendingAnswers()
		r.mu.Unlock()
		_, _ = io.WriteString(r.terminal, answers)
		if err != nil {
			return
		}
	}
}

// pendingAnswers returns the answers to the queries that the output holds
// since the last call, in the order of the queries, as a terminal answers
// them. The caller holds the lock.
func (r *terminalRun) pendingAnswers() string {
	var answers strings.Builder
	output := r.output.String()
	for {
		next, found := r.nextQuery(output[r.scanned:])
		if !found {
			return answers.String()
		}
		answers.WriteString(next.query.answer)
		r.scanned += next.end
	}
}

// foundQuery is a query in the output and the offset after it.
type foundQuery struct {
	query terminalQuery
	end   int
}

// nextQuery finds the first query in the output.
func (r *terminalRun) nextQuery(output string) (foundQuery, bool) {
	var first foundQuery
	firstIndex := -1
	for _, query := range terminalQueries {
		index := strings.Index(output, query.query)
		if index >= 0 && (firstIndex < 0 || index < firstIndex) {
			firstIndex = index
			first = foundQuery{query: query, end: index + len(query.query)}
		}
	}
	return first, firstIndex >= 0
}

// screen returns the output so far, without control sequences.
func (r *terminalRun) screen() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return escapeSequences.ReplaceAllString(r.output.String(), "")
}

// waitFor waits until the output after the previous match holds the text.
// The questions redraw themselves after every key, so a match moves on
// past what it found, and an earlier drawing never answers a later wait.
func (r *terminalRun) waitFor(text string) {
	r.t.Helper()
	deadline := time.Now().Add(patience)
	for time.Now().Before(deadline) {
		screen := r.screen()
		if index := strings.Index(screen[min(r.consumed, len(screen)):], text); index >= 0 {
			r.consumed += index + len(text)
			return
		}
		r.mu.Lock()
		closed := r.closed
		r.mu.Unlock()
		if closed {
			r.t.Fatalf("wlz ended without printing %q:\n%s", text, screen)
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.t.Fatalf("waited %s in vain for %q:\n%s", patience, text, r.screen())
}

func (r *terminalRun) typeKeys(keys string) {
	r.t.Helper()
	if _, err := io.WriteString(r.terminal, keys); err != nil {
		r.t.Fatal(err)
	}
}

// exitStatus waits for wlz to end and returns its exit status. A run that
// waits for an answer that never comes fails after the patience.
func (r *terminalRun) exitStatus() int {
	r.t.Helper()
	done := make(chan error, 1)
	go func() { done <- r.command.Wait() }()

	var err error
	select {
	case err = <-done:
	case <-time.After(patience):
		r.t.Fatalf("wlz did not end within %s:\n%s", patience, r.screen())
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		return exitError.ExitCode()
	}
	if err != nil {
		r.t.Fatal(err)
	}
	return 0
}

func (w *workspace) createdFromScreen(screen string) string {
	w.t.Helper()
	match := regexp.MustCompile(`created (\S+\.md)`).FindStringSubmatch(screen)
	if match == nil {
		w.t.Fatalf("no created path in:\n%s", screen)
	}
	return w.read(match[1])
}

func TestABareNewAsksForTheKindTheBodyAndWhetherAFixBreaks(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	session := runInTerminal(t, w.root, "new")
	session.waitFor("Kind")
	session.waitFor("No notable change")
	session.typeKeys(strings.Repeat(keyDown, 4) + keyEnter)
	session.waitFor(bodyPlaceholder)
	session.typeKeys("Crash on start" + keyEnter)
	session.waitFor("Breaking change?")
	session.typeKeys("y")

	if status := session.exitStatus(); status != 0 {
		t.Fatalf("status %d:\n%s", status, session.screen())
	}
	if !strings.Contains(masked(session.screen()), "created .changes/unreleased/001-<id>-fixed-crash-on-start.md") {
		t.Errorf("screen:\n%s", session.screen())
	}
	if text := w.createdFromScreen(session.screen()); text != "---\nkind: Fixed\nbreaking: true\n---\n* Crash on start\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestTheBreakingQuestionDefaultsToNo(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	session := runInTerminal(t, w.root, "new", "--kind", "Changed", "--body", "* Format")
	session.waitFor("Breaking change?")
	session.typeKeys(keyEnter)

	if status := session.exitStatus(); status != 0 {
		t.Fatalf("status %d:\n%s", status, session.screen())
	}
	if text := w.createdFromScreen(session.screen()); text != "---\nkind: Changed\n---\n* Format\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestAKindThatNeverBreaksAsksNoBreakingQuestionInATerminal(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	session := runInTerminal(t, w.root, "new")
	session.waitFor("No notable change")
	session.typeKeys(keyEnter)
	session.waitFor(bodyPlaceholder)
	session.typeKeys("Support for TOML config" + keyEnter)

	if status := session.exitStatus(); status != 0 {
		t.Fatalf("status %d:\n%s", status, session.screen())
	}
	if strings.Contains(session.screen(), "Breaking change?") {
		t.Errorf("screen:\n%s", session.screen())
	}
	if text := w.createdFromScreen(session.screen()); text != "---\nkind: Added\n---\n* Support for TOML config\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestNoNotableChangeRecordsAnEmptyChangeWithItsReasonInATerminal(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	session := runInTerminal(t, w.root, "new")
	session.waitFor("No notable change")
	session.typeKeys(strings.Repeat(keyDown, 6) + keyEnter)
	session.waitFor("Reason (optional)")
	session.typeKeys("CI only" + keyEnter)

	if status := session.exitStatus(); status != 0 {
		t.Fatalf("status %d:\n%s", status, session.screen())
	}
	if !strings.Contains(masked(session.screen()), "created .changes/unreleased/001-<id>-empty.md") {
		t.Errorf("screen:\n%s", session.screen())
	}
	if text := w.createdFromScreen(session.screen()); text != "---\nempty: true\n---\nCI only\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestContentOptionsLeaveNoNotableChangeOutAndCtrlCCancels(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	session := runInTerminal(t, w.root, "new", "--body", "* Feature")
	session.waitFor("Security")
	if strings.Contains(session.screen(), "No notable change") {
		t.Errorf("screen:\n%s", session.screen())
	}
	session.typeKeys(keyInterrupt)

	if status := session.exitStatus(); status != 1 {
		t.Errorf("status = %d, want 1:\n%s", status, session.screen())
	}
	if !strings.Contains(session.screen(), "new: cancelled, nothing recorded") {
		t.Errorf("screen:\n%s", session.screen())
	}
}

func TestAnExtraFieldAsksAgainUntilItsAnswerFits(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	w.write(".changes/wandelzeug.yaml", prFieldConfig)
	session := runInTerminal(t, w.root, "new", "--kind", "Added", "--body", "* Feature")
	session.waitFor("Pull request number")
	session.typeKeys("abc" + keyEnter)
	session.waitFor("expects an integer")
	session.typeKeys(strings.Repeat(keyBackspace, 3) + "#42" + keyEnter)

	if status := session.exitStatus(); status != 0 {
		t.Fatalf("status %d:\n%s", status, session.screen())
	}
	if text := w.createdFromScreen(session.screen()); text != "---\nkind: Added\npr: 42\n---\n* Feature\n" {
		t.Errorf("change file = %q", text)
	}
}

func TestATerminationSignalEndsAnOpenQuestion(t *testing.T) {
	w := newWorkspace(t)
	w.mustRun("init")
	session := runInTerminal(t, w.root, "new", "--body", "* Feature")
	session.waitFor("Security")
	if err := session.command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}

	if status := session.exitStatus(); status != 1 {
		t.Errorf("status = %d, want 1:\n%s", status, session.screen())
	}
	if !strings.Contains(session.screen(), "wlz: error: new: cancelled, nothing recorded") {
		t.Errorf("screen:\n%s", session.screen())
	}
	if files := w.unreleasedFiles(); !slices.Equal(files, []string{".gitkeep"}) {
		t.Errorf("unreleased files = %q, want none besides .gitkeep", files)
	}
}
