package changes

import (
	"cmp"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/slugs"
	"github.com/pkgshed/wandelzeug/internal/templates"
)

// FragmentID is the random ID in a change file name, such as "k7m2q": five
// characters of Crockford's base32 in lower case. Branches that record a
// change at the same time often pick the same sequence number, and the ID
// keeps their file names apart, so git merges them without a conflict.
type FragmentID string

const fragmentIDLength = 5

// crockfordBase32 is Crockford's base32 alphabet in lower case. It works
// on file systems that ignore case, and it leaves out i, l, o and u, so
// IDs rarely spell words.
const crockfordBase32 = "0123456789abcdefghjkmnpqrstvwxyz"

// EncodeFragmentID encodes five random bytes as an ID, one character per
// byte from its low five bits. 256 is a multiple of 32, so every character
// is equally likely.
func EncodeFragmentID(randomBytes []byte) (FragmentID, error) {
	if len(randomBytes) != fragmentIDLength {
		return "", fmt.Errorf("a fragment ID needs %d bytes, got %d", fragmentIDLength, len(randomBytes))
	}
	characters := make([]byte, len(randomBytes))
	for index, value := range randomBytes {
		characters[index] = crockfordBase32[value&0b11111]
	}
	return FragmentID(characters), nil
}

// RandomFragmentID draws a new random ID for a change file name.
func RandomFragmentID() FragmentID {
	randomBytes := make([]byte, fragmentIDLength)
	_, _ = rand.Read(randomBytes)
	id, _ := EncodeFragmentID(randomBytes)
	return id
}

// IsFragmentFile reports whether a file name is that of a change file.
func IsFragmentFile(name string) bool {
	return strings.HasSuffix(name, ".md") && !strings.HasPrefix(name, ".")
}

var sequencePrefix = regexp.MustCompile(`^(\d+)(?:-|\.md$)`)

// FragmentSequence reads the "nnn" sequence number from a file name.
func FragmentSequence(name string) (int, bool) {
	match := sequencePrefix.FindStringSubmatch(name)
	if match == nil {
		return 0, false
	}
	sequence, err := strconv.Atoi(match[1])
	return sequence, err == nil
}

// NextSequence returns the sequence number that follows every existing
// change file.
func NextSequence(names []string) int {
	highest := 0
	for _, name := range names {
		if !IsFragmentFile(name) {
			continue
		}
		if sequence, ok := FragmentSequence(name); ok {
			highest = max(highest, sequence)
		}
	}
	return highest + 1
}

// fragmentPrefix is the start of every change file name: "nnn-<id>".
func fragmentPrefix(sequence int, id FragmentID) string {
	return fmt.Sprintf("%03d-%s", sequence, id)
}

func fragmentNameValues(change Change, titleMaxLength int) templates.View {
	view := templates.View{}
	for _, entry := range change.Metadata {
		view[entry.Key] = slugs.Slugify(entry.Value.String())
	}
	view["kind"] = slugs.Slugify(change.Kind)
	view["title"] = slugs.Truncate(slugs.Slugify(slugs.DeriveTitle(change.Body)), titleMaxLength)
	return view
}

// FragmentFileName builds the file name "nnn-<id>-<fragmentName>.md" for a
// change.
func FragmentFileName(p *project.Project, sequence int, id FragmentID, change Change) string {
	prefix := fragmentPrefix(sequence, id)
	name := p.Templates.FragmentName.Render(fragmentNameValues(change, p.Config.TitleMaxLength))
	if name == "" {
		return prefix + ".md"
	}
	return prefix + "-" + name + ".md"
}

// EmptyFileName builds the file name "nnn-<id>-empty.md" for an empty change.
func EmptyFileName(sequence int, id FragmentID) string {
	return fragmentPrefix(sequence, id) + "-empty.md"
}

// writeNextFragment writes the text of a change file under the next free
// sequence number and returns its path.
func writeNextFragment(p *project.Project, name func(int, FragmentID) string, text string) (string, error) {
	directory := p.UnreleasedPath()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", err
	}
	names, err := files.List(directory)
	if err != nil {
		return "", err
	}

	path := filepath.Join(directory, name(NextSequence(names), RandomFragmentID()))
	created, err := files.WriteNew(path, text)
	if err != nil {
		return "", err
	}
	if !created {
		return "", fmt.Errorf("write %s: %w", files.Display(path), fs.ErrExist)
	}
	return path, nil
}

// RecordChange writes a change to the next free change file and returns
// its path.
func RecordChange(p *project.Project, change Change) (string, error) {
	name := func(sequence int, id FragmentID) string {
		return FragmentFileName(p, sequence, id, change)
	}
	return writeNextFragment(p, name, SerializeChange(change))
}

// RecordChangeFile writes a change or an empty change to the next free
// change file and returns its path.
func RecordChangeFile(p *project.Project, file ChangeFile) (string, error) {
	switch typed := file.(type) {
	case Change:
		return RecordChange(p, typed)
	case EmptyChange:
		return writeNextFragment(p, EmptyFileName, SerializeEmptyChange(typed))
	}
	return "", errors.New("record change: unknown kind of change file")
}

// Fragment is a change read from a change file in the unreleased directory.
type Fragment struct {
	Change
	Path string
	// Sequence is the "nnn" number of the file name, if Numbered.
	Sequence int
	Numbered bool
}

// EmptyFragment is an empty change read from the unreleased directory.
type EmptyFragment struct {
	EmptyChange
	Path string
}

// Unreleased holds the files of the unreleased directory.
type Unreleased struct {
	// Fragments holds the changes in changelog order.
	Fragments []Fragment
	Empty     []EmptyFragment
}

func parseFragmentFile(content files.Content, kinds []config.Kind) (ChangeFile, error) {
	file, err := ParseChangeFile(content.Text, kinds)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", files.Display(content.Path), err)
	}
	return file, nil
}

// ReadFragmentFiles reads the change files of the unreleased directory
// into memory, in the order of their names. Other files, such as
// .gitkeep, stay out.
func ReadFragmentFiles(p *project.Project) ([]files.Content, error) {
	directory := p.UnreleasedPath()
	names, err := files.List(directory)
	if err != nil {
		return nil, err
	}
	var contents []files.Content
	for _, name := range names {
		if !IsFragmentFile(name) {
			continue
		}
		content, err := files.ReadContent(filepath.Join(directory, name))
		if err != nil {
			return nil, err
		}
		contents = append(contents, content)
	}
	return contents, nil
}

// compareFragments orders fragments by sequence number, then by file name.
// Fragments without a number come last.
func compareFragments(a, b Fragment) int {
	return cmp.Or(
		cmp.Compare(sequenceOrder(a), sequenceOrder(b)),
		strings.Compare(filepath.Base(a.Path), filepath.Base(b.Path)),
	)
}

func sequenceOrder(fragment Fragment) int {
	if !fragment.Numbered {
		return int(^uint(0) >> 1)
	}
	return fragment.Sequence
}

// LoadUnreleased reads and parses all change files of the unreleased
// directory.
func LoadUnreleased(p *project.Project) (Unreleased, error) {
	contents, err := ReadFragmentFiles(p)
	if err != nil {
		return Unreleased{}, err
	}
	return ParseUnreleased(p, contents)
}

// ParseUnreleased parses change files that were read into memory, and
// orders the changes as the changelog lists them.
func ParseUnreleased(p *project.Project, contents []files.Content) (Unreleased, error) {
	var unreleased Unreleased
	for _, content := range contents {
		file, err := parseFragmentFile(content, p.Config.Kinds)
		if err != nil {
			return Unreleased{}, err
		}
		switch typed := file.(type) {
		case Change:
			sequence, numbered := FragmentSequence(filepath.Base(content.Path))
			unreleased.Fragments = append(unreleased.Fragments, Fragment{Change: typed, Path: content.Path, Sequence: sequence, Numbered: numbered})
		case EmptyChange:
			unreleased.Empty = append(unreleased.Empty, EmptyFragment{EmptyChange: typed, Path: content.Path})
		}
	}
	slices.SortFunc(unreleased.Fragments, compareFragments)
	return unreleased, nil
}
