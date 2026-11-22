package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/release"
)

type batchCmd struct {
	Target targetValue `arg:"" name:"target" placeholder:"VERSION" complete:"major,minor,patch,auto" help:"A semantic version, or a bump: major, minor, patch, or auto."`
	Date   *dateValue  `placeholder:"DATE" help:"Release date as YYYY-MM-DD (default: today)."`
	Keep   bool        `help:"Keep the change files after the release."`
	DryRun bool        `short:"n" name:"dry-run" help:"Print the release instead of adding it."`
}

func (batchCmd) Help() string {
	return "Inserts the release right below the <!-- wlz:releases --> anchor, between BEGIN and END wlz:release markers, and leaves every other line alone. It also updates the version numbers that the replacements in the configuration name, such as the one in package.json. " + bumpExplanation
}

// printPlannedRelease prints the release as batch would insert it, and the
// link definitions that it adds.
func printPlannedRelease(out io.Writer, plan changelog.ReleasePlan) {
	links := ""
	if len(plan.Links) > 0 {
		links = "\n" + strings.Join(plan.Links, "\n") + "\n"
	}
	fmt.Fprintf(out, "%s\n%s", plan.Section, links)
}

func (c *batchCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	plan, err := changelog.PlanRelease(p, c.Target.target, rt.releaseDate(c.Date))
	if err != nil {
		return err
	}
	if c.DryRun {
		printPlannedRelease(rt.stdout, plan)
		return nil
	}

	if err := changelog.WriteRelease(plan); err != nil {
		return err
	}
	if !c.Keep {
		if err := changelog.RemoveChangeFiles(plan); err != nil {
			return err
		}
	}
	rt.println(fmt.Sprintf("updated %s from %s", display(plan.Path), plural.Count(len(plan.Fragments), "change")))
	if !c.Keep && len(plan.EmptyChanges) > 0 {
		rt.println("removed " + plural.Count(len(plan.EmptyChanges), "empty change"))
	}
	for _, update := range plan.Updates {
		rt.println("updated " + display(update.Path))
	}
	return nil
}

type releaseCmd struct {
	Bump   string     `arg:"" name:"bump" enum:"major,minor,patch,auto" placeholder:"BUMP" help:"major, minor, patch, or auto for the largest bump among the kinds of the unreleased changes."`
	Date   *dateValue `placeholder:"DATE" help:"Release date as YYYY-MM-DD (default: today)."`
	DryRun bool       `short:"n" name:"dry-run" help:"Check the tag and print the release, but change nothing."`
}

func (releaseCmd) Help() string {
	return "Tags through the tagHelper commands from the configuration, git tag by default. It first checks that the files of the release hold no uncommitted changes, that the tag is new, and whatever the check command of the tagHelper checks. Then it commits the changelog, the removed change files, and the files of the replacements, and tags that commit with the plain text message that the tagTemplate setting renders. " + bumpExplanation
}

func (c *releaseCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	target := changelog.Target{Bump: changelog.BumpArgument(c.Bump)}
	plan, err := changelog.PlanRelease(p, target, rt.releaseDate(c.Date))
	if err != nil {
		return err
	}

	if c.DryRun {
		if err := release.Check(p, plan); err != nil {
			return err
		}
		printPlannedRelease(rt.stdout, plan)
		return nil
	}
	result, err := release.ReleaseAndTag(p, plan)
	if err != nil {
		return err
	}
	rt.println(fmt.Sprintf("released %s in commit %s", result.Name, result.Commit))
	return nil
}

type renderCmd struct {
	Force  bool `help:"Also render releases whose notes were edited by hand, which drops those edits."`
	DryRun bool `short:"n" name:"dry-run" help:"Print the changelog instead of writing it."`
}

func (renderCmd) Help() string {
	return "Renders every release from its data block with the current templates and configuration, and the link definitions when every release has a data block. A release whose notes were edited by hand stops the command, unless you pass --force. Releases without a data block stay as they are."
}

// keptDescription describes what render left as it was, if anything.
func keptDescription(plan changelog.RenderPlan) string {
	switch plan.KeptLinks {
	case changelog.KeptForReleaseWithoutData:
		return fmt.Sprintf("kept %s without a data block and the link definitions as they are", plural.Count(plan.WithoutData, "release"))
	case changelog.KeptForEmptyRepositoryURL:
		return "kept the link definitions as they are, because repositoryUrl is empty"
	}
	return ""
}

func (c *renderCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	plan, err := changelog.PlanRender(p, changelog.RenderOptions{Force: c.Force})
	if err != nil {
		return err
	}
	if c.DryRun {
		_, err := io.WriteString(rt.stdout, plan.Content)
		return err
	}

	if err := files.Write(plan.Path, plan.Content); err != nil {
		return err
	}
	rt.println(fmt.Sprintf("rendered %s in %s", plural.Count(plan.Rendered, "release"), display(plan.Path)))
	if kept := keptDescription(plan); kept != "" {
		rt.println(kept)
	}
	return nil
}
