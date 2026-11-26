package changelog

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// missingKindProblems names the kinds of a release that the configuration
// no longer has.
func missingKindProblems(p *project.Project, section ReleaseSection) []string {
	var missing []string
	for _, change := range section.Data.Changes {
		_, configured := config.FindKind(p.Config.Kinds, change.Kind)
		if !configured && !slices.Contains(missing, change.Kind) {
			missing = append(missing, change.Kind)
		}
	}
	problems := make([]string, len(missing))
	for index, label := range missing {
		problems[index] = fmt.Sprintf("line %d: release %s has changes of kind %s, which the configuration lacks", section.Begin+1, section.Name, jsontext.Quote(label))
	}
	return problems
}

// editProblem reports a release whose notes differ from what wandelzeug
// rendered last.
func editProblem(document Document, section ReleaseSection) (string, bool) {
	isUnchanged := HashNotes(document.CurrentNotes(section)) == section.Data.Hash
	if isUnchanged {
		return "", false
	}
	return fmt.Sprintf("line %d: release %s was edited by hand since wandelzeug rendered it", section.Begin+1, section.Name), true
}

// sectionsWithData returns the releases that hold a data block.
func sectionsWithData(document Document) []ReleaseSection {
	var sections []ReleaseSection
	for _, section := range document.Releases {
		if section.Data != nil {
			sections = append(sections, section)
		}
	}
	return sections
}

// ReleaseDataProblems lists the problems of the data blocks in a
// changelog: kinds that the configuration lacks, and notes that were
// edited by hand.
func ReleaseDataProblems(p *project.Project, document Document) []string {
	var problems []string
	for _, section := range sectionsWithData(document) {
		problems = append(problems, missingKindProblems(p, section)...)
		if problem, edited := editProblem(document, section); edited {
			problems = append(problems, problem)
		}
	}
	return problems
}

// withConfiguredKinds uses the configured label for the kind of each
// change, as batch does.
func withConfiguredKinds(p *project.Project, all []changes.Change) []changes.Change {
	configured := slices.Clone(all)
	for index, change := range configured {
		if kind, found := config.FindKind(p.Config.Kinds, change.Kind); found {
			configured[index].Kind = kind.Label
		}
	}
	return configured
}

// renderedRelease is a release that rendered again from its data block.
type renderedRelease struct {
	section     ReleaseSection
	values      ReleaseValues
	notes       string
	replacement LineReplacement
}

// FromData is a release that rendered again from its data block with the
// current configuration.
type FromData struct {
	Values ReleaseValues
	// Changes holds the changes of the data block in kind order, with the
	// configured labels of their kinds.
	Changes []changes.Change
	// Notes is the release as releaseTemplate renders it.
	Notes string
}

// RenderFromData renders a release with a data block again, as "wlz render"
// does. The releases are those of the changelog, which name the release
// that this one follows.
func RenderFromData(p *project.Project, section ReleaseSection, releases []Release) (FromData, error) {
	data := section.Data
	values := NewReleaseValues(p.Config, section.Version, data.Date, releases)
	ordered := InKindOrder(withConfiguredKinds(p, data.Changes), p.Config.Kinds)
	notes, err := RenderRelease(p, values, ordered)
	if err != nil {
		return FromData{}, err
	}
	return FromData{Values: values, Changes: ordered, Notes: notes}, nil
}

// renderSection renders a release with data again, with a new hash for its
// new notes.
func renderSection(p *project.Project, section ReleaseSection, releases []Release) (renderedRelease, error) {
	fromData, err := RenderFromData(p, section, releases)
	if err != nil {
		return renderedRelease{}, err
	}

	data := ReleaseData{Date: section.Data.Date, Hash: HashNotes(fromData.Notes), Changes: fromData.Changes}
	rendered := FormatReleaseSection(fromData.Values.Version, &data, fromData.Notes)
	return renderedRelease{
		section: section,
		values:  fromData.Values,
		notes:   fromData.Notes,
		replacement: LineReplacement{
			Start: section.Begin,
			End:   section.End,
			Lines: strings.Split(rendered, "\n"),
		},
	}, nil
}

// newReferences assigns each reference to the oldest release whose notes
// use it, as batch does when it adds only the definitions that the
// changelog lacks.
func newReferences(p *project.Project, oldestFirst []renderedRelease) [][]project.Reference {
	var earlier []string
	assigned := make([][]project.Reference, len(oldestFirst))
	for index, release := range oldestFirst {
		for _, reference := range p.FindReferences(release.notes) {
			label := project.NormalizeLabel(reference.Label)
			if slices.Contains(earlier, label) {
				continue
			}
			earlier = append(earlier, label)
			assigned[index] = append(assigned[index], reference)
		}
	}
	return assigned
}

// renderLinks renders the link definitions of every marked release, newest
// first: the link of each release, followed by the definitions of the
// references that it was the first to use. That is the order in which
// batch inserts them. Without links and references, it empties the
// markers.
func renderLinks(p *project.Project, rendered []renderedRelease) []string {
	oldestFirst := slices.Clone(rendered)
	slices.SortStableFunc(oldestFirst, func(a, b renderedRelease) int {
		return versions.Compare(a.section.Version, b.section.Version)
	})
	references := newReferences(p, oldestFirst)

	var links []string
	for index := len(oldestFirst) - 1; index >= 0; index-- {
		if link, on := RenderLink(p, oldestFirst[index].values); on {
			links = append(links, link)
		}
		for _, reference := range references[index] {
			links = append(links, reference.DefinitionLine())
		}
	}
	return links
}

// KeptLinks says why render keeps the link definitions as they are: a link
// needs the date of its release, which a release without a data block
// lacks, and an empty repositoryUrl turns links off, which must not wipe
// definitions out.
type KeptLinks string

const (
	// LinksUpdated means that render renders the link definitions again.
	LinksUpdated KeptLinks = ""
	// KeptForReleaseWithoutData means that a release lacks a data block.
	KeptForReleaseWithoutData KeptLinks = "release without data"
	// KeptForEmptyRepositoryURL means that repositoryUrl is empty.
	KeptForEmptyRepositoryURL KeptLinks = "empty repositoryUrl"
)

// RenderPlan is what "wlz render" plans to write.
type RenderPlan struct {
	Path    string
	Content string
	// Rendered counts the releases that render from their data blocks.
	Rendered int
	// WithoutData counts the marked releases without a data block, which
	// stay as they are.
	WithoutData int
	// KeptLinks says why the link definitions stay as they are, if they do.
	KeptLinks KeptLinks
}

// linksReplacement replaces the link definitions between the link markers.
func linksReplacement(p *project.Project, document Document, links []string) ([]LineReplacement, error) {
	if document.Links != nil {
		return []LineReplacement{{Start: document.Links.Begin + 1, End: document.Links.End - 1, Lines: links}}, nil
	}
	if len(links) == 0 {
		return nil, nil
	}
	return nil, fmt.Errorf(`%s: no %s marker for the link definitions, add the BEGIN and END wlz:links markers or set linkFormat to ""`, files.Display(p.ChangelogPath()), LinksBegin)
}

func linksKeptBecause(p *project.Project, withoutData int) KeptLinks {
	if withoutData > 0 {
		return KeptForReleaseWithoutData
	}
	if LinksLackRepository(p) {
		return KeptForEmptyRepositoryURL
	}
	return LinksUpdated
}

// renderFailure explains why releases cannot render, with a way out for
// hand edits.
func renderFailure(p *project.Project, kindProblems, edits []string) error {
	path := files.Display(p.ChangelogPath())
	var lines []string
	for _, problem := range append(slices.Clone(kindProblems), edits...) {
		lines = append(lines, path+": "+problem)
	}
	if len(edits) > 0 {
		lines = append(lines, "render: to keep a hand edit, put it into the data block of the release, then pass --force to render over the edited notes")
	}
	return errors.New(strings.Join(lines, "\n"))
}

// RenderOptions controls "wlz render".
type RenderOptions struct {
	// Force renders releases that were edited by hand, and drops those
	// edits.
	Force bool
}

// PlanRender plans to render every release with a data block again with
// the current templates and configuration, and the link definitions unless
// KeptLinks names a reason to keep them. Releases without data stay as
// they are. A release whose notes were edited by hand stops the plan
// unless the options force it, and so does a kind that the configuration
// lacks.
func PlanRender(p *project.Project, options RenderOptions) (RenderPlan, error) {
	document, err := Read(p)
	if err != nil {
		return RenderPlan{}, err
	}
	sections := sectionsWithData(document)

	var kindProblems, edits []string
	for _, section := range sections {
		kindProblems = append(kindProblems, missingKindProblems(p, section)...)
		if problem, edited := editProblem(document, section); edited && !options.Force {
			edits = append(edits, problem)
		}
	}
	if len(kindProblems) > 0 || len(edits) > 0 {
		return RenderPlan{}, renderFailure(p, kindProblems, edits)
	}

	releases := document.KnownReleases()
	rendered := make([]renderedRelease, 0, len(sections))
	var replacements []LineReplacement
	for _, section := range sections {
		release, err := renderSection(p, section, releases)
		if err != nil {
			return RenderPlan{}, err
		}
		rendered = append(rendered, release)
		replacements = append(replacements, release.replacement)
	}

	withoutData := len(document.Releases) - len(sections)
	keptLinks := linksKeptBecause(p, withoutData)
	if keptLinks == LinksUpdated {
		links, err := linksReplacement(p, document, renderLinks(p, rendered))
		if err != nil {
			return RenderPlan{}, err
		}
		replacements = append(replacements, links...)
	}

	return RenderPlan{
		Path:        p.ChangelogPath(),
		Content:     document.ReplaceLines(replacements),
		Rendered:    len(sections),
		WithoutData: withoutData,
		KeptLinks:   keptLinks,
	}, nil
}
