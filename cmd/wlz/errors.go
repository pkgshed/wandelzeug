package main

import (
	"errors"
	"fmt"

	"github.com/pkgshed/wandelzeug/internal/changelog"
)

// usageHelp is the help below a mistake in how the command line was used.
const usageHelp = `run "wlz --help" for usage`

// The exit statuses of wlz. Orchestrators branch on them, so they stay
// stable.
const (
	exitFailure = 1
	exitUsage   = 2
	// exitBelowFloor is an explicit bump below the bump that the
	// unreleased changes need.
	exitBelowFloor = 6
)

// exitStatus is the exit status of a failed command.
func exitStatus(err error) int {
	var belowFloor *changelog.BelowFloorError
	switch {
	case isUsageError(err):
		return exitUsage
	case errors.As(err, &belowFloor):
		return exitBelowFloor
	}
	return exitFailure
}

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

// describeError describes an error as cargo does: the error behind an
// "error:" label, the problems behind it, and help on how to fix them
// behind a "help:" label.
func describeError(paint palette, err error) []string {
	lines := []string{paint.errorLabel("error:") + " " + paint.commands(err.Error())}
	var reported *reportedError
	if errors.As(err, &reported) {
		for _, found := range reported.problems {
			lines = append(lines, fmt.Sprintf("  %s: %s", paint.path(found.path), paint.commands(found.message)))
		}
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
