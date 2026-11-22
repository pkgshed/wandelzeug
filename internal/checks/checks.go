// Package checks runs the checks behind "wlz check", including the
// comparison with a git revision.
package checks

import (
	"os"
	"path/filepath"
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

// ChangedFragments lists the change files that the commits on HEAD add,
// modify or rename since HEAD forked from the revision. The paths are
// relative to the project root. Uncommitted files do not count.
func ChangedFragments(p *project.Project, since GitRef) ([]string, error) {
	pathspec, err := filepath.Rel(p.Root, p.UnreleasedPath())
	if err != nil || pathspec == "" {
		pathspec = "."
	}
	// -z separates the names with NUL bytes, so git never quotes them.
	output, err := git.Run(p.Root, "diff", "-z", "--name-only", "--relative", "--diff-filter=AMR", string(since)+"...HEAD", "--", pathspec)
	if err != nil {
		return nil, err
	}

	var paths []string
	for path := range strings.SplitSeq(output, "\x00") {
		if path != "" && changes.IsFragmentFile(filepath.Base(path)) {
			paths = append(paths, path)
		}
	}
	return paths, nil
}
