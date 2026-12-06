package main

import (
	"fmt"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/offboard"
)

type offboardCmd struct {
	StripMarkers bool `name:"strip-markers" help:"Also remove the wlz markers and data blocks from the changelog."`
	Force        bool `help:"Also delete unreleased changes and a kept draft."`
	DryRun       bool `short:"n" name:"dry-run" help:"List what offboard would do, and change nothing."`
}

func (offboardCmd) Help() string {
	return "Deletes the entries of wandelzeug in .changes: the configuration, the unreleased directory, the draft, and the .gitignore that init wrote. The entries of other tools stay, and keep the directory with them. It commits nothing. The changelog keeps its notes and link definitions. Its markers and data blocks stay too, unless you pass --strip-markers. Unreleased changes or a kept draft stop the command, unless you pass --force, so release them first to keep them."
}

// offboardWording holds the words for what offboard does: done, or
// planned with --dry-run.
type offboardWording struct {
	remove string
	update string
	keep   string
	// removeDetail is the verb inside the details of an update.
	removeDetail string
}

var (
	offboardDone    = offboardWording{remove: "removed", update: "updated", keep: "kept", removeDetail: "removed"}
	offboardPlanned = offboardWording{remove: "would remove", update: "would update", keep: "would keep", removeDetail: "remove"}
)

func describeChangelogOutcome(paint palette, outcome offboard.ChangelogOutcome, words offboardWording) []string {
	switch outcome.Action {
	case offboard.KeepMarkers:
		return []string{fmt.Sprintf("%s the markers in %s, which %s removes", paint.Muted(words.keep), paint.path(outcome.Path), paint.Literal("--strip-markers"))}
	case offboard.StripMarkers:
		markers := paint.count(outcome.Stripped.Markers, "marker")
		dataBlocks := paint.count(outcome.Stripped.DataBlocks, "data block")
		return []string{fmt.Sprintf("%s %s (%s %s and %s)", paint.Change(words.update), paint.path(outcome.Path), words.removeDetail, markers, dataBlocks)}
	}
	return nil
}

// describeOffboarding describes an offboarding, one line for each file or
// directory.
func describeOffboarding(paint palette, plan offboard.Plan, words offboardWording) []string {
	withPending := ""
	if pending := offboard.DescribePendingWork(plan.Pending, paint.count); pending != "" {
		withPending = " with " + pending
	}

	lines := describeChangelogOutcome(paint, plan.Changelog, words)
	if len(plan.Others) == 0 {
		return append(lines, paint.Removal(words.remove)+" "+paint.path(plan.ChangesPath)+withPending)
	}
	lines = append(lines, fmt.Sprintf("%s the entries of wandelzeug in %s%s", paint.Removal(words.remove), paint.path(plan.ChangesPath), withPending))
	others := make([]string, len(plan.Others))
	for index, name := range plan.Others {
		others[index] = paint.Literal(name)
	}
	return append(lines, fmt.Sprintf("%s %s for the entries of other tools: %s", paint.Muted(words.keep), paint.path(plan.ChangesPath), strings.Join(others, ", ")))
}

func (c *offboardCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	plan, err := offboard.PlanOffboarding(p, offboard.Options{StripMarkers: c.StripMarkers})
	if err != nil {
		return err
	}
	if !c.Force {
		if err := offboard.RefusePendingWork(plan); err != nil {
			return err
		}
	}
	if c.DryRun {
		rt.PrintLines(describeOffboarding(rt.palette(), plan, offboardPlanned))
		return nil
	}

	if err := offboard.Apply(plan); err != nil {
		return err
	}
	rt.PrintLines(describeOffboarding(rt.palette(), plan, offboardDone))
	return nil
}
