package markdown

import (
	"reflect"
	"strings"
	"testing"
)

func TestBlocksKnowTheirLinesAndKeepTheSourceOfListItems(t *testing.T) {
	text := strings.Join([]string{
		"## [1.4.2] - 2025-03-02",
		"",
		"### Added",
		"",
		"- One",
		"  continued",
		"",
		"- Two",
		"",
		"Some paragraph.",
		"",
		"```sh",
		"## not a heading",
		"```",
		"",
		"[`1.4.2`]: https://example.com",
	}, "\n")

	want := []Block{
		{Kind: Heading, Depth: 2, Text: "[1.4.2] - 2025-03-02", First: 0, Last: 0},
		{Kind: Heading, Depth: 3, Text: "Added", First: 2, Last: 2},
		{Kind: List, Items: []string{"- One\n  continued", "- Two"}, First: 4, Last: 7},
		{Kind: Other, Name: "paragraph", First: 9, Last: 9},
		{Kind: Other, Name: "code", First: 11, Last: 13},
		{Kind: Definition, Label: "`1.4.2`", First: 15, Last: 15},
	}
	if got := Blocks(text); !reflect.DeepEqual(got, want) {
		t.Errorf("Blocks =\n%+v\nwant\n%+v", got, want)
	}
}

func TestLeadingBlankLinesCountTowardsTheLinesOfTheFirstBlock(t *testing.T) {
	want := []Block{{Kind: Heading, Depth: 1, Text: "Title", First: 2, Last: 2}}
	if got := Blocks("\n\n# Title\n"); !reflect.DeepEqual(got, want) {
		t.Errorf("Blocks = %+v, want %+v", got, want)
	}
}

func TestBlocksTellDefinitionsApartFromTheParagraphAfterThem(t *testing.T) {
	text := "[a]: https://a\n[B c]:\n  https://b 'title'\nText after\n"
	want := []Block{
		{Kind: Definition, Label: "a", First: 0, Last: 0},
		{Kind: Definition, Label: "B c", First: 1, Last: 2},
		{Kind: Other, Name: "paragraph", First: 3, Last: 3},
	}
	if got := Blocks(text); !reflect.DeepEqual(got, want) {
		t.Errorf("Blocks = %+v, want %+v", got, want)
	}
}

func TestListItemsSplitEachTopLevelItemIntoItsMarkerAndItsText(t *testing.T) {
	items, ok := ListItems("* One\n  continued\n\n- Two\n  - nested\n\n10. Three")
	want := []ListItem{
		{Marker: "* ", Text: "One\n  continued", Body: "* One\n  continued"},
		{Marker: "- ", Text: "Two\n  - nested", Body: "- Two\n  - nested"},
		{Marker: "10. ", Text: "Three", Body: "10. Three"},
	}
	if !ok || !reflect.DeepEqual(items, want) {
		t.Errorf("ListItems = %+v, %v, want %+v", items, ok, want)
	}
}

func TestListItemsFindNoItemsBesideOtherBlocks(t *testing.T) {
	for _, markdown := range []string{"A paragraph", "* One\n\nA paragraph", "```\n* code\n```", ""} {
		if items, ok := ListItems(markdown); ok {
			t.Errorf("ListItems(%q) = %+v, want none", markdown, items)
		}
	}
}

func TestBracketedLabelsFindLabelsOutsideCodeLinksAndEscapes(t *testing.T) {
	markdown := strings.Join([]string{
		"## [`1.6.0`] (2026-11-17)",
		"",
		"* Fixes [FOO-1] and [FOO-2], not `[FOO-3]`, \\[FOO-4\\], or [FOO-5](https://x)",
		"  - nested **[#42]**",
		"",
		"```",
		"[FOO-7]",
		"```",
	}, "\n")
	want := []string{"FOO-1", "FOO-2", "#42"}
	if got := BracketedLabels(markdown); !reflect.DeepEqual(got, want) {
		t.Errorf("BracketedLabels = %q, want %q", got, want)
	}
}

func TestReferencedLabelsFindTheReferencesThatResolveToADefinition(t *testing.T) {
	notes := strings.Join([]string{
		"## [`0.2.0`] (2026-11-18)",
		"",
		"* Fixes [FOO-1], [the bug][FOO-2], and [FOO-3][]",
		"* Not `[FOO-1]`, [FOO-4](https://x), \\[FOO-1\\], or [unknown]",
	}, "\n")
	definitions := []string{
		"[`0.2.0`]: https://a",
		"[FOO-1]: https://b",
		"[FOO-2]: https://c",
		"[FOO-3]: https://d",
		"[FOO-4]: https://e",
	}
	want := []string{"`0.2.0`", "foo-1", "foo-2", "foo-3"}
	if got := ReferencedLabels(notes, definitions); !reflect.DeepEqual(got, want) {
		t.Errorf("ReferencedLabels = %q, want %q", got, want)
	}
}

func TestNormalizeLabelIgnoresCaseAndRunsOfSpaces(t *testing.T) {
	if got := NormalizeLabel("  FOO   Bar "); got != "foo bar" {
		t.Errorf("NormalizeLabel = %q", got)
	}
}
