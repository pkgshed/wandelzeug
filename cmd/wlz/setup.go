package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/setup"
	"github.com/pkgshed/wandelzeug/internal/usage"
)

type initCmd struct {
	Baseline   *releaseValue    `placeholder:"VERSION" help:"The newest release from before wandelzeug, for an existing changelog (default: the newest stable version among its headings)."`
	Repository *repositoryValue `placeholder:"URL" help:"The web address of the repository for compare links (default: from the origin remote)."`
	Import     bool             `help:"Also give the releases of an existing changelog data blocks, as \"wlz import\" does."`
}

func (initCmd) Help() string {
	return "Creates .changes/wandelzeug.yaml, the unreleased directory, and a changelog with the release anchor. For an existing changelog, it adds the anchor below the header instead. With --import, the import picks the baseline, so --baseline does not go with it."
}

// paintAction paints what init did to a file.
func paintAction(paint palette, action setup.Action) string {
	switch action {
	case setup.Created:
		return paint.success(string(action))
	case setup.Updated:
		return paint.change(string(action))
	}
	return paint.muted(string(action))
}

// The tree connectors that hang the facts of a result from its path.
const (
	factConnector     = "├─"
	lastFactConnector = "└─"
)

// formatInitResult describes what init did to a file: a line with the
// action and the path, and below it a line for each fact. The facts hang
// from the path on faint tree connectors, so that they recede behind the
// values they hold.
func formatInitResult(paint palette, result setup.Result) []string {
	lines := []string{paintAction(paint, result.Action) + " " + paint.path(result.Path)}
	indent := strings.Repeat(" ", len(result.Action)+1)
	for index, fact := range result.Facts {
		connector := factConnector
		if index == len(result.Facts)-1 {
			connector = lastFactConnector
		}
		lines = append(lines, indent+paint.muted(connector)+" "+formatFact(paint, fact))
	}
	return lines
}

// formatFact makes the numbers and the web addresses of a fact stand out.
func formatFact(paint palette, fact setup.Fact) string {
	var text strings.Builder
	for _, part := range fact {
		switch part.Kind {
		case setup.Number:
			text.WriteString(paint.number(part.Text))
		case setup.URL:
			text.WriteString(paint.link(part.Text))
		default:
			text.WriteString(part.Text)
		}
	}
	return text.String()
}

func (c *initCmd) Run(rt *runtime) error {
	if c.Import && c.Baseline != nil {
		return usage.Errorf("init: --import picks the baseline itself, so it takes no --baseline")
	}
	directory, err := rt.absoluteDirectory()
	if err != nil {
		return err
	}

	var options setup.Options
	if c.Baseline != nil {
		options.Baseline = c.Baseline.Name
	}
	if c.Repository != nil {
		options.RepositoryURL = c.Repository.url
	}
	results, err := setup.InitProject(directory, options)
	if err != nil {
		return err
	}
	for _, result := range results {
		rt.printLines(formatInitResult(rt.palette(), result))
	}
	if !c.Import {
		return nil
	}

	p, err := project.Open(directory)
	if err != nil {
		return err
	}
	return importReleases(rt, p)
}

type importCmd struct{}

func (importCmd) Help() string {
	return `Gives a data block to each marked release without one, and to the releases from before wandelzeug, so that "wlz render" can render them. A release fits when its heading names the version and a date, and the headings below it name configured kinds with lists of changes. The notes stay as they are. The import stops at the first release that does not fit and explains why. Such a release from before wandelzeug becomes the baseline. Link definitions of imported releases move inside the wlz:links markers.`
}

func (importCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	return importReleases(rt, p)
}

// importReleases gives data blocks to the releases of a project that lack
// one, and reports what happened.
func importReleases(rt *runtime, p *project.Project) error {
	if !p.Config.ReleaseData {
		return fmt.Errorf("import: releaseData is off in %s, turn it on to give releases data blocks", config.ConfigFile)
	}
	document, err := changelog.Read(p)
	if err != nil {
		return err
	}
	plan := changelog.PlanImport(document, p.Config.Kinds)
	if plan.Content != strings.Join(document.Lines, document.Newline) {
		if err := files.Write(p.ChangelogPath(), plan.Content); err != nil {
			return err
		}
	}
	rt.printLines(describeImport(rt.palette(), plan))
	return nil
}

// describeImport describes what an import did, line by line.
func describeImport(paint palette, plan changelog.ImportPlan) []string {
	var lines []string
	if len(plan.Converted) > 0 {
		names := make([]string, len(plan.Converted))
		for index, release := range plan.Converted {
			names[index] = paint.number(release.Name)
		}
		lines = append(lines, fmt.Sprintf("%s %s: %s", paint.change("imported"), paint.count(len(names), "release"), strings.Join(names, ", ")))
	}
	if plan.MovedLinks > 0 {
		lines = append(lines, fmt.Sprintf("%s %s inside the wlz:links markers", paint.change("moved"), paint.count(plan.MovedLinks, "link definition")))
	}
	if plan.UnmovedLinks > 0 {
		lines = append(lines, fmt.Sprintf("%s %s in place, because the changelog lacks the wlz:links markers", paint.muted("left"), paint.count(plan.UnmovedLinks, "link definition")))
	}
	if plan.BaselineBefore != nil && plan.BaselineAfter == nil {
		lines = append(lines, paint.removal("removed")+" the baseline, because every release has a data block now")
	}
	if plan.Stop != nil {
		lines = append(lines, describeStop(paint, plan, *plan.Stop)...)
	}
	if len(lines) == 0 {
		return []string{paint.muted("found") + " no releases without a data block"}
	}
	return lines
}

// describeStop describes why the import stopped, what that means, and
// what to do.
func describeStop(paint palette, plan changelog.ImportPlan, stop changelog.ImportStop) []string {
	name := paint.number(stop.Release.Name)
	outcome := name + " keeps its notes without a data block, and the releases below it stay as they are"
	if stop.Legacy {
		verb := "is now"
		if plan.BaselineBefore != nil && plan.BaselineBefore.Name == stop.Release.Name {
			verb = "remains"
		}
		outcome = fmt.Sprintf("%s %s the baseline, and it and the releases below it stay as they are", name, verb)
	}
	line := paint.number(strconv.Itoa(stop.Line + 1))
	return []string{
		fmt.Sprintf("%s at release %s on line %s: %s", paint.warning("stopped"), name, line, stop.Reason),
		outcome,
		`to import them too, change what stopped the import and run "` + paint.literal("wlz import") + `" again`,
	}
}
