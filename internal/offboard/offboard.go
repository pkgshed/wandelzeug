// Package offboard removes wandelzeug from a project with "wlz offboard":
// the .changes directory goes, and with --strip-markers the changelog
// loses its markers and data blocks. The notes and the link definitions
// stay, so the changelog reads as before.
package offboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/project"
)

// PendingWork is recorded work that the .changes directory holds and that
// offboarding deletes.
type PendingWork struct {
	// Changes lists the unreleased change files.
	Changes []string
	// Draft is the draft that "new --edit" kept, or empty.
	Draft string
}

// ChangelogAction says what offboarding does to the changelog.
type ChangelogAction int

const (
	// LeaveChangelog leaves a changelog without markers, or no changelog.
	LeaveChangelog ChangelogAction = iota
	// KeepMarkers leaves the markers of the changelog in place.
	KeepMarkers
	// StripMarkers removes the markers and data blocks of the changelog.
	StripMarkers
)

// ChangelogOutcome is what offboarding does to the changelog. Path and
// Stripped apply only to the actions that touch a changelog.
type ChangelogOutcome struct {
	Action   ChangelogAction
	Path     string
	Stripped changelog.Stripped
}

// Plan is what "wlz offboard" removes and changes.
type Plan struct {
	// ChangesPath is the .changes directory, which goes when nothing but
	// the entries of wandelzeug is in it.
	ChangesPath string
	// Owned are the entries of wandelzeug in .changes, which go.
	Owned []string
	// Others are the names of the entries of other tools in .changes,
	// which stay, and keep the directory with them.
	Others    []string
	Pending   PendingWork
	Changelog ChangelogOutcome
}

// Options are the choices of "wlz offboard" that change what it plans.
type Options struct {
	// StripMarkers removes the markers and data blocks from the changelog.
	StripMarkers bool
}

// holdsWork reports whether a change file holds recorded work. An empty
// change holds none, and a file that does not parse counts as work, so
// that nothing gets lost by accident.
func holdsWork(p *project.Project, path string) (bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	file, err := changes.ParseChangeFile(string(content), p.Config.Kinds)
	if err != nil {
		return true, nil
	}
	_, isEmpty := file.(changes.EmptyChange)
	return !isEmpty, nil
}

// findUnreleasedChanges lists the change files with work in them.
func findUnreleasedChanges(p *project.Project, directory string) ([]string, error) {
	names, err := files.List(directory)
	if err != nil {
		return nil, err
	}
	var withWork []string
	for _, name := range names {
		if !changes.IsFragmentFile(name) {
			continue
		}
		path := filepath.Join(directory, name)
		holds, err := holdsWork(p, path)
		if err != nil {
			return nil, err
		}
		if holds {
			withWork = append(withWork, path)
		}
	}
	return withWork, nil
}

// findPendingWork finds the work that offboarding would delete. Change
// files count only inside .changes, which offboarding deletes.
func findPendingWork(p *project.Project) (PendingWork, error) {
	changes, err := findUnreleasedChanges(p, p.UnreleasedPath())
	if err != nil {
		return PendingWork{}, err
	}
	pending := PendingWork{Changes: changes}
	hasDraft, err := files.Exists(p.DraftPath())
	if err != nil {
		return PendingWork{}, err
	}
	if hasDraft {
		pending.Draft = p.DraftPath()
	}
	return pending, nil
}

// planChangelog plans the changelog. Without --strip-markers, it only notes
// that markers stay, so a changelog with broken markers does not stop the
// offboarding.
func planChangelog(p *project.Project, strip bool) (ChangelogOutcome, error) {
	path := p.ChangelogPath()
	text, found, err := files.ReadOptional(path)
	if err != nil {
		return ChangelogOutcome{}, err
	}
	if !found || !changelog.HasAnyMarker(text) {
		return ChangelogOutcome{Action: LeaveChangelog}, nil
	}
	if !strip {
		return ChangelogOutcome{Action: KeepMarkers, Path: path}, nil
	}
	stripped, err := changelog.StripMarkers(text)
	if err != nil {
		return ChangelogOutcome{}, err
	}
	return ChangelogOutcome{Action: StripMarkers, Path: path, Stripped: stripped}, nil
}

// isOwned reports whether an entry of .changes belongs to wandelzeug: the
// configuration, the unreleased directory, the draft, and the .gitignore
// as "wlz init" wrote it. Other tools share the directory, so every other
// entry, a .gitignore that someone changed included, is theirs.
func isOwned(p *project.Project, name string) (bool, error) {
	switch name {
	case filepath.Base(config.ConfigFile), config.UnreleasedDir, project.DraftFile:
		return true, nil
	case project.GitignoreFile:
		content, _, err := files.ReadOptional(filepath.Join(p.ChangesPath(), name))
		return content == project.GitignoreContent, err
	}
	return false, nil
}

// splitChanges sorts the entries of .changes into those of wandelzeug and
// those of other tools, in the order of their names.
func splitChanges(p *project.Project) (owned, others []string, err error) {
	names, err := files.List(p.ChangesPath())
	if err != nil {
		return nil, nil, err
	}
	for _, name := range names {
		isWandelzeug, err := isOwned(p, name)
		if err != nil {
			return nil, nil, err
		}
		if isWandelzeug {
			owned = append(owned, filepath.Join(p.ChangesPath(), name))
		} else {
			others = append(others, name)
		}
	}
	return owned, others, nil
}

// PlanOffboarding plans the offboarding of a project without changing
// anything.
func PlanOffboarding(p *project.Project, options Options) (Plan, error) {
	pending, err := findPendingWork(p)
	if err != nil {
		return Plan{}, err
	}
	outcome, err := planChangelog(p, options.StripMarkers)
	if err != nil {
		return Plan{}, err
	}
	owned, others, err := splitChanges(p)
	if err != nil {
		return Plan{}, err
	}
	return Plan{ChangesPath: p.ChangesPath(), Owned: owned, Others: others, Pending: pending, Changelog: outcome}, nil
}

// DescribePendingWork describes pending work, such as "2 unreleased
// changes and a draft". It returns "" without pending work. count words
// the number of changes, as plural.Count does, so that the command line
// can paint the number.
func DescribePendingWork(pending PendingWork, count func(count int, noun string) string) string {
	var parts []string
	if len(pending.Changes) > 0 {
		parts = append(parts, count(len(pending.Changes), "unreleased change"))
	}
	if pending.Draft != "" {
		parts = append(parts, "a draft")
	}
	return strings.Join(parts, " and ")
}

// RefusePendingWork refuses to delete recorded work, so that nothing gets
// lost by accident. The message says how to keep the work, and how to
// delete it anyway.
func RefusePendingWork(plan Plan) error {
	pending := DescribePendingWork(plan.Pending, plural.Count)
	if pending == "" {
		return nil
	}
	var ways []string
	if len(plan.Pending.Changes) > 0 {
		ways = append(ways, `release the changes with "wlz batch" or "wlz release"`)
	}
	if plan.Pending.Draft != "" {
		ways = append(ways, `record the draft with "wlz new --resume"`)
	}
	return fmt.Errorf("offboard: %s holds %s. To keep that work, %s first. To delete it, pass --force",
		files.Display(plan.ChangesPath), pending, strings.Join(ways, " and "))
}

// Apply carries out a plan. The changelog comes first, so a failure to
// write it leaves the .changes directory in place.
func Apply(plan Plan) error {
	if plan.Changelog.Action == StripMarkers {
		if err := files.Write(plan.Changelog.Path, plan.Changelog.Stripped.Text); err != nil {
			return err
		}
	}
	for _, path := range plan.Owned {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	if len(plan.Others) > 0 {
		return nil
	}
	return os.Remove(plan.ChangesPath)
}
