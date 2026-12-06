package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/problems"
)

// usageHelp is the help below a mistake in how the command line was used.
const usageHelp = `run "wlz --help" for usage`

// The exit statuses of wlz. Orchestrators branch on them, so they stay
// stable.
const (
	exitFailure = 1
	exitUsage   = 2
	// exitNothingToRelease is a batch without notable changes.
	exitNothingToRelease = 3
	// exitStateMismatch is a batch whose change data changed since the
	// state token that it expects.
	exitStateMismatch = 4
	// exitVersionMismatch is a batch that would release another version
	// than the one that it expects.
	exitVersionMismatch = 5
	// exitBelowFloor is an explicit bump below the bump that the
	// unreleased changes need.
	exitBelowFloor = 6
	// exitNoNotes is a version that notes cannot render: one that the
	// changelog lacks, or a release without a data block.
	exitNoNotes = 7
)

// exitStatus is the exit status of a failed command.
func exitStatus(err error) int {
	var (
		nothing         *changelog.NothingToReleaseError
		stateMismatch   *stateMismatchError
		versionMismatch *versionMismatchError
		belowFloor      *changelog.BelowFloorError
		noNotes         *noNotesError
	)
	switch {
	case isUsageError(err):
		return exitUsage
	case errors.As(err, &nothing):
		return exitNothingToRelease
	case errors.As(err, &stateMismatch):
		return exitStateMismatch
	case errors.As(err, &versionMismatch):
		return exitVersionMismatch
	case errors.As(err, &belowFloor):
		return exitBelowFloor
	case errors.As(err, &noNotes):
		return exitNoNotes
	}
	return exitFailure
}

// noNotesError is a version that notes cannot render: one that the
// changelog lacks, or a release without a data block. The help, if any,
// says how to give the release one.
type noNotesError struct {
	message string
	help    string
}

func (e *noNotesError) Error() string { return e.message }
func (e *noNotesError) Help() string  { return e.help }

// replanHelp says how to recover from a batch whose plan went stale.
const replanHelp = `plan again with "wlz next --json", and pass on its state and version`

// stateMismatchError is a batch whose change data no longer matches the
// state token that it expects.
type stateMismatchError struct {
	expected string
	found    string
}

func (e *stateMismatchError) Error() string {
	return fmt.Sprintf("the change data changed since the plan, the state is %s instead of %s", e.found, e.expected)
}

func (e *stateMismatchError) Help() string { return replanHelp }

// versionMismatchError is a batch that would release another version than
// the one that it expects.
type versionMismatchError struct {
	expected string
	found    string
}

func (e *versionMismatchError) Error() string {
	return fmt.Sprintf("the release would be %s instead of %s", e.found, e.expected)
}

func (e *versionMismatchError) Help() string { return replanHelp }

// withFloorHelp adds help to an error about a bump below the floor, which
// says what the command takes instead.
func withFloorHelp(err error, help string) error {
	var belowFloor *changelog.BelowFloorError
	if !errors.As(err, &belowFloor) {
		return err
	}
	return &reportedError{err: err, help: help}
}

// problem is something wrong in a file, which a command found.
type problem struct {
	path    string
	message string
}

// reportedError is an error with what the command line prints below it:
// the problems behind the error, and help on how to fix them. Both are
// optional.
type reportedError struct {
	err      error
	problems []problem
	help     string
}

func (e *reportedError) Error() string { return e.err.Error() }
func (e *reportedError) Unwrap() error { return e.err }
func (e *reportedError) Help() string  { return e.help }

// helpingError is an error that says how to fix it, such as a
// configuration under its old name.
type helpingError interface {
	error
	Help() string
}

// componentError is an error that names the part of wlz that reports it,
// when that part is not the command that runs, such as the tag helper.
type componentError interface {
	error
	Component() string
}

// componentOf names the part of wlz that reports an error: the outermost
// error in the chain that names its component, or else the command that
// runs. Before the parser knows the command, there is none.
func componentOf(err error, command string) string {
	var named componentError
	if errors.As(err, &named) {
		return named.Component()
	}
	return command
}

// messagePrefix starts each message of wlz on stderr. git, the tag helper,
// and the editor write there too, and so does freigabezeug when it runs
// wlz, so the prefix tells the messages of wlz from theirs.
const messagePrefix = "wlz: "

// labelled formats the first line of a message of wlz on stderr: the
// prefix, the label, and the component in front of the text.
func labelled(label, component, text string) string {
	if component == "" {
		return messagePrefix + label + " " + text
	}
	return messagePrefix + label + " " + component + ": " + text
}

// messageLines formats a message of wlz on stderr: its first line behind
// the prefix, the label, and the component, and each further line
// indented below it. So every line that wlz writes there either starts
// with the prefix or belongs to the message above it.
func messageLines(label, component string, text []string) []string {
	lines := []string{labelled(label, component, text[0])}
	for _, line := range text[1:] {
		lines = append(lines, "  "+line)
	}
	return lines
}

// problemsOf splits an error into its message and the problems that it
// lists, one per line below the message. A file with problems counts them
// in the message, as check does.
func problemsOf(err error) (string, []problem) {
	var reported *reportedError
	if errors.As(err, &reported) {
		return err.Error(), reported.problems
	}
	var inFile *problems.Error
	if errors.As(err, &inFile) {
		listed := make([]problem, len(inFile.Problems))
		for index, message := range inFile.Problems {
			listed[index] = problem{path: inFile.Path, message: message}
		}
		return plural.Count(len(listed), "problem"), listed
	}
	return err.Error(), nil
}

// describeError describes an error as cargo does: the error behind an
// "error:" label and its component, the problems behind it, and help on
// how to fix them behind a "help:" label.
func describeError(paint palette, command string, err error) []string {
	message, listed := problemsOf(err)
	var text []string
	for line := range strings.SplitSeq(message, "\n") {
		text = append(text, paint.commands(line))
	}
	lines := messageLines(paint.errorLabel("error:"), componentOf(err, command), text)
	for _, found := range listed {
		lines = append(lines, fmt.Sprintf("  %s: %s", paint.path(found.path), paint.commands(found.message)))
	}
	help := ""
	var helping helpingError
	if errors.As(err, &helping) {
		help = helping.Help()
	}
	if isUsageError(err) {
		help = usageHelp
	}
	if help == "" {
		return lines
	}
	return append(lines, "  "+paint.helpLabel("help:")+" "+paint.commands(help))
}
