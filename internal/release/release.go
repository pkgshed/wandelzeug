// Package release releases with "wlz release": the release goes into the
// changelog, gets a commit of its own, and the tag helper tags that
// commit. wandelzeug checks the files of the release and the tag first,
// and so may the tag helper, so nothing changes when a check fails.
package release

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/git"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/templates"
)

// releasePaths are the paths that the release commit holds, relative to
// the project root.
func releasePaths(p *project.Project, plan changelog.ReleasePlan) []string {
	paths := []string{p.ChangelogPath(), p.UnreleasedPath()}
	for _, update := range plan.Updates {
		paths = append(paths, update.Path)
	}
	relative := make([]string, len(paths))
	for index, path := range paths {
		if rel, err := filepath.Rel(p.Root, path); err == nil {
			relative[index] = rel
		} else {
			relative[index] = path
		}
	}
	return relative
}

// checkReleaseFiles checks that the files of the release hold no
// uncommitted changes, so the release commit holds only what the release
// writes. Untracked files and the rest of the repository do not count.
func checkReleaseFiles(p *project.Project, plan changelog.ReleasePlan) error {
	args := append([]string{"status", "--porcelain", "--untracked-files=no", "--"}, releasePaths(p, plan)...)
	status, err := git.Run(p.Root, args...)
	if err != nil {
		return err
	}
	var changed []string
	for line := range strings.SplitSeq(status, "\n") {
		if strings.TrimSpace(line) != "" && len(line) > 3 {
			changed = append(changed, line[3:])
		}
	}
	if len(changed) > 0 {
		return fmt.Errorf("commit or undo the changes to %s first", strings.Join(changed, ", "))
	}
	return nil
}

// checkTagIsNew checks that the tag of the release does not exist yet.
func checkTagIsNew(p *project.Project, plan changelog.ReleasePlan) error {
	tag := plan.Values.Tag
	if git.Succeeds(p.Root, "rev-parse", "--verify", "--quiet", "refs/tags/"+tag) {
		return fmt.Errorf("the tag %s exists already", tag)
	}
	return nil
}

// tagValues are the values of the tag helper. The release commit only
// exists for the create step, and the bump only when the release came
// from one.
func tagValues(p *project.Project, plan changelog.ReleasePlan, messageFile, commit string) templates.View {
	view := plan.Values.View()
	if plan.Bump != "" {
		view["bump"] = string(plan.Bump)
	}
	view["root"] = p.Root
	view["message"] = plan.TagMessage
	view["messageFile"] = messageFile
	if commit != "" {
		view["commit"] = commit
	}
	return view
}

func renderArguments(args []*templates.Template, values templates.View) []string {
	rendered := make([]string, len(args))
	for index, arg := range args {
		rendered[index] = arg.Render(values)
	}
	return rendered
}

// TagHelperError is a step of the tag helper that failed, such as check or
// create. The tag helper is a program of the project that wandelzeug runs
// as a part of its own, so the error names the tag helper as its
// component instead of the command that runs it.
type TagHelperError struct {
	Step string
	Err  error
}

func (e *TagHelperError) Error() string     { return e.Step + ": " + e.Err.Error() }
func (e *TagHelperError) Unwrap() error     { return e.Err }
func (e *TagHelperError) Component() string { return "tag helper" }

// UntaggedError is a release commit that the create step of the tag
// helper failed to tag. The help says how to tag the commit by hand.
type UntaggedError struct {
	Err         error
	Commit      string
	MessageFile string
	// Command is the create step as a shell command line.
	Command string
}

func (e *UntaggedError) Error() string { return e.Err.Error() }
func (e *UntaggedError) Unwrap() error { return e.Err }

func (e *UntaggedError) Help() string {
	return fmt.Sprintf("the release commit %s stays untagged, and the tag message stays in %s. Fix the problem, then tag the commit, for example with: %s", e.Commit, e.MessageFile, e.Command)
}

// runStep runs a step of the tag helper in the project root, without a
// shell, with its environment variables on top of those of wandelzeug.
func runStep(p *project.Project, step string, args []*templates.Template, values templates.View) error {
	command := renderArguments(args, values)
	program := exec.Command(command[0], command[1:]...)
	program.Dir = p.Root
	program.Stdin = os.Stdin
	program.Stdout = os.Stdout
	program.Stderr = os.Stderr
	program.Env = os.Environ()
	for _, variable := range p.Templates.TagHelper.Env {
		program.Env = append(program.Env, variable.Name+"="+variable.Value.Render(values))
	}

	err := program.Run()
	var exitError *exec.ExitError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &exitError):
		reason := fmt.Errorf("%s exited with status %d", jsontext.Quote(command[0]), exitError.ExitCode())
		return &TagHelperError{Step: step, Err: reason}
	}
	return &TagHelperError{Step: step, Err: fmt.Errorf("run %s: %w", jsontext.Quote(command[0]), err)}
}

// runChecks runs the checks of wandelzeug, then the check step of the tag
// helper if there is one.
func runChecks(p *project.Project, plan changelog.ReleasePlan, messageFile string) error {
	if err := checkReleaseFiles(p, plan); err != nil {
		return err
	}
	if err := checkTagIsNew(p, plan); err != nil {
		return err
	}
	check := p.Templates.TagHelper.Check
	if check == nil {
		return nil
	}
	return runStep(p, "check", check, tagValues(p, plan, messageFile, ""))
}

// writeMessageFile writes the tag message to a file of its own, for the
// {{messageFile}} value.
func writeMessageFile(plan changelog.ReleasePlan) (string, error) {
	directory, err := os.MkdirTemp("", "wlz-release-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(directory, "message.txt")
	return path, os.WriteFile(path, []byte(plan.TagMessage+"\n"), 0o644)
}

func removeMessageFile(path string) {
	_ = os.RemoveAll(filepath.Dir(path))
}

// Check checks a release as "wlz release" would, without changing anything.
func Check(p *project.Project, plan changelog.ReleasePlan) error {
	messageFile, err := writeMessageFile(plan)
	defer removeMessageFile(messageFile)
	if err != nil {
		return err
	}
	return runChecks(p, plan, messageFile)
}

// commit is the release commit, in full for the tag helper and abbreviated
// for messages.
type commit struct {
	hash  string
	short string
}

// commitRelease commits the changelog, the removed change files and the
// replaced files of a release.
func commitRelease(p *project.Project, plan changelog.ReleasePlan) (commit, error) {
	args := append([]string{"commit", "--quiet", "--message", "release " + plan.Values.Version, "--"}, releasePaths(p, plan)...)
	if _, err := git.Run(p.Root, args...); err != nil {
		return commit{}, err
	}
	hash, err := git.Run(p.Root, "rev-parse", "HEAD")
	if err != nil {
		return commit{}, err
	}
	hash = strings.TrimSpace(hash)
	short, err := git.Run(p.Root, "rev-parse", "--short", hash)
	if err != nil {
		return commit{}, err
	}
	return commit{hash: hash, short: strings.TrimSpace(short)}, nil
}

var shellSafe = regexp.MustCompile(`^[\w@%+=:,./-]+$`)

// shellQuote quotes an argument for a POSIX shell when it holds more than
// safe characters.
func shellQuote(arg string) string {
	if shellSafe.MatchString(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// Result is what "wlz release" did.
type Result struct {
	Name string
	// Commit is the abbreviated hash of the release commit.
	Commit string
}

// ReleaseAndTag writes a planned release, commits it, and tags the commit.
// The checks run before anything changes. When the create step fails after
// the commit, the error names the commit, keeps the tag message, and shows
// the command to try again.
func ReleaseAndTag(p *project.Project, plan changelog.ReleasePlan) (Result, error) {
	messageFile, err := writeMessageFile(plan)
	if err == nil {
		err = runChecks(p, plan, messageFile)
	}
	if err != nil {
		removeMessageFile(messageFile)
		return Result{}, err
	}

	if err := changelog.WriteRelease(plan); err != nil {
		return Result{}, err
	}
	if err := changelog.RemoveChangeFiles(plan); err != nil {
		return Result{}, err
	}
	released, err := commitRelease(p, plan)
	if err != nil {
		return Result{}, err
	}

	values := tagValues(p, plan, messageFile, released.hash)
	create := p.Templates.TagHelper.Create
	if err := runStep(p, "create", create, values); err != nil {
		quoted := make([]string, 0, len(create))
		for _, arg := range renderArguments(create, values) {
			quoted = append(quoted, shellQuote(arg))
		}
		return Result{}, &UntaggedError{
			Err:         err,
			Commit:      released.short,
			MessageFile: messageFile,
			Command:     strings.Join(quoted, " "),
		}
	}
	removeMessageFile(messageFile)
	return Result{Name: plan.Values.Version, Commit: released.short}, nil
}
