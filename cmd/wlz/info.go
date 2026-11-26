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

type latestCmd struct{}

func (latestCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	document, err := changelog.Read(p)
	if err != nil {
		return err
	}
	releases := document.KnownReleases()
	if len(releases) == 0 {
		return fmt.Errorf("latest: no release and no baseline in %s", display(p.ChangelogPath()))
	}
	rt.println(releases[0].Name)
	return nil
}

type nextCmd struct {
	Bump string `arg:"" optional:"" name:"bump" enum:"major,minor,patch,auto" default:"auto" placeholder:"BUMP" help:"An override of the bump: major, minor, or patch. Without one, the unreleased changes decide, as auto does."`
	JSON bool   `name:"json" help:"Print the next release as one JSON object, as the engine contract in docs/releases.md describes."`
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
	upcoming, err := changelog.PlanNext(p, inputs, changelog.BumpArgument(c.Bump))
	if err != nil {
		return withFloorHelp(err, "leave the bump out for the bump that the changes need")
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
