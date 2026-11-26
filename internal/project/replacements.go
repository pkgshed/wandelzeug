package project

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/files"
	"github.com/pkgshed/wandelzeug/internal/templates"
)

// TargetPaths lists the files that the replacements change, each once, in
// the order of the replacements.
func TargetPaths(replacements []Replacement) []string {
	var paths []string
	for _, replacement := range replacements {
		if !slices.Contains(paths, replacement.Path) {
			paths = append(paths, replacement.Path)
		}
	}
	return paths
}

// Replacement keeps a version number in another file in step with the
// changelog, such as the version in package.json. It finds text in a file
// with a regular expression and puts a rendered template in its place.
type Replacement struct {
	// Setting names the setting that defines the replacement, such as
	// "replacements[0]".
	Setting string
	// Path is the absolute path of the file.
	Path string
	// Source is the regular expression as the configuration writes it.
	Source  string
	Find    *regexp.Regexp
	Replace *templates.Template
}

// CompilePattern compiles the pattern of a replacement. ^ and $ match at
// line breaks, as in changie, so a pattern can anchor to a line.
func CompilePattern(source string) (*regexp.Regexp, error) {
	pattern, err := regexp.Compile("(?m)" + source)
	if err != nil {
		return nil, fmt.Errorf("invalid regular expression: %s", strings.TrimPrefix(err.Error(), "error parsing regexp: "))
	}
	return pattern, nil
}

// compileReplacements compiles the replacements of a configuration. None
// may change the changelog, because the release would overwrite the
// replacement or the other way round.
func compileReplacements(root string, settings config.Config) ([]Replacement, error) {
	changelog := resolve(root, settings.ChangelogPath)
	replacements := make([]Replacement, 0, len(settings.Replacements))
	for index, entry := range settings.Replacements {
		setting := fmt.Sprintf("replacements[%d]", index)
		path := resolve(root, entry.Path)
		if path == changelog {
			return nil, fmt.Errorf("%s.path: the changelog takes no replacements", setting)
		}

		find, err := CompilePattern(entry.Find)
		if err != nil {
			return nil, fmt.Errorf("%s.find: %w", setting, err)
		}
		replace, err := parseTemplateWithNames(setting+".replace", entry.Replace, ReleaseValues)
		if err != nil {
			return nil, err
		}
		replacements = append(replacements, Replacement{
			Setting: setting,
			Path:    path,
			Source:  entry.Find,
			Find:    find,
			Replace: replace,
		})
	}
	return replacements, nil
}

// errNoMatch marks a replacement whose pattern matches nothing.
var errNoMatch = errors.New("no match")

// FileUpdate is a file that a release rewrites besides the changelog, with
// its new content.
type FileUpdate struct {
	Path    string
	Content string
}

// apply replaces every match in text. The rendered template goes in as it
// is, so a "$" in it never refers to a match. A pattern that matches
// nothing fails, because the file would silently keep an old version.
func (r Replacement) apply(text string, view templates.View) (string, error) {
	if !r.Find.MatchString(text) {
		return "", fmt.Errorf("%s.find: %w for /%s/", r.Setting, errNoMatch, r.Source)
	}
	return r.Find.ReplaceAllLiteralString(text, r.Replace.Render(view)), nil
}

// TargetReader returns the text of a file that replacements target, and
// whether it exists, such as files.ReadOptional or the files of a snapshot.
type TargetReader func(path string) (string, bool, error)

// updateFile reads a file and applies its replacements in their order.
func updateFile(path string, replacements []Replacement, view templates.View, read TargetReader) (FileUpdate, error) {
	context := "replace in " + files.Display(path)
	original, found, err := read(path)
	if err != nil {
		return FileUpdate{}, fmt.Errorf("%s: %w", context, err)
	}
	if !found {
		return FileUpdate{}, fmt.Errorf("%s: no such file", context)
	}

	content := original
	for _, replacement := range replacements {
		content, err = replacement.apply(content, view)
		if err != nil {
			return FileUpdate{}, fmt.Errorf("%s: %w", context, err)
		}
	}
	return FileUpdate{Path: path, Content: content}, nil
}

// PlanReplacements plans the file updates of the replacements without
// writing anything, from the files that the reader returns. Each file
// appears once, even when several replacements change it.
func PlanReplacements(replacements []Replacement, view templates.View, read TargetReader) ([]FileUpdate, error) {
	var paths []string
	byPath := map[string][]Replacement{}
	for _, replacement := range replacements {
		if _, seen := byPath[replacement.Path]; !seen {
			paths = append(paths, replacement.Path)
		}
		byPath[replacement.Path] = append(byPath[replacement.Path], replacement)
	}

	updates := make([]FileUpdate, 0, len(paths))
	for _, path := range paths {
		update, err := updateFile(path, byPath[path], view, read)
		if err != nil {
			return nil, err
		}
		updates = append(updates, update)
	}
	return updates, nil
}
