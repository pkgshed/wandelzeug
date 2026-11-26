package checks

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changelog"
	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/git"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/versions"
)

// ReleaseDiff is a range that releases change files: it deletes them and
// adds releases to the changelog whose data blocks hold exactly their
// entries.
type ReleaseDiff struct {
	// Releases names the releases that the range adds to the changelog, in
	// the order of the changelog.
	Releases []string
	// Deleted counts the change files that the range deletes, empty
	// changes included.
	Deleted int
	// Problems are the entries that the deleted change files and the new
	// releases do not share.
	Problems []Problem
}

// IsRelease reports whether the range adds a release to the changelog,
// which makes it a release diff.
func (d ReleaseDiff) IsRelease() bool {
	return len(d.Releases) > 0
}

// showAt reads a file at a revision. The path is relative to the project
// root, which "./" makes git resolve against.
func showAt(p *project.Project, revision, path string) (string, error) {
	return git.Run(p.Root, "show", revision+":./"+path)
}

// changelogAt parses the changelog at a revision. A changelog that the
// range adds or deletes counts as one without releases on the side where
// it is missing.
func changelogAt(p *project.Project, base, revision string) (changelog.Document, []string, error) {
	path, err := filepath.Rel(p.Root, p.ChangelogPath())
	if err != nil {
		return changelog.Document{}, nil, err
	}
	path = filepath.ToSlash(path)
	missingFilter := "A"
	if revision == "HEAD" {
		missingFilter = "D"
	}
	missing, err := diffNames(p, base, missingFilter, path)
	if err != nil {
		return changelog.Document{}, nil, err
	}
	if len(missing) > 0 {
		return changelog.Document{}, nil, nil
	}
	text, err := showAt(p, revision, path)
	if err != nil {
		return changelog.Document{}, nil, err
	}
	document, problems := changelog.Parse(text)
	return document, problems, nil
}

// newSections lists the releases of the new changelog that the old one
// lacks, in the order of the new changelog.
func newSections(old, current changelog.Document) []changelog.ReleaseSection {
	var added []changelog.ReleaseSection
	for _, section := range current.Releases {
		existed := slices.ContainsFunc(old.Releases, func(earlier changelog.ReleaseSection) bool {
			return versions.Compare(earlier.Version, section.Version) == 0
		})
		if !existed {
			added = append(added, section)
		}
	}
	return added
}

// metadataField is a front matter entry in the key of an entry.
type metadataField struct {
	Key   string
	Value any
}

// entryKey identifies an entry by what it says, whatever file or release
// holds it: its kind without regard to case, whether it breaks, its front
// matter in the order of the keys, and its body.
func entryKey(change changes.Change) string {
	fields := make([]metadataField, len(change.Metadata))
	for index, entry := range change.Metadata {
		fields[index] = metadataField{Key: entry.Key, Value: entry.Value.View()}
	}
	slices.SortStableFunc(fields, func(a, b metadataField) int { return strings.Compare(a.Key, b.Key) })
	encoded, err := json.Marshal(struct {
		Kind     string
		Breaking bool
		Metadata []metadataField
		Body     string
	}{strings.ToLower(strings.TrimSpace(change.Kind)), change.Breaking, fields, change.Body})
	if err != nil {
		panic(fmt.Sprintf("encode the key of an entry: %v", err))
	}
	return string(encoded)
}

// firstLine is the first line of a body, which names an entry in messages.
func firstLine(body string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(body), "\n")
	return line
}

// releaseList names releases in a message, such as "release 1.5.0" or
// "releases 1.5.0 and 1.4.3".
func releaseList(names []string) string {
	if len(names) == 1 {
		return "release " + names[0]
	}
	return "releases " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// deletedEntry is a change that a deleted change file recorded.
type deletedEntry struct {
	path   string
	change changes.Change
}

// readDeleted reads the change files that the range deletes as they were at
// the merge base. Empty changes hold no entry, and a file that does not
// parse is a problem.
func readDeleted(p *project.Project, base string, paths []string) ([]deletedEntry, []Problem, error) {
	var entries []deletedEntry
	var problems []Problem
	for _, path := range paths {
		text, err := showAt(p, base, path)
		if err != nil {
			return nil, nil, err
		}
		file, err := changes.ParseChangeFile(text, p.Config.Kinds)
		absolute := filepath.Join(p.Root, filepath.FromSlash(path))
		if err != nil {
			problems = append(problems, Problem{Path: absolute, Message: "deleted, but it does not parse at the merge base: " + err.Error()})
			continue
		}
		if change, isChange := file.(changes.Change); isChange {
			entries = append(entries, deletedEntry{path: absolute, change: change})
		}
	}
	return entries, problems, nil
}

// compareEntries matches the entries of the deleted change files with those
// of the new releases, as multisets. It reports each deleted entry that no
// release holds, and each entry of a release that no deleted file records.
func compareEntries(p *project.Project, deleted []deletedEntry, sections []changelog.ReleaseSection, names []string) []Problem {
	pending := map[string]int{}
	for _, entry := range deleted {
		pending[entryKey(entry.change)]++
	}

	var problems []Problem
	for _, section := range sections {
		for _, change := range section.Data.Changes {
			key := entryKey(change)
			if pending[key] > 0 {
				pending[key]--
				continue
			}
			message := fmt.Sprintf("line %d: release %s holds an entry of kind %s that no deleted change file records: %s",
				section.Begin+1, section.Name, jsontext.Quote(change.Kind), jsontext.Quote(firstLine(change.Body)))
			problems = append(problems, Problem{Path: p.ChangelogPath(), Message: message})
		}
	}
	for _, entry := range deleted {
		key := entryKey(entry.change)
		if pending[key] > 0 {
			pending[key]--
			problems = append(problems, Problem{Path: entry.path, Message: fmt.Sprintf("deleted, but %s lacks its entry", releaseList(names))})
		}
	}
	return problems
}

// FindReleaseDiff compares the change files that the commits from the
// merge base to HEAD delete with the entries of the releases that they add
// to the changelog. It reads the deleted files and the old changelog at the
// merge base and the new changelog at HEAD, so uncommitted files do not
// count. A range that adds no release is no release diff.
func FindReleaseDiff(p *project.Project, base string) (ReleaseDiff, error) {
	old, _, err := changelogAt(p, base, base)
	if err != nil {
		return ReleaseDiff{}, err
	}
	current, problems, err := changelogAt(p, base, "HEAD")
	if err != nil || len(problems) > 0 {
		// The check of the changelog reports problems with its markers.
		return ReleaseDiff{}, err
	}
	sections := newSections(old, current)
	if len(sections) == 0 {
		return ReleaseDiff{}, nil
	}

	var diff ReleaseDiff
	var withData []changelog.ReleaseSection
	for _, section := range sections {
		diff.Releases = append(diff.Releases, section.Name)
		if section.Data == nil {
			message := fmt.Sprintf("line %d: release %s has no data block, so its entries cannot be compared with the deleted change files", section.Begin+1, section.Name)
			diff.Problems = append(diff.Problems, Problem{Path: p.ChangelogPath(), Message: message})
			continue
		}
		withData = append(withData, section)
	}

	paths, err := fragmentNames(p, base, "D")
	if err != nil {
		return ReleaseDiff{}, err
	}
	diff.Deleted = len(paths)
	if len(withData) < len(sections) {
		// Without the data of every new release, a comparison would only
		// repeat that entries are missing.
		return diff, nil
	}
	deleted, unparsed, err := readDeleted(p, base, paths)
	if err != nil {
		return ReleaseDiff{}, err
	}
	diff.Problems = append(diff.Problems, unparsed...)
	diff.Problems = append(diff.Problems, compareEntries(p, deleted, withData, diff.Releases)...)
	return diff, nil
}
