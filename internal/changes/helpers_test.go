package changes

import (
	"testing"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/project"
	"github.com/pkgshed/wandelzeug/internal/yamlvalue"
)

func parseYAML(t *testing.T, text string) any {
	t.Helper()
	raw, err := yamlvalue.Parse(text)
	if err != nil {
		t.Fatalf("parse YAML %q: %v", text, err)
	}
	return raw
}

func configWith(t *testing.T, settings string) config.Config {
	t.Helper()
	parsed, err := config.Parse(parseYAML(t, settings))
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func projectWith(t *testing.T, root, settings string) *project.Project {
	t.Helper()
	p, err := project.New(root, parseYAML(t, settings))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// meta builds metadata from keys and values in turn.
func meta(pairs ...any) Metadata {
	var metadata Metadata
	for index := 0; index+1 < len(pairs); index += 2 {
		key := pairs[index].(string)
		switch value := pairs[index+1].(type) {
		case string:
			metadata = metadata.With(key, Text(value))
		case int:
			metadata = metadata.With(key, Number(float64(value)))
		case float64:
			metadata = metadata.With(key, Number(value))
		case bool:
			metadata = metadata.With(key, Bool(value))
		}
	}
	return metadata
}

func change(kind, body string, metadata Metadata) Change {
	return Change{Kind: kind, Metadata: metadata, Body: body}
}

func breakingChange(kind, body string, metadata Metadata) Change {
	return Change{Kind: kind, Breaking: true, Metadata: metadata, Body: body}
}
