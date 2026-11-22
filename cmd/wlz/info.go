package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/project"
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
	Bump string `arg:"" name:"bump" enum:"major,minor,patch,auto" placeholder:"BUMP" help:"major, minor, patch, or auto for the largest bump among the kinds of the unreleased changes."`
}

func (nextCmd) Help() string {
	return bumpExplanation
}

func (c *nextCmd) Run(rt *runtime) error {
	p, err := rt.openProject()
	if err != nil {
		return err
	}
	document, err := changelog.Read(p)
	if err != nil {
		return err
	}
	releases := document.KnownReleases()
	bump, err := c.bump(p, releases)
	if err != nil {
		return err
	}
	rt.println(changelog.NextVersion(releases, bump).Format(p.Config.VersionPrefix))
	return nil
}

// bump returns the bump of the argument, which auto picks from the
// unreleased changes.
func (c *nextCmd) bump(p *project.Project, releases []changelog.Release) (versions.Bump, error) {
	if changelog.BumpArgument(c.Bump) != changelog.Auto {
		return versions.Bump(c.Bump), nil
	}
	unreleased, err := changes.LoadUnreleased(p)
	if err != nil {
		return "", err
	}
	all := make([]changes.Change, len(unreleased.Fragments))
	for index, fragment := range unreleased.Fragments {
		all[index] = fragment.Change
	}
	return changelog.AutoReleaseBump(releases, all, p.Config)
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
