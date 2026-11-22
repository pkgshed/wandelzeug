package main

import (
	"errors"
	"fmt"
)

// usageHelp is the help below a mistake in how the command line was used.
const usageHelp = `run "wlz --help" for usage`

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

// describeError describes an error as cargo does: the error behind an
// "error:" label, the problems behind it, and help on how to fix them
// behind a "help:" label.
func describeError(paint palette, err error) []string {
	lines := []string{paint.errorLabel("error:") + " " + paint.commands(err.Error())}
	help := ""
	var reported *reportedError
	if errors.As(err, &reported) {
		for _, found := range reported.problems {
			lines = append(lines, fmt.Sprintf("  %s: %s", paint.path(found.path), paint.commands(found.message)))
		}
		help = reported.help
	}
	if isUsageError(err) {
		help = usageHelp
	}
	if help == "" {
		return lines
	}
	return append(lines, "  "+paint.helpLabel("help:")+" "+paint.commands(help))
}
