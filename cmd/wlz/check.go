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
func (c *checkCmd) sinceFailures(p *project.Project) ([]string, error) {
	if c.Since == nil {
		return nil, nil
	}
	changed, err := checks.ChangedFragments(p, c.Since.ref)
	if err != nil || len(changed) > 0 {
		return nil, err
	}
	return []string{fmt.Sprintf("%s: no change file added or modified since %s", display(p.UnreleasedPath()), c.Since.ref)}, nil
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

	var failures []string
	for _, problem := range report.Problems {
		failures = append(failures, display(problem.Path)+": "+problem.Message)
	}
	since, err := c.sinceFailures(p)
	if err != nil {
		return err
	}
	failures = append(failures, since...)
	if len(failures) > 0 {
		for _, failure := range failures {
			fmt.Fprintln(rt.stderr, failure)
		}
		return fmt.Errorf("check: %s", plural.Count(len(failures), "problem"))
	}

	paint := rt.palette()
	empty := ""
	if report.EmptyChanges > 0 {
		empty = " and " + paint.count(report.EmptyChanges, "empty change")
	}
	rt.println(paint.success("checked") + " " + paint.count(report.Changes, "change") + empty)
	return nil
}
