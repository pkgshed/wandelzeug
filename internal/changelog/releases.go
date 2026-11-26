package changelog

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/markdown"
	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/snapshot"
	"github.com/pkgshed/wandelzeug/internal/templates"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// BumpArgument names a bump instead of a version: major, minor, patch, or
// auto, which picks the bump from the unreleased changes.
type BumpArgument string

// Auto picks the bump from the kinds of the unreleased changes.
const Auto BumpArgument = "auto"

// BumpArguments lists the arguments that name a bump.
var BumpArguments = []string{"major", "minor", "patch", string(Auto)}

// Target is what a release gets as its version: the version it names, or
// a bump of the latest release when Bump is set.
type Target struct {
	Version versions.Version
	Bump    BumpArgument
}

// ParseTarget parses a release target, such as "1.4.0" or "auto".
func ParseTarget(text string) (Target, bool) {
	if slices.Contains(BumpArguments, text) {
		return Target{Bump: BumpArgument(text)}, true
	}
	version, ok := versions.Parse(text)
	return Target{Version: version}, ok
}

// changeBump is the bump of one change: major when it breaks, and the bump
// of its kind otherwise, which may be none.
func changeBump(change changes.Change, kinds []config.Kind) versions.Bump {
	if change.Breaking {
		return versions.Major
	}
	kind, _ := config.FindKind(kinds, change.Kind)
	return kind.Bump
}

// AutoBump picks the most significant bump among the changes.
func AutoBump(all []changes.Change, kinds []config.Kind) (versions.Bump, error) {
	if len(all) == 0 {
		return "", errors.New("auto bump: no unreleased changes")
	}
	bumps := make([]versions.Bump, len(all))
	for index, change := range all {
		bumps[index] = changeBump(change, kinds)
	}
	for _, candidate := range versions.Bumps {
		if slices.Contains(bumps, candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("auto bump: no unreleased change has a kind with a bump")
}

// bumpBase is the version that bumps start from: the latest stable
// release, or 0.0.0 when nothing is released yet. The releases come
// newest first. Prereleases are skipped because a patch bump of 2.0.0-rc.1
// would otherwise yield 2.0.1 instead of a successor to the stable line.
func bumpBase(releases []Release) versions.Version {
	for _, release := range releases {
		if release.Version.IsStable() {
			return release.Version
		}
	}
	return versions.Zero
}

// NextVersion bumps the latest stable release, or 0.0.0 when nothing is
// released yet.
func NextVersion(releases []Release, bump versions.Bump) versions.Version {
	return bumpBase(releases).Raise(bump)
}

// bumpRank is the place of a bump among versions.Bumps, so a lower rank is
// a more significant bump.
func bumpRank(bump versions.Bump) int {
	return slices.Index(versions.Bumps, bump)
}

// BelowFloorError is an explicit bump below the bump that the unreleased
// changes need, the floor. It names the change file that needs the floor.
type BelowFloorError struct {
	Bump  versions.Bump
	Floor versions.Bump
	// Fragment is the first change, in changelog order, that needs the
	// floor.
	Fragment changes.Fragment
}

func (e *BelowFloorError) Error() string {
	reason := "as a change of kind " + jsontext.Quote(e.Fragment.Kind)
	if e.Fragment.Breaking {
		reason = "as a breaking change"
	}
	return fmt.Sprintf("the bump %s is below %s, which %s needs %s", e.Bump, e.Floor, files.Display(e.Fragment.Path), reason)
}

// checkFloor fails with a *BelowFloorError when an explicit bump is below
// the bump that "auto" would pick, after the bump strategy. Changes whose
// kinds have no bump set no floor.
func checkFloor(bump versions.Bump, fragments []changes.Fragment, releases []Release, settings config.Config) error {
	floor, err := AutoReleaseBump(releases, fragmentChanges(fragments), settings)
	if err != nil || bumpRank(bump) <= bumpRank(floor) {
		return nil
	}
	base := bumpBase(releases)
	for _, fragment := range fragments {
		needed := versions.ApplyBumpStrategy(changeBump(fragment.Change, settings.Kinds), base, settings.BumpStrategy)
		if needed == floor {
			return &BelowFloorError{Bump: bump, Floor: floor, Fragment: fragment}
		}
	}
	return nil
}

// AutoReleaseBump is the bump of "auto": the most significant bump among
// the changes, adjusted to the bump strategy for the version that it
// raises. While the latest stable release is 0.y.z, "auto" leaves it only
// when the strategy is literal.
func AutoReleaseBump(releases []Release, all []changes.Change, settings config.Config) (versions.Bump, error) {
	bump, err := AutoBump(all, settings.Kinds)
	if err != nil {
		return "", err
	}
	return versions.ApplyBumpStrategy(bump, bumpBase(releases), settings.BumpStrategy), nil
}

var trailingLineBreaks = regexp.MustCompile(`\n+$`)

// asLines ends a format with exactly one line break, so its partial fills
// whole lines.
func asLines(template *templates.Template) string {
	return trailingLineBreaks.ReplaceAllString(template.Source, "") + "\n"
}

// releasePartials are the formats, as the partials that releaseTemplate
// places.
func releasePartials(compiled project.Templates) map[string]string {
	return map[string]string{
		"version": asLines(compiled.Version),
		"kind":    asLines(compiled.Kind),
		"change":  asLines(compiled.Change),
	}
}

// changeEntries returns the entries of one change of a kind, each with the
// front matter, the kind, whether the change breaks, and whether its kind
// always breaks. A body that holds only list items yields one entry per
// item, with the item as body, its marker, and its text. Any other body
// yields one entry, whose text is the whole body and whose marker is empty.
func changeEntries(change changes.Change, kind config.Kind) []templates.View {
	entry := func(body, marker, text string) templates.View {
		view := change.Metadata.View()
		view["kind"] = change.Kind
		view["breaking"] = change.Breaking
		view["kindBreaks"] = kind.Breaking == config.AlwaysBreaks
		view["body"] = body
		view["marker"] = marker
		view["text"] = text
		return view
	}

	items, onlyItems := markdown.ListItems(change.Body)
	if !onlyItems {
		return []templates.View{entry(change.Body, "", change.Body)}
	}
	entries := make([]templates.View, len(items))
	for index, item := range items {
		entries[index] = entry(item.Body, item.Marker, item.Text)
	}
	return entries
}

// kindViews groups the changes by kind in the configured order and leaves
// out kinds without changes.
func kindViews(kinds []config.Kind, all []changes.Change) []templates.View {
	var views []templates.View
	for _, kind := range kinds {
		var entries []templates.View
		for _, change := range all {
			if change.Kind == kind.Label {
				entries = append(entries, changeEntries(change, kind)...)
			}
		}
		if len(entries) > 0 {
			views = append(views, templates.View{"kind": kind.Label, "changes": entries})
		}
	}
	return views
}

// ReleaseValues is what templates know about a release besides its changes.
type ReleaseValues struct {
	// Version is the release name with the version prefix, such as "1.1.2".
	Version string
	Date    versions.IsoDate
	// Tag is the git tag with the tag prefix, such as "v1.1.2".
	Tag string
	// PreviousVersion and PreviousTag name the release that this one
	// follows, and are empty for a first release.
	PreviousVersion string
	PreviousTag     string
}

// View returns the values for a template. A first release has no previous
// version or tag, which sections in templates test for.
func (v ReleaseValues) View() templates.View {
	view := templates.View{
		"version":         v.Version,
		"date":            string(v.Date),
		"tag":             v.Tag,
		"previousVersion": nil,
		"previousTag":     nil,
	}
	if v.PreviousTag != "" {
		view["previousVersion"] = v.PreviousVersion
		view["previousTag"] = v.PreviousTag
	}
	return view
}

// PreviousRelease picks the release that a new version follows: the
// highest known release below it. A hotfix such as 1.4.3 thus follows
// 1.4.2, even after 1.5.0.
func PreviousRelease(releases []Release, version versions.Version) (Release, bool) {
	var previous Release
	found := false
	for _, release := range releases {
		isBelow := versions.Compare(release.Version, version) < 0
		isHigher := !found || versions.Compare(release.Version, previous.Version) > 0
		if isBelow && isHigher {
			previous, found = release, true
		}
	}
	return previous, found
}

// NewReleaseValues describes a new release for the templates, with names
// in the configured prefixes.
func NewReleaseValues(settings config.Config, version versions.Version, date versions.IsoDate, releases []Release) ReleaseValues {
	values := ReleaseValues{
		Version: version.Format(settings.VersionPrefix),
		Date:    date,
		Tag:     version.Format(settings.TagPrefix),
	}
	if previous, found := PreviousRelease(releases, version); found {
		values.PreviousVersion = previous.Version.Format(settings.VersionPrefix)
		values.PreviousTag = previous.Version.Format(settings.TagPrefix)
	}
	return values
}

// RenderRelease renders a release through releaseTemplate. The template
// sees the release values and kinds, where each kind has a kind and its
// changes.
func RenderRelease(p *project.Project, values ReleaseValues, all []changes.Change) (string, error) {
	view := values.View()
	view["kinds"] = kindViews(p.Config.Kinds, all)
	rendered, err := p.Templates.Release.RenderWithPartials(view, releasePartials(p.Templates))
	if err != nil {
		return "", fmt.Errorf("render releaseTemplate: %w", err)
	}
	return strings.TrimSpace(rendered), nil
}

// RenderTagMessage renders the tag message of a release through
// tagTemplate. The template sees what releaseTemplate sees, and the
// references of the notes, each with its label and its url. Blank lines
// around the message do not count.
func RenderTagMessage(p *project.Project, values ReleaseValues, all []changes.Change, references []project.Reference) (string, error) {
	view := values.View()
	view["kinds"] = kindViews(p.Config.Kinds, all)
	referenceViews := make([]templates.View, len(references))
	for index, reference := range references {
		referenceViews[index] = templates.View{"label": reference.Label, "url": reference.URL}
	}
	view["references"] = referenceViews

	rendered, err := p.Templates.Tag.RenderWithPartials(view, releasePartials(p.Templates))
	if err != nil {
		return "", fmt.Errorf("render tagTemplate: %w", err)
	}
	return strings.TrimSpace(rendered), nil
}

func repositoryURLOf(p *project.Project) string {
	return strings.TrimRight(p.Config.RepositoryURL, "/")
}

// LinksLackRepository reports whether links are off because linkFormat
// needs repositoryUrl, which is empty.
func LinksLackRepository(p *project.Project) bool {
	return slices.Contains(p.Templates.Link.Names, "repositoryUrl") && repositoryURLOf(p) == ""
}

// RenderLink renders the link definition of a release. It reports false
// when links are off: with an empty linkFormat, and with a linkFormat that
// needs repositoryUrl while repositoryUrl is empty.
func RenderLink(p *project.Project, values ReleaseValues) (string, bool) {
	link := p.Templates.Link
	if strings.TrimSpace(link.Source) == "" || LinksLackRepository(p) {
		return "", false
	}
	view := values.View()
	view["repositoryUrl"] = repositoryURLOf(p)
	return strings.TrimSpace(link.Render(view)), true
}

// resolveTarget resolves a release target into a version, and the bump
// that yields it when the target is a bump. An explicit bump applies as
// given, whatever the bump strategy.
func resolveTarget(target Target, releases []Release, all []changes.Change, settings config.Config) (versions.Version, versions.Bump, error) {
	switch target.Bump {
	case "":
		return target.Version, "", nil
	case Auto:
		bump, err := AutoReleaseBump(releases, all, settings)
		if err != nil {
			return versions.Version{}, "", err
		}
		return NextVersion(releases, bump), bump, nil
	}
	bump := versions.Bump(target.Bump)
	return NextVersion(releases, bump), bump, nil
}

func rejectExistingRelease(releases []Release, version versions.Version) error {
	for _, release := range releases {
		if versions.Compare(release.Version, version) == 0 {
			return fmt.Errorf("release %s exists already in the changelog", release.Name)
		}
	}
	return nil
}

// InKindOrder orders changes by the configured order of their kinds, and
// keeps the order within each kind, as the notes have them. Kinds that the
// configuration lacks come last.
func InKindOrder(all []changes.Change, kinds []config.Kind) []changes.Change {
	rank := func(change changes.Change) int {
		index := slices.IndexFunc(kinds, func(kind config.Kind) bool {
			return strings.EqualFold(kind.Label, strings.TrimSpace(change.Kind))
		})
		if index < 0 {
			return len(kinds)
		}
		return index
	}
	ordered := slices.Clone(all)
	slices.SortStableFunc(ordered, func(a, b changes.Change) int { return rank(a) - rank(b) })
	return ordered
}

// newReleaseData is the data block of a new release: its date, its changes
// in kind order, and the hash of its notes.
func newReleaseData(date versions.IsoDate, all []changes.Change, kinds []config.Kind, notes string) ReleaseData {
	return ReleaseData{Date: date, Hash: HashNotes(notes), Changes: InKindOrder(all, kinds)}
}

// newLinks lists the link definitions that a new release adds: its own
// link, and the definitions of its references that the changelog lacks.
func newLinks(p *project.Project, document Document, values ReleaseValues, references []project.Reference) []string {
	var defined []string
	for _, definition := range document.LinkDefinitions() {
		defined = append(defined, project.NormalizeLabel(definition.Label))
	}

	var links []string
	if link, on := RenderLink(p, values); on {
		links = append(links, link)
	}
	for _, reference := range references {
		if !slices.Contains(defined, project.NormalizeLabel(reference.Label)) {
			links = append(links, reference.DefinitionLine())
		}
	}
	return links
}

// ReleasePlan is the changelog with a new release, and the change files
// that the release consumes.
type ReleasePlan struct {
	Path    string
	Version versions.Version
	// Bump is the bump from the latest stable release that yields the
	// version, after the bump strategy for "auto". It is empty when the
	// target names the version.
	Bump   versions.Bump
	Values ReleaseValues
	// Notes is the release as the template renders it, without markers.
	Notes string
	// Section is the release with its markers, and its data block when
	// releaseData is on, as batch inserts it.
	Section string
	// Links are the link definitions that batch inserts below the BEGIN
	// wlz:links marker.
	Links []string
	// References are the references in the notes, which a tag message
	// needs to define.
	References []project.Reference
	// TagMessage is the message of the tag that "wlz release" creates.
	TagMessage string
	// Content is the whole changelog after the insertion.
	Content string
	// Updates are the files besides the changelog that the replacements
	// rewrite.
	Updates   []project.FileUpdate
	Fragments []changes.Fragment
	// EmptyChanges are deleted by the release without a trace in the
	// changelog.
	EmptyChanges []changes.EmptyFragment
}

// NothingToRelease explains why there is nothing to release, which empty
// changes alone do not change.
func NothingToRelease(p *project.Project, empty int) string {
	directory := files.Display(p.UnreleasedPath())
	if empty == 0 {
		return "no unreleased changes in " + directory
	}
	return fmt.Sprintf("no notable changes in %s, only %s", directory, plural.Count(empty, "empty change"))
}

// NothingToReleaseError is a release without notable changes.
type NothingToReleaseError struct {
	Reason string
}

func (e *NothingToReleaseError) Error() string {
	return "batch: " + e.Reason
}

func nothingToRelease(p *project.Project, empty int) error {
	return &NothingToReleaseError{Reason: NothingToRelease(p, empty)}
}

func fragmentChanges(fragments []changes.Fragment) []changes.Change {
	all := make([]changes.Change, len(fragments))
	for index, fragment := range fragments {
		all[index] = fragment.Change
	}
	return all
}

// releaseVersion works out the version of a release of the fragments, and
// the bump that yields it. It checks the floor of an explicit bump, unless
// the request allows a bump below it, and refuses a version that the
// changelog has already.
func releaseVersion(p *project.Project, fragments []changes.Fragment, releases []Release, request ReleaseRequest) (versions.Version, versions.Bump, error) {
	target := request.Target
	isExplicitBump := target.Bump != "" && target.Bump != Auto
	if isExplicitBump && !request.BelowFloor {
		if err := checkFloor(versions.Bump(target.Bump), fragments, releases, p.Config); err != nil {
			return versions.Version{}, "", err
		}
	}
	version, bump, err := resolveTarget(target, releases, fragmentChanges(fragments), p.Config)
	if err != nil {
		return versions.Version{}, "", err
	}
	return version, bump, rejectExistingRelease(releases, version)
}

// Upcoming is the next release as "wlz next" predicts it, without its
// notes.
type Upcoming struct {
	// Pending reports whether the unreleased changes hold anything to
	// release. Without, Values names only the release that the next one
	// would follow, and Bump is empty.
	Pending bool
	Values  ReleaseValues
	Bump    versions.Bump
	// EmptyChanges counts the empty changes, which alone are nothing to
	// release.
	EmptyChanges int
}

// PlanNext predicts the next release from the inputs of the snapshot, as
// PlanRelease would plan it on the date, without rendering anything.
// Without changes to release, the prediction says so instead of failing,
// and names the latest release as the one that the next would follow.
func PlanNext(p *project.Project, inputs snapshot.Snapshot, bump BumpArgument, date versions.IsoDate) (Upcoming, error) {
	unreleased, err := changes.ParseUnreleased(p, inputs.Changes)
	if err != nil {
		return Upcoming{}, err
	}
	document, err := ParseDocument(inputs.Changelog)
	if err != nil {
		return Upcoming{}, err
	}
	releases := document.KnownReleases()
	if len(unreleased.Fragments) == 0 {
		return Upcoming{Values: latestValues(p.Config, releases), EmptyChanges: len(unreleased.Empty)}, nil
	}

	request := ReleaseRequest{Target: Target{Bump: bump}}
	version, resolved, err := releaseVersion(p, unreleased.Fragments, releases, request)
	if err != nil {
		return Upcoming{}, err
	}
	return Upcoming{Pending: true, Values: NewReleaseValues(p.Config, version, date, releases), Bump: resolved}, nil
}

// LatestRelease is the newest release in the changelog as "wlz latest"
// describes it.
type LatestRelease struct {
	// Name is the version as the changelog spells it.
	Name string
	// Values name the release, its tag, its date when the changelog
	// records it, and the release that it follows, the highest one below
	// it.
	Values ReleaseValues
	// Bump is the most significant part that changed from the latest
	// stable release below, or from 0.0.0, as a bump yields a release. A
	// baseline has none, because wandelzeug did not release it.
	Bump versions.Bump
}

// stableBelow is the highest stable release below a version, or 0.0.0.
func stableBelow(releases []Release, version versions.Version) versions.Version {
	base := versions.Zero
	for _, release := range releases {
		isCandidate := release.Version.IsStable() && versions.Compare(release.Version, version) < 0
		if isCandidate && versions.Compare(release.Version, base) > 0 {
			base = release.Version
		}
	}
	return base
}

// recordedDate is the date of a marked release: the date of its data
// block, or else the date in the heading that starts its notes and names
// its version. It is empty for a release without either, such as the
// baseline.
func recordedDate(document Document, release Release) versions.IsoDate {
	section, found := document.Section(release.Version)
	if !found {
		return ""
	}
	if section.Data != nil {
		return section.Data.Date
	}
	blocks := markdown.Blocks(document.CurrentNotes(section))
	if len(blocks) == 0 || blocks[0].Kind != markdown.Heading {
		return ""
	}
	named, ok := headingRelease(blocks[0])
	if !ok || versions.Compare(named.Version, release.Version) != 0 {
		return ""
	}
	date, _ := dateInHeading(blocks[0])
	return date
}

// DescribeLatest describes the newest release in the changelog, or the
// baseline. It reports false before the first release and without a
// baseline.
func DescribeLatest(settings config.Config, document Document) (LatestRelease, bool) {
	releases := document.KnownReleases()
	if len(releases) == 0 {
		return LatestRelease{}, false
	}
	latest := releases[0]
	date := recordedDate(document, latest)
	described := LatestRelease{Name: latest.Name, Values: NewReleaseValues(settings, latest.Version, date, releases)}
	isBaseline := len(document.Releases) == 0
	if isBaseline {
		return described, true
	}
	if bump, ok := versions.BumpBetween(stableBelow(releases, latest.Version), latest.Version); ok {
		described.Bump = bump
	}
	return described, true
}

// latestValues names the latest release as the one that a next release
// would follow, or nothing before the first release.
func latestValues(settings config.Config, releases []Release) ReleaseValues {
	if len(releases) == 0 {
		return ReleaseValues{}
	}
	latest := releases[0].Version
	return ReleaseValues{PreviousVersion: latest.Format(settings.VersionPrefix), PreviousTag: latest.Format(settings.TagPrefix)}
}

// ReleaseRequest is what a release asks for.
type ReleaseRequest struct {
	Target Target
	Date   versions.IsoDate
	// BelowFloor lets an explicit bump go below the bump that the
	// unreleased changes need, as "wlz release --force" does.
	BelowFloor bool
}

// PlanRelease plans the release of all unreleased changes without writing
// anything, from the inputs of the snapshot alone. The release name always
// carries the configured version prefix, and its tag the configured tag
// prefix. An explicit bump below the floor fails with a *BelowFloorError,
// unless the request allows it.
func PlanRelease(p *project.Project, inputs snapshot.Snapshot, request ReleaseRequest) (ReleasePlan, error) {
	unreleased, err := changes.ParseUnreleased(p, inputs.Changes)
	if err != nil {
		return ReleasePlan{}, err
	}
	if len(unreleased.Fragments) == 0 {
		return ReleasePlan{}, nothingToRelease(p, len(unreleased.Empty))
	}
	document, err := ParseDocument(inputs.Changelog)
	if err != nil {
		return ReleasePlan{}, err
	}

	all := fragmentChanges(unreleased.Fragments)
	releases := document.KnownReleases()
	version, bump, err := releaseVersion(p, unreleased.Fragments, releases, request)
	if err != nil {
		return ReleasePlan{}, err
	}

	plan := ReleasePlan{
		Path:         p.ChangelogPath(),
		Version:      version,
		Bump:         bump,
		Values:       NewReleaseValues(p.Config, version, request.Date, releases),
		Fragments:    unreleased.Fragments,
		EmptyChanges: unreleased.Empty,
	}
	return plan, plan.render(p, inputs, document, all)
}

// render fills in what the plan derives from the notes of the release.
func (plan *ReleasePlan) render(p *project.Project, inputs snapshot.Snapshot, document Document, all []changes.Change) error {
	var err error
	if plan.Notes, err = RenderRelease(p, plan.Values, all); err != nil {
		return err
	}
	var data *ReleaseData
	if p.Config.ReleaseData {
		released := newReleaseData(plan.Values.Date, all, p.Config.Kinds, plan.Notes)
		data = &released
	}
	plan.Section = FormatReleaseSection(plan.Values.Version, data, plan.Notes)
	plan.References = p.FindReferences(plan.Notes)
	plan.Links = newLinks(p, document, plan.Values, plan.References)
	if len(plan.Links) > 0 && document.Links == nil {
		return fmt.Errorf(
			"%s: no %s marker for the link definitions of %s, add the BEGIN and END wlz:links markers where the link definitions go",
			files.Display(p.ChangelogPath()), LinksBegin, plan.Values.Version,
		)
	}
	if plan.TagMessage, err = RenderTagMessage(p, plan.Values, all, plan.References); err != nil {
		return err
	}
	if plan.Content, err = document.InsertRelease(plan.Section, plan.Links); err != nil {
		return err
	}
	plan.Updates, err = project.PlanReplacements(p.Replacements, plan.Values.View(), inputs.ReadTarget)
	return err
}

// WriteRelease writes the changelog of a plan and the files that its
// replacements rewrite.
func WriteRelease(plan ReleasePlan) error {
	if err := files.Write(plan.Path, plan.Content); err != nil {
		return err
	}
	for _, update := range plan.Updates {
		if err := files.Write(update.Path, update.Content); err != nil {
			return err
		}
	}
	return nil
}

// RemoveChangeFiles deletes the change files that a release consumed,
// including the empty changes.
func RemoveChangeFiles(plan ReleasePlan) error {
	var paths []string
	for _, fragment := range plan.Fragments {
		paths = append(paths, fragment.Path)
	}
	for _, empty := range plan.EmptyChanges {
		paths = append(paths, empty.Path)
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}
