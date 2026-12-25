package site

import (
	"cmp"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	manu "github.com/manwindersingh1712/manu-lang"
)

//go:embed theme
var theme embed.FS

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"date":    func(t time.Time) string { return t.Format("Jan 2, 2006") },
	"iso":     func(t time.Time) string { return t.Format(time.DateOnly) },
	"sameDay": func(a, b time.Time) bool { return a.Format(time.DateOnly) == b.Format(time.DateOnly) },
}).ParseFS(theme, "theme/*.html"))

// Options change what a build includes.
type Options struct {
	Drafts bool // include posts marked :: status draft
}

// page is what the templates are given.
type page struct {
	Site    Config
	Post    Post
	Body    template.HTML
	Posts   []Post
	HasHome bool   // false when building a single post
	Tag     string // the tag a tag page is for
	Root    string // the path from this page back to the homepage
}

// Build turns srcDir into a website in outDir. srcDir holds site.manu and a
// posts folder with one folder per post, each holding post.manu and its
// pictures. Every mistake in every post is reported together.
func Build(srcDir, outDir string, opts Options) error {
	cfg, err := LoadConfig(filepath.Join(srcDir, "site.manu"))
	if err != nil {
		return err
	}
	files, err := filepath.Glob(filepath.Join(srcDir, "posts", "*", "post.manu"))
	if err != nil {
		return err
	}

	var errs manu.ErrorList
	var posts []Post
	bySlug := map[string]string{}
	for _, file := range files {
		p, err := LoadPost(file, cfg)
		var list manu.ErrorList
		if errors.As(err, &list) {
			errs = append(errs, list...)
			continue
		} else if err != nil {
			return err
		}
		if p.Draft() && !opts.Drafts {
			continue
		}
		if p.Slug == "tags" {
			errs = append(errs, &manu.Error{File: file, Line: 1, Msg: `address "tags" is kept for tag pages: rename the folder or set :: slug`})
			continue
		}
		if other, ok := bySlug[p.Slug]; ok {
			errs = append(errs, &manu.Error{File: file, Line: 1, Msg: fmt.Sprintf("address %q is also used by %s", p.Slug, other)})
			continue
		}
		bySlug[p.Slug] = file
		posts = append(posts, p)
	}
	if err := errs.Err(); err != nil {
		return err
	}

	// Newest first.
	slices.SortFunc(posts, func(a, b Post) int {
		if c := b.Published.Compare(a.Published); c != 0 {
			return c
		}
		return cmp.Compare(a.Slug, b.Slug)
	})

	if err := writeTheme(outDir); err != nil {
		return err
	}
	for _, p := range posts {
		if err := writePost(outDir, cfg, p, true); err != nil {
			return err
		}
	}
	if err := render(filepath.Join(outDir, "index.html"), "home.html", page{Site: cfg, Posts: posts, HasHome: true}); err != nil {
		return err
	}
	if err := writeTags(outDir, cfg, posts); err != nil {
		return err
	}
	return writeFeed(filepath.Join(outDir, "feed.xml"), cfg, posts)
}

// BuildPost turns a single .manu file into outDir/<slug>/index.html, with its
// pictures. It is built even if it is a draft, because it was asked for by name.
func BuildPost(file, outDir string) (Post, error) {
	cfg := Config{Title: "Manu", Branch: "main"}
	p, err := LoadPost(file, cfg)
	if err != nil {
		return Post{}, err
	}
	if err := writeTheme(outDir); err != nil {
		return Post{}, err
	}
	return p, writePost(outDir, cfg, p, false)
}

// writeTags writes tags/<tag>/index.html for every tag, listing its posts
// newest first, in the same order as posts.
func writeTags(outDir string, cfg Config, posts []Post) error {
	byTag := map[string][]Post{}
	for _, p := range posts {
		for _, tag := range p.Doc.Details.TagList() {
			byTag[tag] = append(byTag[tag], p)
		}
	}
	for tag, tagged := range byTag {
		data := page{Site: cfg, Posts: tagged, HasHome: true, Tag: tag, Root: "../../"}
		if err := render(filepath.Join(outDir, "tags", tag, "index.html"), "tag.html", data); err != nil {
			return err
		}
	}
	return nil
}

func writeTheme(outDir string) error {
	for _, name := range []string{"style.css", "globe.js"} {
		data, err := theme.ReadFile("theme/" + name)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(outDir, name), data); err != nil {
			return err
		}
	}
	return nil
}

func writePost(outDir string, cfg Config, p Post, hasHome bool) error {
	dir := filepath.Join(outDir, p.Slug)
	data := page{Site: cfg, Post: p, HasHome: hasHome,
		// The renderer escapes every piece of text, so its output is safe to
		// place in the page as it is.
		Body: template.HTML(manu.BodyHTML(p.Doc)),
	}
	if err := render(filepath.Join(dir, "index.html"), "post.html", data); err != nil {
		return err
	}
	return copyAssets(filepath.Dir(p.File), dir)
}

func render(path, name string, data page) error {
	var b strings.Builder
	if err := templates.ExecuteTemplate(&b, name, data); err != nil {
		return err
	}
	return writeFile(path, []byte(b.String()))
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// copyAssets copies a post's pictures and other files, but not its .manu
// source, its README.md copy or hidden files.
func copyAssets(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if path != src && strings.HasPrefix(name, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		// A folder holding dst, such as an output folder inside the post's
		// folder, would be copied into itself.
		if d.IsDir() && path != src && contains(path, dst) {
			return filepath.SkipDir
		}
		if d.IsDir() || strings.HasSuffix(name, ".manu") || name == "README.md" {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		return copyFile(path, filepath.Join(dst, rel))
	})
}

// contains reports whether path is dir or inside it.
func contains(dir, path string) bool {
	dir, err1 := filepath.Abs(dir)
	path, err2 := filepath.Abs(path)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
