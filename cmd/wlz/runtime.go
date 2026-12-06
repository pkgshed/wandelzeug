package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/terminal"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// runtime holds what commands take from the process: the streams, the
// terminal for questions, the clock and the environment. Tests replace it.
type runtime struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader
	// painter paints the text for stdout, and stderrPainter the text for
	// stderr. Each leaves the text plain when its stream is no terminal.
	painter       terminal.Painter
	stderrPainter terminal.Painter
	// stdoutIsTerminal reports whether stdout is a terminal, which gets
	// indented JSON even when NO_COLOR keeps the colours off.
	stdoutIsTerminal bool
	asker            changes.Asker
	now              func() time.Time
	getenv           func(string) string
	// directory is the directory that -C names, or empty.
	directory string
	// command is the command that runs, once the parser knows it. It is
	// the component of the messages of wlz, unless an error names
	// another.
	command string
}

func (rt *runtime) println(line string) {
	fmt.Fprintln(rt.stdout, line)
}

// note prints a note of the command on stderr, such as why it has
// nothing to do.
func (rt *runtime) note(message string) {
	rt.noteLines(message, nil)
}

// noteLines prints a note of the command on stderr with lines that belong
// to it indented below it, such as the problems of a draft.
func (rt *runtime) noteLines(message string, below []string) {
	text := append(strings.Split(message, "\n"), below...)
	for _, line := range messageLines(rt.errorPalette().noteLabel("note:"), rt.command, text) {
		fmt.Fprintln(rt.stderr, line)
	}
}

// printLines prints each line on standard output.
func (rt *runtime) printLines(lines []string) {
	for _, line := range lines {
		rt.println(line)
	}
}

// workingDirectory is the directory that -C names, or the current one.
func (rt *runtime) workingDirectory() string {
	if rt.directory == "" {
		return "."
	}
	return rt.directory
}

// absoluteDirectory is the working directory as an absolute path.
func (rt *runtime) absoluteDirectory() (string, error) {
	return filepath.Abs(rt.workingDirectory())
}

// openProject opens the project at or above the working directory.
func (rt *runtime) openProject() (*project.Project, error) {
	return project.Open(rt.workingDirectory())
}

// today is the date in UTC, for releases without --date. UTC keeps the
// date of a release the same on every machine, whatever its time zone.
func (rt *runtime) today() versions.IsoDate {
	return versions.DateOf(rt.now().UTC())
}

// releaseDate is the date that --date names, or today.
func (rt *runtime) releaseDate(date *dateValue) versions.IsoDate {
	if date == nil {
		return rt.today()
	}
	return date.date
}

// display formats a path for messages.
func display(path string) string {
	return files.Display(path)
}

// version is the version of wandelzeug. Release builds set it through the
// linker, and "go install" records it in the build information.
var version = ""

func programVersion() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || slices.Contains([]string{"", "(devel)"}, info.Main.Version) {
		return "dev"
	}
	return strings.TrimPrefix(info.Main.Version, "v")
}

func defaultRuntime() *runtime {
	return &runtime{
		stdout:           os.Stdout,
		stderr:           os.Stderr,
		stdin:            os.Stdin,
		painter:          terminal.PainterFor(os.Stdout, os.Getenv),
		stderrPainter:    terminal.PainterFor(os.Stderr, os.Getenv),
		stdoutIsTerminal: terminal.IsTerminal(os.Stdout),
		now:              time.Now,
		getenv:           os.Getenv,
	}
}
