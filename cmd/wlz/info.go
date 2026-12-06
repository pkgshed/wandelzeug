package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/snapshot"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

type latestCmd struct {
	JSON bool `name:"json" help:"Print the latest release as one JSON object, as the engine contract of freigabezeug defines it."`
}

func (latestCmd) Help() string {
	return "Prints the newest release in the changelog, or the baseline. Without either, it fails, while --json prints null values and exits with status 0."
}

// latestJSON is the release that "latest --json" prints. Its fields and
// their order follow the engine contract of freigabezeug.
type latestJSON struct {
	Version         *string `json:"version"`
	Tag             *string `json:"tag"`
	Date            *string `json:"date"`
	Bump            *string `json:"bump"`
	PreviousVersion *string `json:"previousVersion"`
	PreviousTag     *string `json:"previousTag"`
}

func (c *latestCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	document, err := changelog.Read(p)
	if err != nil {
		return err
	}
	releases := document.KnownReleases()
	if c.JSON {
		return rt.printJSON(newLatestJSON(p, document))
	}
	if len(releases) == 0 {
		return fmt.Errorf("latest: no release and no baseline in %s", display(p.ChangelogPath()))
	}
	rt.println(releases[0].Name)
	return nil
}

// newLatestJSON describes the latest release, or with null values before
// the first release.
func newLatestJSON(p *project.Project, document changelog.Document) latestJSON {
	latest, found := changelog.DescribeLatest(p.Config, document)
	if !found {
		return latestJSON{}
	}
	return latestJSON{
		Version:         optional(latest.Name),
		Tag:             optional(latest.Values.Tag),
		Date:            optional(string(latest.Values.Date)),
		Bump:            optional(string(latest.Bump)),
		PreviousVersion: optional(latest.Values.PreviousVersion),
		PreviousTag:     optional(latest.Values.PreviousTag),
	}
}

type nextCmd struct {
	Bump    string         `arg:"" optional:"" name:"bump" enum:"major,minor,patch,auto" default:"auto" placeholder:"BUMP" help:"An override of the bump: major, minor, or patch. Without one, the unreleased changes decide, as auto does."`
	Options releaseOptions `embed:""`
	JSON    bool           `name:"json" help:"Print the next release as one JSON object, as the engine contract of freigabezeug defines it."`
}

func (nextCmd) Help() string {
	return "Prints the version of the next release. With nothing to release, it prints nothing, says why on stderr, and exits with status 0. " + bumpExplanation
}

func (c *nextCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	inputs, err := snapshot.Read(p)
	if err != nil {
		return err
	}
	request := c.Options.request(rt, changelog.Target{Bump: changelog.BumpArgument(c.Bump)})
	upcoming, err := changelog.PlanNext(p, inputs, request)
	if err != nil {
		return withFloorHelp(err, floorHelp)
	}
	if c.JSON {
		return rt.printJSON(newReleaseJSON(upcoming.Values, upcoming.Bump, inputs.Token(engine())))
	}
	if !upcoming.Pending {
		rt.note("nothing to release, " + changelog.NothingToRelease(p, upcoming.EmptyChanges))
		return nil
	}
	rt.println(upcoming.Values.Version)
	return nil
}

type capabilitiesCmd struct {
	JSON bool `name:"json" help:"Print the capabilities as one JSON object, as the engine contract of freigabezeug defines it."`
}

func (capabilitiesCmd) Help() string {
	return "Prints the inputs of the engine contract of freigabezeug that next and batch take: date for --date, and force for --force."
}

// capabilitiesJSON is what "capabilities --json" prints. Its fields follow
// the engine contract of freigabezeug.
type capabilitiesJSON struct {
	Inputs []string `json:"inputs"`
}

func (c *capabilitiesCmd) Run(rt *runtime) error {
	if c.JSON {
		return rt.printJSON(capabilitiesJSON{Inputs: takenInputs})
	}
	rt.println("inputs: " + strings.Join(takenInputs, ", "))
	return nil
}

type showCmd struct {
	Release releaseValue `arg:"" name:"release" placeholder:"VERSION" help:"The version of a release in the changelog."`
}

// missingNotesError explains why the changelog holds no notes for a version.
func missingNotesError(p *project.Project, document changelog.Document, release changelog.Release) error {
	isBaseline := document.Baseline != nil && versions.Compare(document.Baseline.Version, release.Version) == 0
	if isBaseline {
		return fmt.Errorf("show: release %s predates wandelzeug and has no markers", release.Name)
	}
	return fmt.Errorf("show: no marked release %s in %s", release.Name, display(p.ChangelogPath()))
}

func (c *showCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	document, err := changelog.Read(p)
	if err != nil {
		return err
	}
	notes, found := document.ReleaseNotes(c.Release.Version)
	if !found {
		return missingNotesError(p, document, c.Release.Release)
	}
	definitions := changelog.UsedDefinitions(p, document, notes)
	text := strings.TrimRight(changelog.WithDefinitions(notes, definitions), " \t\r\n")
	_, err = io.WriteString(rt.stdout, text+"\n")
	return err
}

type notesCmd struct {
	Release releaseValue `arg:"" name:"release" placeholder:"VERSION" help:"The version of a release in the changelog."`
	Format  string       `name:"format" enum:"markdown,tag" default:"markdown" placeholder:"FORMAT" help:"markdown renders through releaseTemplate and ends with the link definitions that the notes use, as for the description of a release on a forge. tag renders through tagTemplate, as for the message of a tag."`
}

func (notesCmd) Help() string {
	return "Renders the notes of a release from its data block with the current configuration, as render does, so it works after batch removed the change files. It never reads the notes as the changelog shows them, which show prints. markdown is the default, because the description of a release on a forge, its main use, renders Markdown. A version that the changelog lacks, and a release without a data block, fail with exit status 7."
}

// importHelp says how to give a release a data block.
const importHelp = `give it a data block with "wlz import"`

// notesSection finds the marked release with a data block that notes
// renders, and explains why there is none.
func notesSection(p *project.Project, document changelog.Document, release changelog.Release) (changelog.ReleaseSection, error) {
	section, found := document.Section(release.Version)
	if !found {
		isBaseline := document.Baseline != nil && versions.Compare(document.Baseline.Version, release.Version) == 0
		if isBaseline {
			return section, &noNotesError{message: fmt.Sprintf("notes: release %s predates wandelzeug and has no data block", release.Name), help: importHelp}
		}
		return section, &noNotesError{message: fmt.Sprintf("notes: no release %s in %s", release.Name, display(p.ChangelogPath()))}
	}
	if section.Data == nil {
		return section, &noNotesError{message: fmt.Sprintf("notes: release %s has no data block", release.Name), help: importHelp}
	}
	return section, nil
}

func (c *notesCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	document, err := changelog.Read(p)
	if err != nil {
		return err
	}
	section, err := notesSection(p, document, c.Release.Release)
	if err != nil {
		return err
	}
	text, err := changelog.RenderNotes(p, document, section, changelog.NotesFormat(c.Format))
	if err != nil {
		return fmt.Errorf("notes: %w", err)
	}
	_, err = io.WriteString(rt.stdout, strings.TrimRight(text, " \t\r\n")+"\n")
	return err
}
