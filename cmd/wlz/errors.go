package main

import (
	"errors"
	"fmt"

	"github.com/pkgshed/grundzeug/cliapp"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/problems"
)

// The exit statuses of wlz besides those that every program shares:
// cliapp.ExitFailure for any other failure, and cliapp.ExitUsage for a mistake
// in the command line. Orchestrators branch on them, so they stay stable.
const (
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
	case cliapp.IsUsage(err):
		return cliapp.ExitUsage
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
	return cliapp.ExitFailure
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

// problemLines lists the problems behind an error, one line each after
// the path of its file: those that a command found, such as check, and
// those of a file, such as the marker problems of the changelog.
func problemLines(paint cliapp.Palette, err error) []string {
	if reported, ok := errors.AsType[*reportedError](err); ok {
		lines := make([]string, len(reported.problems))
		for index, found := range reported.problems {
			lines[index] = paint.Literal(display(found.path)) + ": " + paint.Commands(found.message)
		}
		return lines
	}
	if inFile, ok := errors.AsType[*problems.Error](err); ok {
		lines := make([]string, len(inFile.Problems))
		for index, message := range inFile.Problems {
			lines[index] = paint.Literal(inFile.Path) + ": " + paint.Commands(message)
		}
		return lines
	}
	return nil
}

// explainer is what wlz knows about its errors, which their messages need:
// its exit statuses, and the problems behind an error. wlz lists every
// problem, as check finds them.
var explainer = cliapp.Explainer{
	ExitStatus: exitStatus,
	Problems:   problemLines,
}
