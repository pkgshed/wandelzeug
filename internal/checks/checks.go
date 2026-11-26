// Package checks runs the checks behind "wlz check", including the
// comparison with a git revision.
package checks

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/git"
	"github.com/pkgshed/wandelzeug/internal/project"
)

// Problem is a problem that "wlz check" found in a file.
type Problem struct {
	Path    string
	Message string
}

// Report is what "wlz check" found in the unreleased directory and the
// changelog.
type Report struct {
	// Changes counts the change files that hold a change, or fail to parse.
	Changes int
	// EmptyChanges counts the empty changes.
	EmptyChanges int
	Problems     []Problem
}

// inspectFragment checks a change file. It reports whether the file holds
// an empty change, which has no fields, so the extra fields leave it alone.
func inspectFragment(p *project.Project, path string) (bool, []Problem, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return false, nil, err
	}
	file, err := changes.ParseChangeFile(string(content), p.Config.Kinds)
	if err != nil {
		return false, []Problem{{Path: path, Message: err.Error()}}, nil
	}
	change, isChange := file.(changes.Change)
	if !isChange {
		return true, nil, nil
	}

	_, messages := changes.ApplyExtraFields(p.Config.ExtraFields, change.Metadata)
	problems := make([]Problem, len(messages))
	for index, message := range messages {
		problems[index] = Problem{Path: path, Message: message}
	}
	return false, problems, nil
}

func inspectChangelog(p *project.Project) ([]Problem, error) {
	path := p.ChangelogPath()
	text, found, err := files.ReadOptional(path)
	if err != nil {
		return nil, err
	}
	if !found {
		return []Problem{{Path: path, Message: changelog.MissingChangelog}}, nil
	}

	document, messages := changelog.Parse(text)
	if len(messages) == 0 {
		messages = changelog.ReleaseDataProblems(p, document)
	}
	problems := make([]Problem, len(messages))
	for index, message := range messages {
		problems[index] = Problem{Path: path, Message: message}
	}
	return problems, nil
}

// Run validates every unreleased change file against the configured kinds
// and extra fields, and the markers and data blocks of the changelog.
// Unlike batch, it reports every problem instead of stopping at the first.
func Run(p *project.Project) (Report, error) {
	directory := p.UnreleasedPath()
	names, err := files.List(directory)
	if err != nil {
		return Report{}, err
	}

	var report Report
	for _, name := range names {
		if !changes.IsFragmentFile(name) {
			continue
		}
		empty, problems, err := inspectFragment(p, filepath.Join(directory, name))
		if err != nil {
			return Report{}, err
		}
		if empty {
			report.EmptyChanges++
		} else {
			report.Changes++
		}
		report.Problems = append(report.Problems, problems...)
	}

	changelogProblems, err := inspectChangelog(p)
	if err != nil {
		return Report{}, err
	}
	report.Problems = append(report.Problems, changelogProblems...)
	return report, nil
}

// GitRef is a git revision that cannot be mistaken for a command line
// option.
type GitRef string

// ParseGitRef parses a git revision. It rejects a leading "-", which git
// would read as an option.
func ParseGitRef(text string) (GitRef, bool) {
	isOptionLike := strings.HasPrefix(text, "-")
	if text == "" || isOptionLike {
		return "", false
	}
	return GitRef(text), true
}

// UnresolvedRefError is a revision for --since that git cannot resolve.
type UnresolvedRefError struct {
	Ref GitRef
	Err error
}

func (e *UnresolvedRefError) Error() string {
	return fmt.Sprintf("check --since: resolve %s: %v", e.Ref, e.Err)
}

func (e *UnresolvedRefError) Unwrap() error { return e.Err }

// Help says what usually keeps a revision from resolving.
func (e *UnresolvedRefError) Help() string {
	return "name a revision that exists here, and fetch its history, as with fetch-depth: 0 in actions/checkout"
}

// NoMergeBaseError is a revision for --since that shares no history with
// HEAD, so nothing tells where HEAD forked from it.
type NoMergeBaseError struct {
	Ref GitRef
}

func (e *NoMergeBaseError) Error() string {
	return fmt.Sprintf("check --since: %s and HEAD share no history", e.Ref)
}

// Help says what usually hides the shared history.
func (e *NoMergeBaseError) Help() string {
	return "fetch the full history, as with fetch-depth: 0 in actions/checkout"
}

// MergeBase returns the commit where HEAD forked from the revision, which
// "check --since" compares with, as "git diff REF...HEAD" does. A revision
// that does not resolve fails with an *UnresolvedRefError, and one without
// shared history with a *NoMergeBaseError. Neither falls back to the
// working tree.
func MergeBase(p *project.Project, since GitRef) (string, error) {
	output, err := git.Run(p.Root, "merge-base", string(since), "HEAD")
	var gitError *git.Error
	if errors.As(err, &gitError) && gitError.ExitCode == 1 {
		// merge-base exits with status 1 and says nothing when the
		// commits share no history.
		return "", &NoMergeBaseError{Ref: since}
	}
	if err != nil {
		return "", &UnresolvedRefError{Ref: since, Err: err}
	}
	return strings.TrimSpace(output), nil
}

// unreleasedPathspec is the unreleased directory relative to the project
// root, which limits the diffs to the change files.
func unreleasedPathspec(p *project.Project) string {
	pathspec, err := filepath.Rel(p.Root, p.UnreleasedPath())
	if err != nil || pathspec == "" {
		return "."
	}
	return filepath.ToSlash(pathspec)
}

// diffNames lists the paths that the commits from the base to HEAD change
// as the filter says, relative to the project root.
func diffNames(p *project.Project, base, filter, pathspec string) ([]string, error) {
	// -z separates the names with NUL bytes, so git never quotes them.
	output, err := git.Run(p.Root, "diff", "-z", "--name-only", "--relative", "--diff-filter="+filter, base, "HEAD", "--", pathspec)
	if err != nil {
		return nil, err
	}
	var paths []string
	for path := range strings.SplitSeq(output, "\x00") {
		if path != "" {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

// fragmentNames lists the change files that the commits from the base to
// HEAD change as the filter says.
func fragmentNames(p *project.Project, base, filter string) ([]string, error) {
	paths, err := diffNames(p, base, filter, unreleasedPathspec(p))
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(paths, func(path string) bool { return !changes.IsFragmentFile(filepath.Base(path)) }), nil
}

// ChangedFragments lists the change files that the commits on HEAD add,
// modify or rename since the merge base. The paths are relative to the
// project root. Uncommitted files do not count.
func ChangedFragments(p *project.Project, base string) ([]string, error) {
	return fragmentNames(p, base, "AMR")
}
