package offboard

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/plural"
	"github.com/pkgshed/wandelzeug/internal/project"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPendingWorkCountsChangesButNotEmptyChanges(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	writeFile(t, filepath.Join(root, ".changes", "wandelzeug.yaml"), "")
	writeFile(t, filepath.Join(root, ".changes", "unreleased", "001-a-fixed.md"), "---\nkind: Fixed\n---\n* A\n")
	writeFile(t, filepath.Join(root, ".changes", "unreleased", "002-b-empty.md"), "---\nempty: true\n---\n")
	writeFile(t, filepath.Join(root, ".changes", "unreleased", "003-c-broken.md"), "no front matter\n")
	writeFile(t, filepath.Join(root, ".changes", ".draft.md"), "---\nkind:\n---\n* \n")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := PlanOffboarding(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := DescribePendingWork(plan.Pending, plural.Count); got != "2 unreleased changes and a draft" {
		t.Errorf("pending = %q", got)
	}
	err = RefusePendingWork(plan)
	want := `offboard: .changes holds 2 unreleased changes and a draft. To keep that work, release the changes with "wlz batch" or "wlz release" and record the draft with "wlz new --resume" first. To delete it, pass --force`
	if err == nil || err.Error() != want {
		t.Errorf("RefusePendingWork = %v", err)
	}
}
