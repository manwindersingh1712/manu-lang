package site

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	manu "github.com/manwindersingh1712/manu-lang"
)

// write creates files under dir from a map of path to contents.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const siteManu = ":: title Notes\n:: url https://example.com/blog/\n:: description Things I learned.\n"

func TestParseConfig(t *testing.T) {
	cfg, err := parseConfig("site.manu", siteManu+":: repo https://github.com/me/posts\n")
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Title: "Notes", URL: "https://example.com/blog", Description: "Things I learned.",
		Repo: "https://github.com/me/posts", Branch: "main"}
	if cfg != want {
		t.Errorf("parseConfig = %+v, want %+v", cfg, want)
	}
}

func TestParseConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"empty", "", "site.manu:1: site.manu needs a title\nsite.manu:1: site.manu needs a url, for links in the feed"},
		{"unknown key", siteManu + ":: colour red", `site.manu:4: unknown site detail "colour" (known: title, author, url, description, repo, branch)`},
		{"not a detail", siteManu + "hello", "site.manu:4: site.manu holds only :: key value lines"},
		{"bad url", ":: title T\n:: url example.com", "site.manu:2: url must be a full address such as https://example.com/blog"},
		{"repeated", siteManu + ":: title Again", "site.manu:4: title is set twice"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseConfig("site.manu", tc.src)
			if err == nil || err.Error() != tc.want {
				t.Errorf("parseConfig error =\n%v\nwant\n%s", err, tc.want)
			}
		})
	}
}

func TestCheckPost(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"p/pic.png": "png",
		"other.png": "png",
	})
	tests := []struct {
		name string
		src  string
		want string // "" for no mistakes; otherwise the message after "post.manu:N: "
	}{
		{"fine", ":: title T\n\n![Cap](pic.png)", ""},
		{"web picture", ":: title T\n\n![Cap](https://example.com/a.png)", ""},
		{"no title", "Hello.", "1: a post needs a title: add :: title at the top"},
		{"missing picture", ":: title T\n\n![Cap](gone.png)", `3: picture: file "gone.png" not found`},
		{"outside the folder", ":: title T\n\n![Cap](../other.png)", `3: picture: "../other.png" is outside the post's folder`},
		{"absolute path", ":: title T\n\n![Cap](/etc/x.png)", `3: picture: "/etc/x.png" must be a file in the post's folder, or an https:// address`},
		{"picture in a note", ":: title T\n\n::: note\n![Cap](gone.png)\n:::", `4: picture: file "gone.png" not found`},
		{"missing hero", ":: title T\n:: hero gone.jpg", `2: hero: file "gone.jpg" not found`},
		{"language mistakes too", ":: title T\n\n*open", "3: * is never closed (write \\* for a literal one)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(dir, "p", "post.manu")
			write(t, dir, map[string]string{"p/post.manu": tc.src})
			_, err := CheckPost(file)
			got := ""
			if err != nil {
				got = strings.TrimPrefix(err.Error(), file+":")
			}
			if got != tc.want {
				t.Errorf("CheckPost error = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuild(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	write(t, src, map[string]string{
		"site.manu":                  siteManu,
		"posts/older/post.manu":      ":: title Older\n:: tags go\n:: date 2026-01-02\n\nFirst post.",
		"posts/newer/post.manu":      ":: title Newer & better\n:: summary The second.\n:: tags go, git\n:: date 2026-03-04\n\n![Cap](pic.png)",
		"posts/newer/pic.png":        "png",
		"posts/newer/README.md":      "copy for GitHub",
		"posts/renamed/post.manu":    ":: title Renamed\n:: slug custom-address\n:: date 2026-02-03\n\nHi.",
		"posts/unfinished/post.manu": ":: title Unfinished\n:: tags draft-only\n:: status draft\n\nNot ready.",
	})
	if err := Build(src, out, Options{}); err != nil {
		t.Fatal(err)
	}

	for _, f := range []string{"index.html", "feed.xml", "style.css", "globe.js",
		"older/index.html", "newer/index.html", "newer/pic.png", "custom-address/index.html",
		"tags/go/index.html", "tags/git/index.html"} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	for _, f := range []string{"unfinished/index.html", "newer/README.md", "newer/post.manu", "tags/draft-only"} {
		if _, err := os.Stat(filepath.Join(out, f)); err == nil {
			t.Errorf("%s should not be built", f)
		}
	}

	home := read(t, filepath.Join(out, "index.html"))
	newer, renamed, older := strings.Index(home, "Newer &amp; better"), strings.Index(home, "Renamed"), strings.Index(home, "Older")
	if newer < 0 || renamed < 0 || older < 0 || !(newer < renamed && renamed < older) {
		t.Errorf("homepage should list posts newest first:\n%s", home)
	}
	if strings.Contains(home, "Unfinished") {
		t.Error("homepage lists a draft")
	}

	post := read(t, filepath.Join(out, "newer", "index.html"))
	for _, want := range []string{
		"<h1>Newer &amp; better</h1>",
		`<time datetime="2026-03-04">Mar 4, 2026</time>`,
		" · 1 min read",
		`<canvas class="hero-art" data-seed="newer"`,
		`<div class="prose">`,
		`<img src="pic.png" alt="Cap" loading="lazy">`,
		`<a class="brand" href="../">Notes</a>`,
		`<a href="../feed.xml">RSS</a>`,
		` · <a href="../tags/go/">go</a>, <a href="../tags/git/">git</a></p>`,
	} {
		if !strings.Contains(post, want) {
			t.Errorf("post page is missing %q:\n%s", want, post)
		}
	}

	goTag := read(t, filepath.Join(out, "tags", "go", "index.html"))
	for _, want := range []string{
		"<title>go · Notes</title>",
		`<a href="../../">Notes</a>`,
		"2 posts tagged go",
		`<a href="../../newer/">Newer &amp; better</a>`,
		`<link rel="stylesheet" href="../../style.css">`,
	} {
		if !strings.Contains(goTag, want) {
			t.Errorf("tag page is missing %q:\n%s", want, goTag)
		}
	}
	if n, o := strings.Index(goTag, "../../newer/"), strings.Index(goTag, "../../older/"); n < 0 || o < 0 || n > o {
		t.Errorf("tag page should list posts newest first:\n%s", goTag)
	}
	if strings.Contains(goTag, "Renamed") {
		t.Error("tag page lists a post without the tag")
	}
	if gitTag := read(t, filepath.Join(out, "tags", "git", "index.html")); !strings.Contains(gitTag, "1 post tagged git") {
		t.Errorf("git tag page should count 1 post:\n%s", gitTag)
	}

	feed := read(t, filepath.Join(out, "feed.xml"))
	for _, want := range []string{
		"<category>go</category>",
		"<category>git</category>",
		"<link>https://example.com/blog/newer/</link>",
		"<pubDate>Wed, 04 Mar 2026 00:00:00 +0000</pubDate>",
		"<title>Newer &amp; better</title>",
	} {
		if !strings.Contains(feed, want) {
			t.Errorf("feed is missing %q:\n%s", want, feed)
		}
	}
	if strings.Contains(feed, "Unfinished") {
		t.Error("feed includes a draft")
	}
}

func TestBuildDrafts(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	write(t, src, map[string]string{
		"site.manu":           siteManu,
		"posts/wip/post.manu": ":: title Work in progress\n:: status draft\n\nSoon.",
	})
	if err := Build(src, out, Options{Drafts: true}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, filepath.Join(out, "index.html")), "Work in progress") {
		t.Error("draft missing from homepage when drafts are asked for")
	}
	if strings.Contains(read(t, filepath.Join(out, "feed.xml")), "Work in progress") {
		t.Error("drafts must never be in the feed")
	}
}

func TestBuildReportsEveryMistake(t *testing.T) {
	src := t.TempDir()
	write(t, src, map[string]string{
		"site.manu":                siteManu,
		"posts/a/post.manu":        ":: title A",
		"posts/e/post.manu":        ":: title E\n\n*open",
		"posts/b/post.manu":        "No title.",
		"posts/c/post.manu":        ":: title C\n:: slug a",
		"posts/Bad_Name/post.manu": ":: title D",
		"posts/tags/post.manu":     ":: title Tags",
	})
	err := Build(src, t.TempDir(), Options{})
	if err == nil {
		t.Fatal("Build succeeded, want errors")
	}
	for _, want := range []string{
		"e/post.manu:3: * is never closed",
		"b/post.manu:1: a post needs a title",
		`c/post.manu:1: address "a" is also used by`,
		`Bad_Name/post.manu:1: "Bad_Name" cannot be used as the post's address`,
		`tags/post.manu:1: address "tags" is kept for tag pages`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("errors are missing %q:\n%v", want, err)
		}
	}
}

func TestBuildPost(t *testing.T) {
	dir, out := t.TempDir(), t.TempDir()
	write(t, dir, map[string]string{"notes.manu": ":: title Notes\n:: tags go\n:: status draft\n\nHi."})
	p, err := BuildPost(filepath.Join(dir, "notes.manu"), out)
	if err != nil {
		t.Fatal(err)
	}
	if p.Slug != "notes" {
		t.Errorf("slug = %q, want notes", p.Slug)
	}
	page := read(t, filepath.Join(out, "notes", "index.html"))
	if strings.Contains(page, "feed.xml") || strings.Contains(page, `href="../"`) || strings.Contains(page, "../tags/") {
		t.Errorf("a single post should not link to a homepage, feed or tag pages:\n%s", page)
	}
}

// git runs git in dir with a fixed author and date, so tests are repeatable.
func git(t *testing.T, dir, date string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_AUTHOR_DATE="+date,
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com", "GIT_COMMITTER_DATE="+date,
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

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

// Building into a folder inside the post's own folder must not copy the
// output into itself.
func TestBuildPostIntoItsOwnFolder(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"post.manu": ":: title Here\n\n![Pic](pic.png)", "pic.png": "png"})
	out := filepath.Join(dir, "out")
	if _, err := BuildPost(filepath.Join(dir, "post.manu"), out); err != nil {
		t.Fatal(err)
	}
	if _, err := BuildPost(filepath.Join(dir, "post.manu"), out); err != nil {
		t.Fatalf("second build: %v", err)
	}
	slug := filepath.Base(dir)
	if _, err := os.Stat(filepath.Join(out, slug, "pic.png")); err != nil {
		t.Error("picture was not copied")
	}
	if _, err := os.Stat(filepath.Join(out, slug, "out")); err == nil {
		t.Error("the output folder was copied into itself")
	}
}

func TestReadingMinutes(t *testing.T) {
	tests := []struct {
		words, want int
	}{
		{0, 1}, {1, 1}, {200, 1}, {201, 2}, {1000, 5},
	}
	for _, tt := range tests {
		doc, err := manu.Parse("f.manu", ":: title T\n\n"+strings.Repeat("word ", tt.words))
		if err != nil {
			t.Fatal(err)
		}
		if got := (Post{Doc: doc}).ReadingMinutes(); got != tt.want {
			t.Errorf("%d words: ReadingMinutes() = %d, want %d", tt.words, got, tt.want)
		}
	}
}
