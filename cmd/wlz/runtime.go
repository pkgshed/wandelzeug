package main

import (
	"github.com/pkgshed/grundzeug/cliapp"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// runtime holds what commands take from the process: the runtime that the
// programs of pkgshed share, with the streams, the clock and the
// environment, and the terminal for the questions of new. Tests replace
// it.
type runtime struct {
	*cliapp.Runtime
	asker changes.Asker
}

// openProject opens the project at or above the working directory.
func (rt *runtime) openProject() (*project.Project, error) {
	return project.Open(rt.WorkingDirectory())
}

// today is the date in UTC, for releases without --date. UTC keeps the
// date of a release the same on every machine, whatever its time zone.
func (rt *runtime) today() versions.IsoDate {
	return versions.DateOf(rt.Now().UTC())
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
	return cliapp.Version(version)
}

// newRuntime builds the runtime of wlz around the runtime of the process.
// Messages also paint the commands of git that they quote.
func newRuntime(process *cliapp.Runtime) *runtime {
	process.PaintedPrograms = []string{"git"}
	return &runtime{Runtime: process}
}

func defaultRuntime() *runtime {
	return newRuntime(cliapp.NewRuntime("wlz"))
}
