package slugs

import "testing"

func TestSlugify(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"Support for TOML config", "support-for-toml-config"},
		{"Fix `--dry-run` crash!", "fix-dry-run-crash"},
		{"Café déjà vu", "cafe-deja-vu"},
		{"Größe ändern für Übergänge", "groesse-aendern-fuer-uebergaenge"},
		{"Add TypeScript types", "add-typescript-types"},
		{"Crash & burn", "crash-and-burn"},
		{"Привет мир", "privet-mir"},
		{"日本語のテキスト", "日本語のテキスト"},
		{"cli, docs", "cli-docs"},
		{"  ---  ", ""},
		{"it's done", "its-done"},
		{"we're here", "we-re-here"},
		{"the user's file", "the-users-file"},
		{"it’s", "its"},
		{"Fix 日本 bug", "fix-bug"},
		{"Łódź żółć", "lodz-zolc"},
		{"I ♥ dogs", "i-love-dogs"},
		{"ﬁle ｆｕｌｌ", "file-full"},
		{"한국어", "한국어"},
		{"v1.2.3", "v1-2-3"},
	}
	for _, test := range tests {
		if got := Slugify(test.text); got != test.want {
			t.Errorf("Slugify(%q) = %q, want %q", test.text, got, test.want)
		}
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		slug      string
		maxLength int
		want      string
	}{
		{"support-for-toml-config", 12, "support-for"},
		{"support-for", 11, "support-for"},
		{"abcdefghij-k", 4, "abcd"},
		{"日本語のテキスト", 3, "日本語"},
	}
	for _, test := range tests {
		if got := Truncate(test.slug, test.maxLength); got != test.want {
			t.Errorf("Truncate(%q, %d) = %q, want %q", test.slug, test.maxLength, got, test.want)
		}
	}
}

func TestDeriveTitle(t *testing.T) {
	tests := []struct {
		body string
		want string
	}{
		{"* Support for TOML\n  with details", "Support for TOML"},
		{"\n\n- Dashed item", "Dashed item"},
		{"\r\n1. Numbered item\r\n", "Numbered item"},
		{"Plain line", "Plain line"},
		{"", ""},
	}
	for _, test := range tests {
		if got := DeriveTitle(test.body); got != test.want {
			t.Errorf("DeriveTitle(%q) = %q, want %q", test.body, got, test.want)
		}
	}
}
