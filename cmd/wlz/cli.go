package main

import (
	"context"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/pkgshed/grundzeug/kongrun"
)

// commandLine is the command line grammar of wlz.
type commandLine struct {
	Directory string           `short:"C" name:"directory" placeholder:"DIR" complete:"dirs" help:"Run as if started in DIR."`
	Version   kong.VersionFlag `name:"version" help:"Print the version and quit."`

	Init         initCmd            `cmd:"" help:"Set up .changes and the changelog."`
	New          newCmd             `cmd:"" help:"Record a change in the unreleased directory."`
	Check        checkCmd           `cmd:"" help:"Validate the unreleased changes and the changelog."`
	Batch        batchCmd           `cmd:"" help:"Add the unreleased changes to the changelog."`
	Release      releaseCmd         `cmd:"" help:"Add the unreleased changes, commit, and tag the commit."`
	Render       renderCmd          `cmd:"" help:"Render the releases in the changelog again."`
	Import       importCmd          `cmd:"" help:"Give data blocks to releases without one."`
	Latest       latestCmd          `cmd:"" help:"Print the latest released version."`
	Next         nextCmd            `cmd:"" help:"Print the version that a bump yields."`
	Show         showCmd            `cmd:"" help:"Print the notes of a release from the changelog."`
	Notes        notesCmd           `cmd:"" help:"Render the notes of a release from its data block."`
	Capabilities capabilitiesCmd    `cmd:"" help:"Print the inputs that next and batch take."`
	Offboard     offboardCmd        `cmd:"" help:"Remove wandelzeug from the project."`
	Help         kongrun.Help       `cmd:"" help:"Show the help of a command."`
	Completion   kongrun.Completion `cmd:"" help:"Print a shell completion script."`
}

// bumpExplanation says how bumps work, for the commands that take one.
const bumpExplanation = "A bump starts from the latest stable release in the changelog, or from the baseline, and skips prereleases. While that release is 0.y.z, the bumpStrategy setting adjusts the bump of auto. An explicit bump below the bump that auto picks fails with exit status 6, unless --force applies it anyway."

const description = `Records changes as Markdown files with YAML front matter and adds them to the changelog as releases.

Run "wlz COMMAND --help" for the options and arguments of a command.`

// run runs the command line and returns the exit status. Commands get the
// runtime of wlz as an argument of their Run method, and the context of
// the process if they take one.
func run(ctx context.Context, args []string, rt *runtime) int {
	program := kongrun.Program[commandLine]{
		Description: description,
		Version:     strings.TrimPrefix(programVersion(), "v"),
		Bindings:    []any{rt},
		Parsed:      func(grammar *commandLine) { rt.Directory = grammar.Directory },
		Explainer:   explainer,
	}
	return kongrun.Run(ctx, rt.Runtime, args, program)
}
