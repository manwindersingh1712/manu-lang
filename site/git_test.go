package site

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDatesFromGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	repo := t.TempDir()
	git(t, repo, "2026-01-01T10:00:00Z", "init", "-q", "-b", "main")
	write(t, repo, map[string]string{"posts/old-name/post.manu": ":: title T\n\nFirst."})
	git(t, repo, "2026-01-01T10:00:00Z", "add", ".")
	git(t, repo, "2026-01-01T10:00:00Z", "commit", "-q", "-m", "first")

	// Rename the folder, then edit: the first date must survive the rename.
	if err := os.Rename(filepath.Join(repo, "posts/old-name"), filepath.Join(repo, "posts/hello")); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "2026-02-01T10:00:00Z", "add", "-A")
	git(t, repo, "2026-02-01T10:00:00Z", "commit", "-q", "-m", "rename")
	write(t, repo, map[string]string{"posts/hello/post.manu": ":: title T\n\nFirst, edited."})
	git(t, repo, "2026-03-05T10:00:00Z", "commit", "-q", "-am", "edit")

	cfg := Config{Repo: "https://github.com/me/posts", Branch: "main"}
	p, err := LoadPost(filepath.Join(repo, "posts", "hello", "post.manu"), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC); !p.Published.Equal(want) {
		t.Errorf("Published = %v, want %v", p.Published, want)
	}
	if want := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC); !p.Updated.Equal(want) {
		t.Errorf("Updated = %v, want %v", p.Updated, want)
	}
	if want := "https://github.com/me/posts/commits/main/posts/hello/post.manu"; p.History != want {
		t.Errorf("History = %q, want %q", p.History, want)
	}
}

func TestDateDetailWins(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"p/post.manu": ":: title T\n:: date 2025-06-30"})
	p, err := LoadPost(filepath.Join(dir, "p", "post.manu"), Config{})
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC); !p.Published.Equal(want) {
		t.Errorf("Published = %v, want %v", p.Published, want)
	}
	if p.History != "" {
		t.Errorf("History = %q for a file outside git, want none", p.History)
	}
}
