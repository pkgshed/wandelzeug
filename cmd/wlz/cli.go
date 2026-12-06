package main

import (
	"errors"
	"fmt"
	"strings"

	konghelp "github.com/0x5a17ed/kong-help"
	"github.com/alecthomas/kong"

	"github.com/pkgshed/wandelzeug/internal/usage"
)

// versionFlag prints the version of wandelzeug and exits.
type versionFlag bool

func (versionFlag) Decode(*kong.DecodeContext) error { return nil }
func (versionFlag) IsBool() bool                     { return true }

// BeforeReset runs as soon as kong meets the flag, so the version prints
// before kong checks the rest of the command line.
func (versionFlag) BeforeReset(app *kong.Kong) error {
	fmt.Fprintln(app.Stdout, strings.TrimPrefix(programVersion(), "v"))
	app.Exit(0)
	return nil
}

// cli is the command line grammar of wlz.
type cli struct {
	Directory string      `short:"C" name:"directory" placeholder:"DIR" complete:"dirs" help:"Run as if started in DIR."`
	Version   versionFlag `name:"version" help:"Print the version and quit."`

	Init         initCmd         `cmd:"" help:"Set up .changes and the changelog."`
	New          newCmd          `cmd:"" help:"Record a change in the unreleased directory."`
	Check        checkCmd        `cmd:"" help:"Validate the unreleased changes and the changelog."`
	Batch        batchCmd        `cmd:"" help:"Add the unreleased changes to the changelog."`
	Release      releaseCmd      `cmd:"" help:"Add the unreleased changes, commit, and tag the commit."`
	Render       renderCmd       `cmd:"" help:"Render the releases in the changelog again."`
	Import       importCmd       `cmd:"" help:"Give data blocks to releases without one."`
	Latest       latestCmd       `cmd:"" help:"Print the latest released version."`
	Next         nextCmd         `cmd:"" help:"Print the version that a bump yields."`
	Show         showCmd         `cmd:"" help:"Print the notes of a release from the changelog."`
	Notes        notesCmd        `cmd:"" help:"Render the notes of a release from its data block."`
	Capabilities capabilitiesCmd `cmd:"" help:"Print the inputs that next and batch take."`
	Offboard     offboardCmd     `cmd:"" help:"Remove wandelzeug from the project."`
	Help         helpCmd         `cmd:"" help:"Show the help of a command."`
	Completion   completionCmd   `cmd:"" help:"Print a shell completion script."`
}

// bumpExplanation says how bumps work, for the commands that take one.
const bumpExplanation = "A bump starts from the latest stable release in the changelog, or from the baseline, and skips prereleases. While that release is 0.y.z, the bumpStrategy setting adjusts the bump of auto. An explicit bump below the bump that auto picks fails with exit status 6, unless --force applies it anyway."

const description = `Records changes as Markdown files with YAML front matter and adds them to the changelog as releases.

Run "wlz COMMAND --help" for the options and arguments of a command.`

// exitRequest unwinds the parser after kong printed help or version
// output. kong hands over the exit status in a callback that must not
// return, and only a panic keeps it from parsing on.
type exitRequest struct {
	status int
}

// newParser builds the parser of the grammar with the streams of the
// runtime.
func newParser(grammar *cli, rt *runtime) (*kong.Kong, error) {
	return kong.New(grammar,
		kong.Name("wlz"),
		kong.Description(description),
		konghelp.Help(),
		kong.Writers(rt.stdout, rt.stderr),
		kong.Exit(func(status int) { panic(exitRequest{status: status}) }),
		kong.Bind(rt),
	)
}

// run runs the command line and returns the exit status.
func run(args []string, rt *runtime) (status int) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}
		request, isExit := recovered.(exitRequest)
		if !isExit {
			panic(recovered)
		}
		status = request.status
	}()

	var grammar cli
	parser, err := newParser(&grammar, rt)
	if err != nil {
		return report(rt, err)
	}
	if len(args) == 0 {
		return report(rt, usage.Errorf("missing command"))
	}

	ctx, err := parser.Parse(args)
	if err != nil {
		rt.command = parsedCommand(err)
		return report(rt, parseFailure(err))
	}
	rt.directory = grammar.Directory
	rt.command = commandOf(ctx)
	return report(rt, ctx.Run(rt))
}

// commandOf names the command that the parser selected, or nothing before
// it selected one.
func commandOf(ctx *kong.Context) string {
	name := ""
	for _, path := range ctx.Path {
		if path.Command != nil {
			name = path.Command.Name
		}
	}
	return name
}

// parseFailure is the error to report for a command line that the parser
// rejected. The parser puts the name of a command in front of the error of
// its Validate method, which the component of the message names already,
// so such an error is reported as the method returned it.
func parseFailure(err error) error {
	var fromValidate *usage.Error
	if errors.As(err, &fromValidate) {
		return fromValidate
	}
	return usageError{err}
}

// parsedCommand names the command that the parser selected before it
// failed, if any.
func parsedCommand(err error) string {
	var parseError *kong.ParseError
	if !errors.As(err, &parseError) || parseError.Context == nil {
		return ""
	}
	return commandOf(parseError.Context)
}

// usageError marks an error of the parser as a mistake in how the command
// line was used.
type usageError struct {
	err error
}

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// isUsageError reports whether an error is a mistake in how the command
// line was used.
func isUsageError(err error) bool {
	var parseError usageError
	return usage.Is(err) || errors.As(err, &parseError)
}

// report prints an error on stderr and returns the exit status: 0 without
// an error, and the status that exitStatus picks otherwise.
func report(rt *runtime, err error) int {
	if err == nil {
		return 0
	}
	for _, line := range describeError(rt.errorPalette(), rt.command, err) {
		fmt.Fprintln(rt.stderr, line)
	}
	return exitStatus(err)
}

// helpCmd shows the help of a command, as "wlz COMMAND --help" does.
type helpCmd struct {
	Command []string `arg:"" optional:"" help:"The command to show the help of."`
}

func (c *helpCmd) Run(rt *runtime) error {
	var grammar cli
	parser, err := newParser(&grammar, rt)
	if err != nil {
		return err
	}
	_, err = parser.Parse(append(c.Command, "--help"))
	return err
}
