package main

import (
	"fmt"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/checks"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/project"
)

type checkCmd struct {
	Since *gitRefValue `placeholder:"REF" help:"Also require a change file that the commits since HEAD forked from REF add or modify, or a release of exactly the change files that they delete."`
}

func (checkCmd) Help() string {
	return "Checks every unreleased change against the configured kinds and extra fields, and the markers in the changelog. With --since, a range that deletes change files and adds releases whose data blocks hold exactly their entries passes as a release diff, as a release branch of a bot does. It compares with the commit where HEAD forked from REF and only reads git."
}

// recordHelp says how to fix a branch without a change file.
const recordHelp = `record one with "wlz new", or an empty one with "wlz new --empty"`

// sinceCheck is what --since found: problems with help on how to fix them,
// and the release diff that passed, if any.
type sinceCheck struct {
	problems []problem
	help     string
	release  checks.ReleaseDiff
}

// checkSince checks the range since the ref of --since. It needs a change
// file that the range adds or modifies, or a release diff whose new
// releases hold exactly the entries of the change files that it deletes.
func (c *checkCmd) checkSince(p *project.Project) (sinceCheck, error) {
	if c.Since == nil {
		return sinceCheck{}, nil
	}
	base, err := checks.MergeBase(p, c.Since.ref)
	if err != nil {
		return sinceCheck{}, err
	}
	changed, err := checks.ChangedFragments(p, base)
	if err != nil || len(changed) > 0 {
		return sinceCheck{}, err
	}
	diff, err := checks.FindReleaseDiff(p, base)
	if err != nil {
		return sinceCheck{}, err
	}
	if !diff.IsRelease() {
		message := fmt.Sprintf("no change file added or modified since %s", c.Since.ref)
		return sinceCheck{problems: []problem{{path: p.UnreleasedPath(), message: message}}, help: recordHelp}, nil
	}

	found := sinceCheck{release: diff}
	for _, releaseProblem := range diff.Problems {
		found.problems = append(found.problems, problem{path: releaseProblem.Path, message: releaseProblem.Message})
	}
	return found, nil
}

func (c *checkCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	report, err := checks.Run(p)
	if err != nil {
		return err
	}

	var problems []problem
	for _, found := range report.Problems {
		problems = append(problems, problem{path: found.Path, message: found.Message})
	}
	since, err := c.checkSince(p)
	if err != nil {
		return err
	}
	problems = append(problems, since.problems...)
	if len(problems) > 0 {
		summary := fmt.Errorf("check: %s", plural.Count(len(problems), "problem"))
		return &reportedError{err: summary, problems: problems, help: since.help}
	}

	paint := rt.palette()
	empty := ""
	if report.EmptyChanges > 0 {
		empty = " and " + paint.count(report.EmptyChanges, "empty change")
	}
	rt.println(paint.success("checked") + " " + paint.count(report.Changes, "change") + empty)
	if since.release.IsRelease() {
		names := make([]string, len(since.release.Releases))
		for index, name := range since.release.Releases {
			names[index] = paint.number(name)
		}
		rt.println(fmt.Sprintf("%s the release of %s against %s", paint.success("checked"), strings.Join(names, ", "), paint.count(since.release.Deleted, "deleted change file")))
	}
	return nil
}
