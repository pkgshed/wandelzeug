package jsontext

import "testing"

func TestQuoteMatchesJSONStringify(t *testing.T) {
	tests := map[string]string{
		"plain":           `"plain"`,
		`say "hi"`:        `"say \"hi\""`,
		`a\b`:             `"a\\b"`,
		"line\nnext\ttab": `"line\nnext\ttab"`,
		"\x00\x1f\b\f\r":  `"\u0000\u001f\b\f\r"`,
		"<a> &   ü 😀":     "\"<a> &   ü 😀\"",
		"x --> y":         `"x --> y"`,
	}
	for text, want := range tests {
		if got := Quote(text); got != want {
			t.Errorf("Quote(%q) = %s, want %s", text, got, want)
		}
	}
}
