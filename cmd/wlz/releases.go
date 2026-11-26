package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/release"
	"github.com/pkgshed/wandelzeug/internal/snapshot"
)

type batchCmd struct {
	Target        targetValue `arg:"" optional:"" name:"target" default:"auto" placeholder:"VERSION" complete:"major,minor,patch,auto" help:"An override of the bump: major, minor, or patch, or a semantic version. Without one, the unreleased changes decide, as auto does."`
	Date          *dateValue  `placeholder:"DATE" help:"Release date as YYYY-MM-DD (default: today in UTC)."`
	Keep          bool        `help:"Keep the change files after the release."`
	DryRun        bool        `short:"n" name:"dry-run" help:"Print the release instead of adding it."`
	ExpectState   string      `name:"expect-state" placeholder:"STATE" help:"Fail with exit status 4 and change nothing unless the inputs still have this state token from next --json."`
	ExpectVersion string      `name:"expect-version" placeholder:"VERSION" help:"Fail with exit status 5 and change nothing unless the release gets this version."`
	JSON          bool        `name:"json" help:"Print the release as one JSON object, as the engine contract in docs/releases.md describes."`
}

func (batchCmd) Help() string {
	return "Inserts the release right below the <!-- wlz:releases --> anchor, between BEGIN and END wlz:release markers, and leaves every other line alone. It also updates the version numbers that the replacements in the configuration name, such as the one in package.json. With nothing to release, it fails with exit status 3. " + bumpExplanation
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

// plan reads the inputs once and plans the release from them. It checks
// the expected state before it plans and the expected version after, so a
// stale plan fails before anything changes. The inputs are never read
// again.
func (c *batchCmd) plan(rt *runtime) (changelog.ReleasePlan, string, error) {
	p, err := rt.openProject()
	if err != nil {
		return changelog.ReleasePlan{}, "", err
	}
	inputs, err := snapshot.Read(p)
	if err != nil {
		return changelog.ReleasePlan{}, "", err
	}
	state := inputs.Token(engine())
	if c.ExpectState != "" && c.ExpectState != state {
		return changelog.ReleasePlan{}, "", &stateMismatchError{expected: c.ExpectState, found: state}
	}

	request := changelog.ReleaseRequest{Target: c.Target.target, Date: rt.releaseDate(c.Date)}
	plan, err := changelog.PlanRelease(p, inputs, request)
	if err != nil {
		return changelog.ReleasePlan{}, "", withFloorHelp(err, "leave the bump out for the bump that the changes need")
	}
	if c.ExpectVersion != "" && c.ExpectVersion != plan.Values.Version {
		return changelog.ReleasePlan{}, "", &versionMismatchError{expected: c.ExpectVersion, found: plan.Values.Version}
	}
	return plan, state, nil
}

func (c *batchCmd) Run(rt *runtime) error {
	plan, state, err := c.plan(rt)
	if err != nil {
		return err
	}
	if c.DryRun {
		if c.JSON {
			return rt.printJSON(newReleaseJSON(plan.Values, plan.Bump, state))
		}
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
	if c.JSON {
		return rt.printJSON(newReleaseJSON(plan.Values, plan.Bump, state))
	}
	paint := rt.palette()
	rt.println(fmt.Sprintf("%s %s from %s", paint.change("updated"), paint.path(plan.Path), paint.count(len(plan.Fragments), "change")))
	if !c.Keep && len(plan.EmptyChanges) > 0 {
		rt.println(paint.removal("removed") + " " + paint.count(len(plan.EmptyChanges), "empty change"))
	}
	for _, update := range plan.Updates {
		rt.println(paint.change("updated") + " " + paint.path(update.Path))
	}
	return nil
}

type releaseCmd struct {
	Bump   string     `arg:"" name:"bump" enum:"major,minor,patch,auto" placeholder:"BUMP" help:"major, minor, patch, or auto for the largest bump among the kinds of the unreleased changes."`
	Date   *dateValue `placeholder:"DATE" help:"Release date as YYYY-MM-DD (default: today in UTC)."`
	DryRun bool       `short:"n" name:"dry-run" help:"Check the tag and print the release, but change nothing."`
	Force  bool       `help:"Release with an explicit bump even when it is below the bump that the unreleased changes need."`
}

func (releaseCmd) Help() string {
	return "Tags through the tagHelper commands from the configuration, git tag by default. It first checks that the files of the release hold no uncommitted changes, that the tag is new, and whatever the check command of the tagHelper checks. Then it commits the changelog, the removed change files, and the files of the replacements, and tags that commit with the plain text message that the tagTemplate setting renders. " + bumpExplanation
}

func (c *releaseCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	inputs, err := snapshot.Read(p)
	if err != nil {
		return err
	}
	request := changelog.ReleaseRequest{
		Target:     changelog.Target{Bump: changelog.BumpArgument(c.Bump)},
		Date:       rt.releaseDate(c.Date),
		BelowFloor: c.Force,
	}
	plan, err := changelog.PlanRelease(p, inputs, request)
	if err != nil {
		return withFloorHelp(err, "release with auto, or pass --force to release with the bump anyway")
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
	paint := rt.palette()
	rt.println(fmt.Sprintf("%s %s in commit %s", paint.success("released"), paint.number(result.Name), paint.literal(result.Commit)))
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
func keptDescription(paint palette, plan changelog.RenderPlan) string {
	switch plan.KeptLinks {
	case changelog.KeptForReleaseWithoutData:
		return fmt.Sprintf("%s %s without a data block and the link definitions as they are", paint.muted("kept"), paint.count(plan.WithoutData, "release"))
	case changelog.KeptForEmptyRepositoryURL:
		return paint.muted("kept") + " the link definitions as they are, because repositoryUrl is empty"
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
	paint := rt.palette()
	rt.println(fmt.Sprintf("%s %s in %s", paint.change("rendered"), paint.count(plan.Rendered, "release"), paint.path(plan.Path)))
	if kept := keptDescription(paint, plan); kept != "" {
		rt.println(kept)
	}
	return nil
}
