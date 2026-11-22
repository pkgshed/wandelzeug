package markdown

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
	extast "github.com/yuin/goldmark/extension/ast"
)

// BlockKind names the kinds of blocks that wandelzeug tells apart.
type BlockKind int

const (
	// Heading is an ATX or setext heading.
	Heading BlockKind = iota
	// List is a bullet or ordered list.
	List
	// Definition is a link reference definition, such as "[1.4.2]: https://...".
	Definition
	// Other is any other block, such as a paragraph or a code block.
	Other
)

// Block is a top-level block of a Markdown document. Blank lines between
// blocks belong to none of them.
type Block struct {
	Kind BlockKind
	// First and Last are the indices of the first and the last line.
	First int
	Last  int

	// Depth is the level of a heading.
	Depth int
	// Text is the text of a heading after its # marks, as Markdown source.
	Text string
	// Items holds the Markdown source of each item of a list, with its
	// list marker.
	Items []string
	// Label is the label of a definition, such as "1.4.2" in "[1.4.2]: ...".
	Label string
	// Name names the kind of any other block, such as "paragraph" or "code".
	Name string
}

// otherNames names the other blocks as earlier versions of wandelzeug did.
var otherNames = map[ast.NodeKind]string{
	ast.KindParagraph:       "paragraph",
	ast.KindFencedCodeBlock: "code",
	ast.KindCodeBlock:       "code",
	ast.KindHTMLBlock:       "html",
	ast.KindBlockquote:      "blockquote",
	ast.KindThematicBreak:   "hr",
	extast.KindTable:        "table",
}

// Blocks splits Markdown into its top-level blocks. A block spans the
// lines from where it starts to the last line before the next block that
// is not blank.
func Blocks(markdown string) []Block {
	src := newSource(markdown)
	document := parse(src)

	var nodes []ast.Node
	for child := document.FirstChild(); child != nil; child = child.NextSibling() {
		nodes = append(nodes, child)
	}

	blocks := make([]Block, 0, len(nodes))
	for index, node := range nodes {
		end := src.lineCount()
		if index+1 < len(nodes) {
			end = src.lineOf(nodes[index+1].Pos())
		}
		first := src.lineOf(node.Pos())
		blocks = append(blocks, describeBlock(src, node, first, src.lastContentLine(first, end)))
	}
	return blocks
}

func describeBlock(src *source, node ast.Node, first, last int) Block {
	block := Block{First: first, Last: last}
	switch typed := node.(type) {
	case *ast.Heading:
		block.Kind = Heading
		block.Depth = typed.Level
		block.Text = headingText(src, typed)
	case *ast.List:
		block.Kind = List
		block.Items = listItemSources(src, typed, last)
	case *ast.LinkReferenceDefinition:
		block.Kind = Definition
		block.Label = definitionLabel(src.line(first))
	default:
		block.Kind = Other
		block.Name = otherName(node)
	}
	return block
}

func otherName(node ast.Node) string {
	if name, ok := otherNames[node.Kind()]; ok {
		return name
	}
	return strings.ToLower(node.Kind().String())
}

func headingText(src *source, heading *ast.Heading) string {
	lines := heading.Lines()
	parts := make([]string, 0, lines.Len())
	for index := range lines.Len() {
		segment := lines.At(index)
		parts = append(parts, string(segment.Value(src.text)))
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

// listItemSources returns the source of each item of a list. An item ends
// at the last line before the next item that is not blank.
func listItemSources(src *source, list *ast.List, listLast int) []string {
	var starts []int
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		starts = append(starts, src.lineOf(item.Pos()))
	}

	items := make([]string, 0, len(starts))
	for index, start := range starts {
		end := listLast + 1
		if index+1 < len(starts) {
			end = starts[index+1]
		}
		last := src.lastContentLine(start, end)
		items = append(items, strings.TrimRight(src.lines(start, last), " \t\r\n"))
	}
	return items
}

var definitionLabelPattern = regexp.MustCompile(`^\s*\[([^\]]*)\]:`)

// definitionLabel reads the label of a definition as it is written, which
// keeps its case and its spaces.
func definitionLabel(line string) string {
	match := definitionLabelPattern.FindStringSubmatch(line)
	if match == nil {
		return ""
	}
	return match[1]
}

// ListItem is an item of a top-level Markdown list, split into its marker
// and its text.
type ListItem struct {
	// Marker is the list marker with the spaces after it, such as "* " or "1. ".
	Marker string
	// Text is the item after its marker, with its continuation lines as they are.
	Text string
	// Body is the whole item: the marker and the text.
	Body string
}

var listMarker = regexp.MustCompile(`^\s*(?:[*+-]|\d{1,9}[.)])(?:[ \t]+|$)`)

func splitListItem(body string) ListItem {
	marker := listMarker.FindString(body)
	return ListItem{Marker: marker, Text: body[len(marker):], Body: body}
}

// ListItems splits Markdown into the items of its top-level lists. It
// reports false for Markdown that holds anything besides lists, such as a
// paragraph or a code block between them.
func ListItems(markdown string) ([]ListItem, bool) {
	blocks := Blocks(markdown)
	if len(blocks) == 0 {
		return nil, false
	}

	var items []ListItem
	for _, block := range blocks {
		if block.Kind != List {
			return nil, false
		}
		for _, item := range block.Items {
			items = append(items, splitListItem(item))
		}
	}
	return items, true
}
