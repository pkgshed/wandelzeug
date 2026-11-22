package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/setup"
	"github.com/pkgshed/wandelzeug/internal/terminal"
	"github.com/pkgshed/wandelzeug/internal/usage"
)

type initCmd struct {
	Baseline   *releaseValue    `placeholder:"VERSION" help:"The newest release from before wandelzeug, for an existing changelog (default: the newest stable version among its headings)."`
	Repository *repositoryValue `placeholder:"URL" help:"The web address of the repository for compare links (default: from the origin remote)."`
	Import     bool             `help:"Also give the releases of an existing changelog data blocks, as \"wlz import\" does."`
}

func (initCmd) Help() string {
	return "Creates .changes/config.yaml, the unreleased directory, and a changelog with the release anchor. For an existing changelog, it adds the anchor below the header instead. With --import, the import picks the baseline, so --baseline does not go with it."
}

// actionAttributes tell at a glance what init did to a file: green for a
// new file, yellow for a changed one, and faint where nothing changed.
var actionAttributes = map[setup.Action][]terminal.Attribute{
	setup.Created: {terminal.Bold, terminal.Green},
	setup.Updated: {terminal.Bold, terminal.Yellow},
	setup.Kept:    {terminal.Faint},
}

// partAttributes make the values in a fact stand out. Numbers are red,
// which looks red in every theme, unlike the magenta of default values in
// the help. Web addresses are blue and underlined, as links look. Words
// stay plain.
var partAttributes = map[setup.PartKind][]terminal.Attribute{
	setup.Number: {terminal.Red},
	setup.URL:    {terminal.Blue, terminal.Underline},
}

// The tree connectors that hang the facts of a result from its path.
const (
	factConnector     = "├─"
	lastFactConnector = "└─"
)

// formatInitResult describes what init did to a file: a line with the
// action and the path, and below it a line for each fact. The path is
// cyan, as the help paints commands and options that one types. The facts
// hang from the path on faint tree connectors, so that they recede behind
// the values they hold.
func formatInitResult(painter terminal.Painter, result setup.Result) []string {
	action := painter.Paint(string(result.Action), actionAttributes[result.Action]...)
	lines := []string{action + " " + painter.Paint(display(result.Path), terminal.Cyan)}
	indent := strings.Repeat(" ", len(result.Action)+1)
	for index, fact := range result.Facts {
		connector := factConnector
		if index == len(result.Facts)-1 {
			connector = lastFactConnector
		}
		lines = append(lines, indent+painter.Paint(connector, terminal.Faint)+" "+formatFact(painter, fact))
	}
	return lines
}

func formatFact(painter terminal.Painter, fact setup.Fact) string {
	var text strings.Builder
	for _, part := range fact {
		text.WriteString(painter.Paint(part.Text, partAttributes[part.Kind]...))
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
		rt.printLines(formatInitResult(rt.painter, result))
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
		return errors.New("import: releaseData is off in .changes/config.yaml, turn it on to give releases data blocks")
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
	rt.printLines(describeImport(plan))
	return nil
}

// describeImport describes what an import did, line by line.
func describeImport(plan changelog.ImportPlan) []string {
	var lines []string
	if len(plan.Converted) > 0 {
		names := make([]string, len(plan.Converted))
		for index, release := range plan.Converted {
			names[index] = release.Name
		}
		lines = append(lines, fmt.Sprintf("imported %s: %s", plural.Count(len(names), "release"), strings.Join(names, ", ")))
	}
	if plan.MovedLinks > 0 {
		lines = append(lines, fmt.Sprintf("moved %s inside the wlz:links markers", plural.Count(plan.MovedLinks, "link definition")))
	}
	if plan.UnmovedLinks > 0 {
		lines = append(lines, fmt.Sprintf("left %s in place, because the changelog lacks the wlz:links markers", plural.Count(plan.UnmovedLinks, "link definition")))
	}
	if plan.BaselineBefore != nil && plan.BaselineAfter == nil {
		lines = append(lines, "removed the baseline, because every release has a data block now")
	}
	if plan.Stop != nil {
		lines = append(lines, describeStop(plan, *plan.Stop)...)
	}
	if len(lines) == 0 {
		return []string{"found no releases without a data block"}
	}
	return lines
}

// describeStop describes why the import stopped, what that means, and
// what to do.
func describeStop(plan changelog.ImportPlan, stop changelog.ImportStop) []string {
	name := stop.Release.Name
	outcome := name + " keeps its notes without a data block, and the releases below it stay as they are"
	if stop.Legacy {
		verb := "is now"
		if plan.BaselineBefore != nil && plan.BaselineBefore.Name == name {
			verb = "remains"
		}
		outcome = fmt.Sprintf("%s %s the baseline, and it and the releases below it stay as they are", name, verb)
	}
	return []string{
		fmt.Sprintf("stopped at release %s on line %d: %s", name, stop.Line+1, stop.Reason),
		outcome,
		`to import them too, change what stopped the import and run "wlz import" again`,
	}
}
