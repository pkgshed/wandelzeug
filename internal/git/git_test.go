package git

import "testing"

func TestWebURLOfRemote(t *testing.T) {
	tests := []struct {
		remote string
		want   string
		ok     bool
	}{
		{"git@codeberg.org:owner/repo.git", "https://codeberg.org/owner/repo", true},
		{"codeberg.org:owner/repo", "https://codeberg.org/owner/repo", true},
		{"https://github.com/pkgshed/wandelzeug.git", "https://github.com/pkgshed/wandelzeug", true},
		{"https://user:secret@gitlab.com:8443/group/sub/repo/", "https://gitlab.com/group/sub/repo", true},
		{"ssh://git@example.com:2222/owner/repo.git", "https://example.com/owner/repo", true},
		{"git+ssh://git@example.com/owner/repo", "https://example.com/owner/repo", true},
		{"  https://example.com/owner/repo  ", "https://example.com/owner/repo", true},
		{"/srv/git/repo.git", "", false},
		{"file:///srv/git/owner/repo.git", "", false},
		{"https://example.com/repo", "", false},
		{"C:\\repos\\project", "", false},
	}
	for _, test := range tests {
		got, ok := WebURLOfRemote(test.remote)
		if got != test.want || ok != test.ok {
			t.Errorf("WebURLOfRemote(%q) = %q, %v, want %q, %v", test.remote, got, ok, test.want, test.ok)
		}
	}
}

func TestRunNamesTheCommandOnFailure(t *testing.T) {
	_, err := Run(t.TempDir(), "rev-parse", "--verify", "no-such-ref")
	if err == nil {
		t.Fatal("Run succeeded outside a repository")
	}
	const prefix = "git rev-parse --verify no-such-ref: "
	if got := err.Error(); len(got) <= len(prefix) || got[:len(prefix)] != prefix {
		t.Errorf("error = %q, want the prefix %q", got, prefix)
	}
}
