package yamlvalue

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/jsnum"
)

// fixtures holds what Bun.YAML wrote and read, as the TypeScript versions
// of wandelzeug did, so the Go version keeps existing files as they are.
type fixtures struct {
	Format []struct {
		Text string `json:"text"`
		YAML string `json:"yaml"`
	} `json:"format"`
	Numbers []struct {
		Repr string `json:"repr"`
		YAML string `json:"yaml"`
	} `json:"numbers"`
	Parse []struct {
		Text  string `json:"text"`
		Value any    `json:"value"`
	} `json:"parse"`
}

func loadFixtures(t *testing.T) fixtures {
	t.Helper()
	content, err := os.ReadFile("testdata/bun.json")
	if err != nil {
		t.Fatal(err)
	}
	var loaded fixtures
	if err := json.Unmarshal(content, &loaded); err != nil {
		t.Fatal(err)
	}
	return loaded
}

func TestFormatTextMatchesBun(t *testing.T) {
	for _, fixture := range loadFixtures(t).Format {
		if got := FormatText(fixture.Text); got != fixture.YAML {
			t.Errorf("FormatText(%q) = %s, want %s", fixture.Text, got, fixture.YAML)
		}
	}
}

func parseRepr(t *testing.T, repr string) float64 {
	t.Helper()
	switch repr {
	case "NaN":
		return math.NaN()
	case "Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	case "-0":
		return math.Copysign(0, -1)
	}
	number, err := strconv.ParseFloat(repr, 64)
	if err != nil {
		t.Fatal(err)
	}
	return number
}

func TestFormatNumberMatchesBun(t *testing.T) {
	for _, fixture := range loadFixtures(t).Numbers {
		if got := FormatNumber(parseRepr(t, fixture.Repr)); got != fixture.YAML {
			t.Errorf("FormatNumber(%s) = %s, want %s", fixture.Repr, got, fixture.YAML)
		}
	}
}

// describe writes a value in the shape of the fixtures: numbers as their
// JavaScript text, and mappings as lists of pairs, which keep their order.
func describe(value any) any {
	switch typed := value.(type) {
	case float64:
		if typed == 0 && math.Signbit(typed) {
			return map[string]any{"number": "-0"}
		}
		return map[string]any{"number": jsnum.Format(typed)}
	case []any:
		items := make([]any, len(typed))
		for index, item := range typed {
			items[index] = describe(item)
		}
		return items
	case *Mapping:
		pairs := make([]any, 0, typed.Len())
		for _, key := range typed.Keys() {
			item, _ := typed.Get(key)
			pairs = append(pairs, []any{key, describe(item)})
		}
		return map[string]any{"mapping": pairs}
	}
	return value
}

// normalize passes a value through JSON, so it compares with the fixtures.
func normalize(t *testing.T, value any) any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var decoded any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	return decoded
}

func TestParseMatchesBun(t *testing.T) {
	for _, fixture := range loadFixtures(t).Parse {
		value, err := Parse(fixture.Text)
		if err != nil {
			t.Errorf("Parse(%q): %v", fixture.Text, err)
			continue
		}
		got := normalize(t, describe(value))
		if !reflect.DeepEqual(got, fixture.Value) {
			t.Errorf("Parse(%q) = %v, want %v", fixture.Text, got, fixture.Value)
		}
	}
}

func TestParseReportsSyntaxErrors(t *testing.T) {
	if _, err := Parse("a: [unclosed"); err == nil {
		t.Error("Parse of an unclosed flow sequence succeeded")
	}
}

func TestMappingKeepsTheFirstPlaceOfAKey(t *testing.T) {
	mapping := NewMapping()
	mapping.Set("b", 1.0)
	mapping.Set("a", 2.0)
	mapping.Set("b", 3.0)
	rest := mapping.Without("a")
	if got := rest.Keys(); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("keys = %v", got)
	}
	if value, _ := rest.Get("b"); value != 3.0 {
		t.Errorf("b = %v, want 3", value)
	}
}
