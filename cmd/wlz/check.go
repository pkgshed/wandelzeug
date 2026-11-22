package main

import (
	"fmt"

	"github.com/pkgshed/wandelzeug/internal/checks"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/project"
)

type checkCmd struct {
	Since *gitRefValue `placeholder:"REF" help:"Also require a change file that the commits since HEAD forked from REF add or modify."`
}

func (checkCmd) Help() string {
	return "Checks every unreleased change against the configured kinds and extra fields, and the markers in the changelog."
}

// sinceFailures reports a missing change file when --since asks for one.
// recordHelp says how to fix a branch without a change file.
const recordHelp = `record one with "wlz new", or an empty one with "wlz new --empty"`

// missingChange is the problem of a branch without a change file since the
// ref of --since, or nil.
func (c *checkCmd) missingChange(p *project.Project) (*problem, error) {
	if c.Since == nil {
		return nil, nil
	}
	changed, err := checks.ChangedFragments(p, c.Since.ref)
	if err != nil || len(changed) > 0 {
		return nil, err
	}
	message := fmt.Sprintf("no change file added or modified since %s", c.Since.ref)
	return &problem{path: p.UnreleasedPath(), message: message}, nil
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
	missing, err := c.missingChange(p)
	if err != nil {
		return err
	}
	help := ""
	if missing != nil {
		problems = append(problems, *missing)
		help = recordHelp
	}
	if len(problems) > 0 {
		summary := fmt.Errorf("check: %s", plural.Count(len(problems), "problem"))
		return &reportedError{err: summary, problems: problems, help: help}
	}

	paint := rt.palette()
	empty := ""
	if report.EmptyChanges > 0 {
		empty = " and " + paint.count(report.EmptyChanges, "empty change")
	}
	rt.println(paint.success("checked") + " " + paint.count(report.Changes, "change") + empty)
	return nil
}
