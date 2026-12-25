package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuild(t *testing.T) {
	src, out := t.TempDir(), t.TempDir()
	write(t, src, map[string]string{
		"site.manu":                  siteManu,
		"posts/older/post.manu":      ":: title Older\n:: tags go\n:: date 2026-01-02\n\nFirst post.",
		"posts/newer/post.manu":      ":: title Newer & better\n:: author Pat\n:: summary The second.\n:: tags go, git\n:: date 2026-03-04\n\n![Cap](pic.png)",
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
	_, list, _ := strings.Cut(home, `<ul class="posts">`)
	newer, renamed, older := strings.Index(list, "Newer &amp; better"), strings.Index(list, "Renamed"), strings.Index(list, "Older")
	if newer < 0 || renamed < 0 || older < 0 || !(newer < renamed && renamed < older) {
		t.Errorf("homepage should list posts newest first:\n%s", home)
	}
	if strings.Contains(home, "Unfinished") {
		t.Error("homepage lists a draft")
	}
	for _, want := range []string{
		`<link rel="canonical" href="https://example.com/blog/">`,
		`<meta property="og:type" content="website">`,
		`"@type":"Blog","name":"Notes"`,
		`"blogPost":[{"@type":"BlogPosting","headline":"Newer \u0026 better"`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("homepage is missing %q:\n%s", want, home)
		}
	}

	post := read(t, filepath.Join(out, "newer", "index.html"))
	for _, want := range []string{
		"<h1>Newer &amp; better</h1>",
		`<time datetime="2026-03-04">Mar 4, 2026</time>`,
		" · 1 min read",
		`<p class="meta">Pat · <time`,
		`<meta name="author" content="Pat">`,
		`<canvas class="hero-art" data-seed="newer"`,
		`<div class="prose">`,
		`<img src="pic.png" alt="Cap" loading="lazy">`,
		`<a class="brand" href="../">Notes</a>`,
		`<a href="../feed.xml">RSS</a>`,
		` · <a href="../tags/go/">go</a>, <a href="../tags/git/">git</a></p>`,
		`<link rel="canonical" href="https://example.com/blog/newer/">`,
		`<meta property="og:title" content="Newer &amp; better">`,
		`<meta property="og:description" content="The second.">`,
		`<meta property="article:published_time" content="2026-03-04T00:00:00Z">`,
		`<meta property="article:tag" content="git">`,
		`<meta name="twitter:card" content="summary">`,
		`"@type":"BlogPosting","headline":"Newer \u0026 better"`,
		`"author":{"@type":"Person","name":"Pat"}`,
		`"keywords":"go, git"`,
		`"isPartOf":{"@type":"Blog","name":"Notes","url":"https://example.com/blog/"}`,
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
		`<link rel="canonical" href="https://example.com/blog/tags/go/">`,
		`<meta name="description" content="Posts tagged go on Notes">`,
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

	sitemap := read(t, filepath.Join(out, "sitemap.xml"))
	for _, want := range []string{
		"<loc>https://example.com/blog/</loc>",
		"<loc>https://example.com/blog/newer/</loc>",
		"<loc>https://example.com/blog/custom-address/</loc>",
		"<loc>https://example.com/blog/tags/git/</loc>",
	} {
		if !strings.Contains(sitemap, want) {
			t.Errorf("sitemap is missing %q:\n%s", want, sitemap)
		}
	}
	if strings.Contains(sitemap, "unfinished") || strings.Contains(sitemap, "draft-only") {
		t.Errorf("sitemap includes a draft:\n%s", sitemap)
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
	if !strings.Contains(page, `<meta name="robots" content="noindex">`) {
		t.Errorf("a draft should ask not to be indexed:\n%s", page)
	}
	if strings.Contains(page, "canonical") || strings.Contains(page, "isPartOf") {
		t.Errorf("a single post has no address or blog to point to:\n%s", page)
	}
	if strings.Contains(page, "feed.xml") || strings.Contains(page, `href="../"`) || strings.Contains(page, "../tags/") {
		t.Errorf("a single post should not link to a homepage, feed or tag pages:\n%s", page)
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
