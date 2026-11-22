package changes

import (
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/pkgshed/wandelzeug/internal/config"
	"github.com/pkgshed/wandelzeug/internal/jsontext"
	"github.com/pkgshed/wandelzeug/internal/usage"
)

// MetaEntry is a --meta option split at its first "=", such as pr and 42.
type MetaEntry struct {
	Key   string
	Value string
}

// NewChangeInput holds the options of "wlz new" as the command line spells
// them. A nil Kind or Body was not given.
type NewChangeInput struct {
	Kind     *string
	Body     *string
	Meta     []MetaEntry
	Breaking BreakingAnswer
}

// ChangeOptions holds what "wlz new" knows from its options before it asks
// anything. A nil Kind or Body was not given.
type ChangeOptions struct {
	Kind *config.Kind
	Body *string
	// Metadata holds the --meta entries with a value.
	Metadata Metadata
	// GivenKeys lists every --meta key, including those with an empty value.
	GivenKeys []string
	// Breaking is the answer of --breaking or --no-breaking.
	Breaking BreakingAnswer
}

// CheckBreakingOption checks that --breaking or --no-breaking agrees with
// the breaking policy of the kind.
func CheckBreakingOption(kind config.Kind, breaking BreakingAnswer) error {
	label := jsontext.Quote(kind.Label)
	if breaking == Breaks && kind.Breaking == config.NeverBreaks {
		return usage.Errorf("--breaking contradicts kind %s, which never breaks", label)
	}
	if breaking == DoesNotBreak && kind.Breaking == config.AlwaysBreaks {
		return usage.Errorf("--no-breaking contradicts kind %s, which always breaks", label)
	}
	return nil
}

// decimalInteger matches decimal integers of up to 15 digits, which a
// float64 holds exactly.
var decimalInteger = regexp.MustCompile(`^(?:0|[1-9]\d{0,14})$`)

// metadataFromOptions turns --meta options into metadata. Decimal integers
// become YAML numbers, so "pr=42" yields "pr: 42". An empty value, such as
// "pr=" from an unset variable, leaves the entry out.
func metadataFromOptions(entries []MetaEntry) (Metadata, error) {
	var metadata Metadata
	for _, option := range entries {
		if option.Value == "" {
			continue
		}
		var raw any = option.Value
		if decimalInteger.MatchString(option.Value) {
			number, _ := strconv.ParseFloat(option.Value, 64)
			raw = number
		}
		entry, err := CheckMetadataEntry(option.Key, raw)
		if err != nil {
			return nil, err
		}
		metadata = metadata.With(entry.Key, entry.Value)
	}
	return metadata, nil
}

// readBodyOption reads the body from stdin when the option is "-".
func readBodyOption(body string, stdin io.Reader) (string, error) {
	if body != "-" {
		return body, nil
	}
	content, err := io.ReadAll(stdin)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// ReadChangeOptions reads the options of "wlz new", including a body from
// stdin. It trims the keys and the values of --meta options, so "pr = 42"
// means pr=42.
func ReadChangeOptions(kinds []config.Kind, input NewChangeInput, stdin io.Reader) (ChangeOptions, error) {
	options := ChangeOptions{Breaking: input.Breaking}

	entries := make([]MetaEntry, len(input.Meta))
	for index, entry := range input.Meta {
		entries[index] = MetaEntry{Key: strings.TrimSpace(entry.Key), Value: strings.TrimSpace(entry.Value)}
		options.GivenKeys = append(options.GivenKeys, entries[index].Key)
	}

	if input.Kind != nil {
		kind, err := config.ResolveKind(kinds, *input.Kind)
		if err != nil {
			return ChangeOptions{}, err
		}
		if err := CheckBreakingOption(kind, input.Breaking); err != nil {
			return ChangeOptions{}, err
		}
		options.Kind = &kind
	}
	if input.Body != nil {
		body, err := readBodyOption(*input.Body, stdin)
		if err != nil {
			return ChangeOptions{}, err
		}
		options.Body = &body
	}

	metadata, err := metadataFromOptions(entries)
	if err != nil {
		return ChangeOptions{}, err
	}
	options.Metadata = metadata
	return options, nil
}

// requireTerminal fails when a question would be needed but stdin is not
// a terminal to ask it.
func requireTerminal(asker Asker, option string) error {
	if !asker.Interactive() {
		return usage.Errorf("missing %s, and stdin is not a terminal to ask for it", option)
	}
	return nil
}
