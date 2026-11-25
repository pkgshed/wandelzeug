// Package setup sets up a project with "wlz init", including the
// onboarding of an existing changelog.
package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/git"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/usage"
	"github.com/pkgshed/wandelzeug/internal/versions"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

// InitHeader is the header that "wlz init" writes into a new changelog. It
// names the formats that the default settings follow.
const InitHeader = `# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
`

// initGitignore keeps the draft of "new --edit" out of version control.
const initGitignore = "# The draft that \"wlz new --edit\" keeps until the change is recorded.\n/" + project.DraftFile + "\n"

// Action is what "wlz init" did to a file.
type Action string

const (
	Created Action = "created"
	Kept    Action = "kept"
	Updated Action = "updated"
)

// Result is a file that "wlz init" looked after, and what it did.
type Result struct {
	Path   string
	Action Action
	// Facts say what happened beyond the action, one fact each, such as
	// where the anchor went. A result may have none.
	Facts []Fact
}

// Fact is a phrase that keeps its values, such as a version or a URL,
// apart from the words around them, so that the command line can make
// the values stand out.
type Fact []Part

// Part is a run of words, or a value, in a fact.
type Part struct {
	Text string
	Kind PartKind
}

// PartKind tells what a part of a fact holds.
type PartKind int

const (
	// Words are the plain words around the values.
	Words PartKind = iota
	// Number is a line number or a version.
	Number
	// URL is a web address.
	URL
)

func words(text string) Part {
	return Part{Text: text, Kind: Words}
}

func number(text string) Part {
	return Part{Text: text, Kind: Number}
}

func webAddress(text string) Part {
	return Part{Text: text, Kind: URL}
}

// String is the fact as plain text.
func (f Fact) String() string {
	var text strings.Builder
	for _, part := range f {
		text.WriteString(part.Text)
	}
	return text.String()
}

var (
	releaseHeading = regexp.MustCompile("^#{1,6}\\s+\\[?`?(v?\\d+\\.\\d+\\.\\d+(?:-[0-9A-Za-z.-]+)?(?:\\+[0-9A-Za-z.-]+)?)`?\\]?(?:\\s|$)")
	// versionLink matches a link definition whose label names a version,
	// such as "[1.4.2]: https://...".
	versionLink = regexp.MustCompile("^\\[`?v?\\d+\\.\\d+\\.\\d+[^\\]]*\\]:\\s*\\S")
)

// legacyHeading is a heading from before wandelzeug that names a version.
type legacyHeading struct {
	index   int
	release changelog.Release
}

func findLegacyHeadings(lines []string) []legacyHeading {
	var headings []legacyHeading
	for index, line := range lines {
		match := releaseHeading.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		if version, ok := versions.Parse(match[1]); ok {
			headings = append(headings, legacyHeading{index: index, release: changelog.Release{Name: match[1], Version: version}})
		}
	}
	return headings
}

// insertLinesAt inserts lines before an index, with a blank line between
// them and any text above.
func insertLinesAt(lines []string, index int, inserted []string) []string {
	result := slices.Clone(lines[:index])
	needsGap := index > 0 && strings.TrimSpace(lines[index-1]) != ""
	if needsGap {
		result = append(result, "")
	}
	result = append(result, inserted...)
	return append(result, lines[index:]...)
}

// insertLinkMarkers adds the empty BEGIN and END pair for link definitions
// below the release anchor: right above the first link definition that
// names a version, so an "[unreleased]" definition stays on top, or else
// at the end.
func insertLinkMarkers(lines []string, anchor int) []string {
	for index := anchor + 1; index < len(lines); index++ {
		if versionLink.MatchString(lines[index]) {
			result := slices.Clone(lines[:index])
			result = append(result, changelog.LinksBegin, changelog.LinksEnd)
			return append(result, lines[index:]...)
		}
	}
	return insertLinesAt(lines, len(lines), []string{changelog.LinksBegin, changelog.LinksEnd, ""})
}

// Onboarding is a changelog from before wandelzeug with the markers added.
type Onboarding struct {
	Text string
	// AnchorLine is the line of the release anchor, counting from 1.
	AnchorLine int
	// LinksLine is the line of the BEGIN wlz:links marker, counting from 1.
	LinksLine int
	// Baseline names the baseline, or is empty without one.
	Baseline string
}

// pickBaseline picks the newest stable release, or the newest prerelease
// when there is no stable one. Bumps start from stable releases, so a
// prerelease baseline would make "next" start over from 0.0.0.
func pickBaseline(headings []legacyHeading) string {
	releases := make([]changelog.Release, len(headings))
	for index, heading := range headings {
		releases[index] = heading.release
	}
	slices.SortStableFunc(releases, func(a, b changelog.Release) int { return versions.Compare(b.Version, a.Version) })
	for _, release := range releases {
		if release.Version.IsStable() {
			return release.Name
		}
	}
	if len(releases) > 0 {
		return releases[0].Name
	}
	return ""
}

// OnboardChangelog adds the markers to a changelog from before wandelzeug.
// The release anchor goes above the first heading that names a version,
// such as "## 1.4.2" or "## [1.4.2]". The newest stable version among those
// headings becomes the baseline unless one is given. Without such a
// heading, the anchor goes to the end. The link markers follow as
// insertLinkMarkers describes. Apart from the markers and the blank lines
// around them, no line changes.
func OnboardChangelog(text, baseline string) Onboarding {
	lines := changelog.SplitLines(text)
	headings := findLegacyHeadings(lines)
	if baseline == "" {
		baseline = pickBaseline(headings)
	}

	anchor := changelog.AnchorMarker(baseline)
	position := len(lines)
	if len(headings) > 0 {
		position = headings[0].index
	}
	withAnchor := insertLinesAt(lines, position, []string{anchor, ""})
	result := insertLinkMarkers(withAnchor, slices.Index(withAnchor, anchor))

	newline := "\n"
	if strings.Contains(text, "\r\n") {
		newline = "\r\n"
	}
	return Onboarding{
		Text:       strings.Join(result, newline),
		AnchorLine: slices.Index(result, anchor) + 1,
		LinksLine:  slices.Index(result, changelog.LinksBegin) + 1,
		Baseline:   baseline,
	}
}

func newChangelog(baseline string) string {
	return InitHeader + "\n" + changelog.AnchorMarker(baseline) + "\n\n" + changelog.LinksBegin + "\n" + changelog.LinksEnd + "\n"
}

// changelogSetup is what init does to the changelog, planned before
// anything is written. An empty content leaves the file as it is.
type changelogSetup struct {
	Result
	content string
}

// describeOnboarding tells where the markers went, and the baseline.
func describeOnboarding(onboarding Onboarding) []Fact {
	anchor := Fact{words("release anchor on line "), number(strconv.Itoa(onboarding.AnchorLine))}
	if onboarding.Baseline == "" {
		anchor = append(anchor, words(", without a baseline"))
	} else {
		anchor = append(anchor, words(", with baseline "), number(onboarding.Baseline))
	}
	links := Fact{words("link markers on line "), number(strconv.Itoa(onboarding.LinksLine))}
	return []Fact{anchor, links}
}

func planChangelogSetup(path, baseline string) (changelogSetup, error) {
	existing, found, err := files.ReadOptional(path)
	if err != nil {
		return changelogSetup{}, err
	}
	if !found {
		return changelogSetup{Result: Result{Path: path, Action: Created}, content: newChangelog(baseline)}, nil
	}

	hasMarkers := changelog.HasAnchor(existing) || changelog.HasLinksMarker(existing)
	if hasMarkers {
		if baseline != "" {
			return changelogSetup{}, usage.Errorf("init: %s has wlz markers already, change its baseline there", files.Display(path))
		}
		return changelogSetup{Result: Result{Path: path, Action: Kept, Facts: []Fact{{words("it has wlz markers already")}}}}, nil
	}
	if strings.TrimSpace(existing) == "" {
		return changelogSetup{Result: Result{Path: path, Action: Updated, Facts: []Fact{{words("filled the empty file")}}}, content: newChangelog(baseline)}, nil
	}

	onboarding := OnboardChangelog(existing, baseline)
	return changelogSetup{Result: Result{Path: path, Action: Updated, Facts: describeOnboarding(onboarding)}, content: onboarding.Text}, nil
}

func applyChangelogSetup(setup changelogSetup) (Result, error) {
	switch {
	case setup.content == "":
		return setup.Result, nil
	case setup.Action == Created:
		created, err := files.WriteNew(setup.Path, setup.content)
		if err == nil && !created {
			err = fmt.Errorf("init: %s appeared while init ran", files.Display(setup.Path))
		}
		return setup.Result, err
	}
	return setup.Result, files.Write(setup.Path, setup.content)
}

// repositorySource is the repository URL for the configuration, and how
// init found it.
type repositorySource struct {
	url   string
	facts []Fact
}

// findRepositoryURL picks the repository URL: the given one, or the web
// address of the origin remote. It never repeats the remote itself, which
// may hold credentials.
func findRepositoryURL(directory, given string) repositorySource {
	if given != "" {
		return repositorySource{url: given, facts: []Fact{{words("repositoryUrl "), webAddress(given), words(" from --repository")}}}
	}
	remote, hasRemote := git.OriginURL(directory)
	if url, ok := git.WebURLOfRemote(remote); hasRemote && ok {
		return repositorySource{url: url, facts: []Fact{{words("repositoryUrl "), webAddress(url), words(" from the origin remote")}}}
	}
	reason := "no origin remote"
	if hasRemote {
		reason = "the origin remote has no web address"
	}
	return repositorySource{facts: []Fact{{words(reason)}, {words("links stay off until you set repositoryUrl")}}}
}

// Options are the choices of "wlz init" that override what it would
// detect. Empty fields leave the choice to init.
type Options struct {
	// Baseline names the newest release from before wandelzeug.
	Baseline string
	// RepositoryURL is the web address of the repository for compare links.
	RepositoryURL string
}

// createIfMissing creates a file unless it exists.
func createIfMissing(path, content string) (Result, error) {
	created, err := files.WriteNew(path, content)
	if err != nil {
		return Result{}, err
	}
	if created {
		return Result{Path: path, Action: Created}, nil
	}
	return Result{Path: path, Action: Kept}, nil
}

// InitProject sets up wandelzeug in a directory: the configuration, the
// unreleased directory, and a changelog with the markers. An existing
// changelog only gets the markers added, as OnboardChangelog describes.
// It fails when a configuration exists already, before it writes anything.
func InitProject(directory string, options Options) ([]Result, error) {
	if err := config.CheckOldName(directory); err != nil {
		return nil, fmt.Errorf("init: %w", err)
	}
	configPath := filepath.Join(directory, config.ConfigFile)
	exists, err := files.Exists(configPath)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("init: %s exists already", files.Display(configPath))
	}

	repository := findRepositoryURL(directory, options.RepositoryURL)
	text := InitConfig(repository.url)
	p, err := newProject(directory, text)
	if err != nil {
		return nil, err
	}
	changelogPlan, err := planChangelogSetup(p.ChangelogPath(), options.Baseline)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		return nil, err
	}
	if _, err := files.WriteNew(configPath, text); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(p.UnreleasedPath(), 0o755); err != nil {
		return nil, err
	}
	return writeInitFiles(p, configPath, repository.facts, changelogPlan)
}

func newProject(directory, text string) (*project.Project, error) {
	raw, err := yamlvalue.Parse(text)
	if err != nil {
		return nil, err
	}
	return project.New(directory, raw)
}

// writeInitFiles writes the files besides the configuration and reports
// what init did to each.
func writeInitFiles(p *project.Project, configPath string, repositoryFacts []Fact, changelogPlan changelogSetup) ([]Result, error) {
	results := []Result{{Path: configPath, Action: Created, Facts: repositoryFacts}}
	initFiles := []struct{ path, content string }{
		{filepath.Join(p.UnreleasedPath(), ".gitkeep"), ""},
		{filepath.Join(p.ChangesPath(), ".gitignore"), initGitignore},
	}
	for _, file := range initFiles {
		result, err := createIfMissing(file.path, file.content)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	result, err := applyChangelogSetup(changelogPlan)
	if err != nil {
		return nil, err
	}
	return append(results, result), nil
}
