package main

import (
	"fmt"

	"github.com/pkgshed/wandelzeug/internal/offboard"
	"github.com/pkgshed/wandelzeug/internal/plural"
)

type offboardCmd struct {
	StripMarkers bool `name:"strip-markers" help:"Also remove the wlz markers and data blocks from the changelog."`
	Force        bool `help:"Also delete unreleased changes and a kept draft."`
	DryRun       bool `short:"n" name:"dry-run" help:"List what offboard would do, and change nothing."`
}

func (offboardCmd) Help() string {
	return "Deletes the .changes directory with the configuration and the unreleased directory, and commits nothing. The changelog keeps its notes and link definitions. Its markers and data blocks stay too, unless you pass --strip-markers. Unreleased changes or a kept draft stop the command, unless you pass --force, so release them first to keep them."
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

func describeChangelogOutcome(outcome offboard.ChangelogOutcome, words offboardWording) []string {
	switch outcome.Action {
	case offboard.KeepMarkers:
		return []string{fmt.Sprintf("%s the markers in %s, which --strip-markers removes", words.keep, display(outcome.Path))}
	case offboard.StripMarkers:
		markers := plural.Count(outcome.Stripped.Markers, "marker")
		dataBlocks := plural.Count(outcome.Stripped.DataBlocks, "data block")
		return []string{fmt.Sprintf("%s %s (%s %s and %s)", words.update, display(outcome.Path), words.removeDetail, markers, dataBlocks)}
	}
	return nil
}

// describeOffboarding describes an offboarding, one line for each file or
// directory.
func describeOffboarding(plan offboard.Plan, words offboardWording) []string {
	changesPath := display(plan.ChangesPath)
	withPending := ""
	if pending := offboard.DescribePendingWork(plan.Pending); pending != "" {
		withPending = " with " + pending
	}

	lines := describeChangelogOutcome(plan.Changelog, words)
	lines = append(lines, words.remove+" "+changesPath+withPending)
	if plan.OutsideUnreleased != "" {
		lines = append(lines, fmt.Sprintf("%s %s, the unreleased directory outside %s", words.keep, display(plan.OutsideUnreleased), changesPath))
	}
	return lines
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
		rt.printLines(describeOffboarding(plan, offboardPlanned))
		return nil
	}

	if err := offboard.Apply(plan); err != nil {
		return err
	}
	rt.printLines(describeOffboarding(plan, offboardDone))
	return nil
}
