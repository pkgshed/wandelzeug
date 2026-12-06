// Package snapshot reads every input of a release into memory once: the
// configuration, the changelog, and the unreleased change files, which the
// engine contract of freigabezeug calls the change data. A release plans
// from these bytes alone, and the state token hashes exactly them, so a
// release that matches a token renders from the inputs that the token
// describes.
package snapshot

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"hash"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/changes"
	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/project"
)

// TokenPrefix names the version of the token format, so a later format
// never passes for this one.
const TokenPrefix = "wlz1:"

// Snapshot holds the inputs of a release as one read found them.
type Snapshot struct {
	Root      string
	Config    files.Content
	Changelog files.Content
	// Changes are the change files of the unreleased directory, in the
	// order of their names.
	Changes []files.Content
}

// Read reads the inputs of a release of the project. The configuration is
// the one that the project was loaded from, so it is read only once too.
func Read(p *project.Project) (Snapshot, error) {
	snapshot := Snapshot{
		Root:   p.Root,
		Config: files.Content{Path: filepath.Join(p.Root, config.ConfigFile), Text: p.ConfigSource, Found: true},
	}
	var err error
	if snapshot.Changelog, err = files.ReadContent(p.ChangelogPath()); err != nil {
		return Snapshot{}, err
	}
	if snapshot.Changes, err = changes.ReadFragmentFiles(p); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

// relativePath is a path relative to the root with "/" separators, so the
// token is the same on every operating system.
func (s Snapshot) relativePath(path string) string {
	relative, err := filepath.Rel(s.Root, path)
	if err != nil {
		relative = path
	}
	return filepath.ToSlash(relative)
}

// byPath orders files by their relative paths, byte by byte. Paths within
// one snapshot are unique, so the order is total.
func (s Snapshot) byPath(contents []files.Content) []files.Content {
	sorted := slices.Clone(contents)
	slices.SortFunc(sorted, func(a, b files.Content) int {
		return strings.Compare(s.relativePath(a.Path), s.relativePath(b.Path))
	})
	return sorted
}

// writeField writes a field of the token input: its length as eight bytes,
// then its bytes. The length keeps fields apart, so bytes that move from
// one field into the next change the input.
func writeField(digest hash.Hash, field string) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(field)))
	digest.Write(length[:])
	digest.Write([]byte(field))
}

// writeFile writes a file of the token input: what it is, its path, whether
// it exists, and its text.
func (s Snapshot) writeFile(digest hash.Hash, role string, content files.Content) {
	writeField(digest, role)
	writeField(digest, s.relativePath(content.Path))
	presence := "missing"
	if content.Found {
		presence = "present"
	}
	writeField(digest, presence)
	writeField(digest, content.Text)
}

// Token is the state token of the inputs: TokenPrefix and the SHA-256 of
// the engine and every input, in URL-safe base64 without padding. The
// engine names the program and its version, so a token from another
// version never matches. Change files count in the order of their paths.
// Times, git and the environment stay out, because they do not change what
// a release writes.
func (s Snapshot) Token(engine string) string {
	digest := sha256.New()
	writeField(digest, "engine")
	writeField(digest, engine)
	s.writeFile(digest, "config", s.Config)
	s.writeFile(digest, "changelog", s.Changelog)
	for _, change := range s.byPath(s.Changes) {
		s.writeFile(digest, "change", change)
	}
	return TokenPrefix + base64.RawURLEncoding.EncodeToString(digest.Sum(nil))
}
