package templates

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// tokenKind names what a token of a template stands for.
type tokenKind int

const (
	textToken       tokenKind = iota // literal text
	nameToken                        // {{name}}
	rawToken                         // {{&name}} or {{{name}}}
	sectionToken                     // {{#name}}
	invertedToken                    // {{^name}}
	closingToken                     // {{/name}}
	partialToken                     // {{>name}}
	commentToken                     // {{! comment }}
	delimitersToken                  // {{=<% %>=}}
)

// tagKinds maps the character after an opening tag to the kind of the tag.
var tagKinds = map[byte]tokenKind{
	'#': sectionToken,
	'^': invertedToken,
	'/': closingToken,
	'>': partialToken,
	'{': rawToken,
	'&': rawToken,
	'=': delimitersToken,
	'!': commentToken,
}

// token is one part of a parsed template. A section holds the tokens
// between its opening and its closing tag as children. A partial records
// where it stands on its line, which decides how its lines are indented.
type token struct {
	kind     tokenKind
	value    string
	children []*token

	indentation     string
	tagIndex        int
	lineHasNonSpace bool
}

// delimiters are the patterns of the current opening and closing tags.
type delimiters struct {
	opening      *regexp.Regexp
	closing      *regexp.Regexp
	closingCurly *regexp.Regexp
}

var (
	defaultDelimiters = compileDelimiters("{{", "}}")
	whitespace        = regexp.MustCompile(`\s*`)
	equalsSign        = regexp.MustCompile(`\s*=`)
	closingCurly      = regexp.MustCompile(`\s*\}`)
	spaces            = regexp.MustCompile(`\s+`)
)

func compileDelimiters(opening, closing string) delimiters {
	return delimiters{
		opening:      regexp.MustCompile(regexp.QuoteMeta(opening) + `\s*`),
		closing:      regexp.MustCompile(`\s*` + regexp.QuoteMeta(closing)),
		closingCurly: regexp.MustCompile(`\s*` + regexp.QuoteMeta("}"+closing)),
	}
}

// scanner walks through the source of a template.
type scanner struct {
	text string
	pos  int
}

func (s *scanner) atEnd() bool {
	return s.pos >= len(s.text)
}

// scan consumes a match of the pattern that starts right at the position.
func (s *scanner) scan(pattern *regexp.Regexp) string {
	location := pattern.FindStringIndex(s.text[s.pos:])
	if location == nil || location[0] != 0 {
		return ""
	}
	match := s.text[s.pos : s.pos+location[1]]
	s.pos += location[1]
	return match
}

// scanUntil consumes the text up to the next match of the pattern, or the
// rest of the text when there is none.
func (s *scanner) scanUntil(pattern *regexp.Regexp) string {
	tail := s.text[s.pos:]
	location := pattern.FindStringIndex(tail)
	if location == nil {
		s.pos = len(s.text)
		return tail
	}
	s.pos += location[0]
	return tail[:location[0]]
}

// parser turns the source of a template into tokens. It follows mustache.js
// 4.2.0, which earlier versions of wandelzeug used, so templates keep
// rendering the same. A line that holds only section, partial and comment
// tags and whitespace is standalone: its whitespace and line break vanish.
type parser struct {
	scanner    scanner
	delimiters delimiters
	tokens     []*token
	sections   []*token

	// The state of the current line.
	spaceIndices    []int
	hasTag          bool
	nonSpace        bool
	lineHasNonSpace bool
	indentation     strings.Builder
	tagIndex        int
}

// position reports a byte offset as a count of characters for messages.
func (p *parser) position(offset int) int {
	return utf8.RuneCountInString(p.scanner.text[:offset])
}

// stripSpace removes the whitespace of a standalone line.
func (p *parser) stripSpace() {
	if p.hasTag && !p.nonSpace {
		for _, index := range p.spaceIndices {
			p.tokens[index] = nil
		}
	}
	p.spaceIndices = nil
	p.hasTag = false
	p.nonSpace = false
}

// addText adds each character of literal text as its own token, so that
// the whitespace of a standalone line can vanish character by character.
func (p *parser) addText(text string) {
	for _, character := range text {
		if unicode.IsSpace(character) {
			p.spaceIndices = append(p.spaceIndices, len(p.tokens))
			p.indentation.WriteRune(character)
		} else {
			p.nonSpace = true
			p.lineHasNonSpace = true
			p.indentation.WriteByte(' ')
		}
		p.tokens = append(p.tokens, &token{kind: textToken, value: string(character)})

		if character == '\n' {
			p.stripSpace()
			p.indentation.Reset()
			p.tagIndex = 0
			p.lineHasNonSpace = false
		}
	}
}

// readTag reads the kind and the value of a tag after its opening.
func (p *parser) readTag() (tokenKind, string, error) {
	kind := nameToken
	kindCharacter := byte(0)
	if !p.scanner.atEnd() {
		if found, ok := tagKinds[p.scanner.text[p.scanner.pos]]; ok {
			kind = found
			kindCharacter = p.scanner.text[p.scanner.pos]
			p.scanner.pos++
		}
	}
	p.scanner.scan(whitespace)

	var value string
	switch kindCharacter {
	case '=':
		value = p.scanner.scanUntil(equalsSign)
		p.scanner.scan(equalsSign)
		p.scanner.scanUntil(p.delimiters.closing)
	case '{':
		value = p.scanner.scanUntil(p.delimiters.closingCurly)
		p.scanner.scan(closingCurly)
		p.scanner.scanUntil(p.delimiters.closing)
	default:
		value = p.scanner.scanUntil(p.delimiters.closing)
	}

	if p.scanner.scan(p.delimiters.closing) == "" {
		return 0, "", fmt.Errorf("unclosed tag at %d", p.position(p.scanner.pos))
	}
	return kind, value, nil
}

// addTag reads one tag and adds its token.
func (p *parser) addTag() error {
	start := p.scanner.pos
	p.scanner.scan(p.delimiters.opening)
	p.hasTag = true

	kind, value, err := p.readTag()
	if err != nil {
		return err
	}

	tag := &token{kind: kind, value: value}
	if kind == partialToken {
		tag.indentation = p.indentation.String()
		tag.tagIndex = p.tagIndex
		tag.lineHasNonSpace = p.lineHasNonSpace
	}
	p.tagIndex++
	p.tokens = append(p.tokens, tag)

	return p.track(tag, start)
}

// track keeps the stack of open sections and the other effects of a tag.
func (p *parser) track(tag *token, start int) error {
	switch tag.kind {
	case sectionToken, invertedToken:
		p.sections = append(p.sections, tag)
	case closingToken:
		if len(p.sections) == 0 {
			return fmt.Errorf("unopened section %q at %d", tag.value, p.position(start))
		}
		open := p.sections[len(p.sections)-1]
		p.sections = p.sections[:len(p.sections)-1]
		if open.value != tag.value {
			return fmt.Errorf("unclosed section %q at %d", open.value, p.position(start))
		}
	case nameToken, rawToken:
		p.nonSpace = true
	case delimitersToken:
		return p.changeDelimiters(tag.value)
	}
	return nil
}

func (p *parser) changeDelimiters(value string) error {
	parts := spaces.Split(value, 3)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid tags: %s", value)
	}
	p.delimiters = compileDelimiters(parts[0], parts[1])
	return nil
}

func (p *parser) run() ([]*token, error) {
	for !p.scanner.atEnd() {
		p.addText(p.scanner.scanUntil(p.delimiters.opening))
		noTagLeft := p.scanner.atEnd()
		if noTagLeft {
			break
		}
		if err := p.addTag(); err != nil {
			return nil, err
		}
	}
	p.stripSpace()

	if len(p.sections) > 0 {
		open := p.sections[len(p.sections)-1]
		return nil, fmt.Errorf("unclosed section %q at %d", open.value, p.position(p.scanner.pos))
	}
	return nest(squash(p.tokens)), nil
}

// squash joins neighbouring text tokens and drops removed whitespace.
func squash(tokens []*token) []*token {
	var squashed []*token
	for _, current := range tokens {
		if current == nil {
			continue
		}
		last := len(squashed) - 1
		if current.kind == textToken && last >= 0 && squashed[last].kind == textToken {
			squashed[last].value += current.value
			continue
		}
		squashed = append(squashed, current)
	}
	return squashed
}

// nest moves the tokens of each section into its children and drops the
// closing tags.
func nest(tokens []*token) []*token {
	var nested []*token
	collector := &nested
	var open []*token

	for _, current := range tokens {
		switch current.kind {
		case sectionToken, invertedToken:
			*collector = append(*collector, current)
			open = append(open, current)
			collector = &current.children
		case closingToken:
			open = open[:len(open)-1]
			if len(open) > 0 {
				collector = &open[len(open)-1].children
			} else {
				collector = &nested
			}
		default:
			*collector = append(*collector, current)
		}
	}
	return nested
}

// parseTokens parses the source of a template with the default delimiters.
func parseTokens(source string) ([]*token, error) {
	p := &parser{scanner: scanner{text: source}, delimiters: defaultDelimiters}
	return p.run()
}
