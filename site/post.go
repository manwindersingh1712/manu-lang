package site

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/manwindersingh1712/manu-lang/ast"
	"github.com/manwindersingh1712/manu-lang/parser"
	"github.com/manwindersingh1712/manu-lang/render"
)

// Post is one parsed post, with what the site needs to show it.
type Post struct {
	Doc       ast.Document
	File      string // path of the .manu file
	Slug      string // address of the post, under the blog's url
	Author    string // :: author, or the site's author; may be ""
	Published time.Time
	Updated   time.Time
	History   string // address of the file's commits on GitHub, or ""
}

// Draft reports whether the post is marked :: status draft.
func (p Post) Draft() bool { return p.Doc.Details.Status == "draft" }

// WordCount counts the words in the body, leaving out the details.
func (p Post) WordCount() int {
	return len(strings.Fields(render.Markdown(ast.Document{Blocks: p.Doc.Blocks})))
}

// ReadingMinutes estimates how long the body takes to read, at 200 words a
// minute, rounded up. It is never less than one minute.
func (p Post) ReadingMinutes() int {
	return max(1, (p.WordCount()+199)/200)
}

// CheckPost reads file and reports every mistake in it: the language's own
// errors, a missing title, and pictures that are not in the post's folder.
func CheckPost(file string) (ast.Document, error) {
	src, err := os.ReadFile(file)
	if err != nil {
		return ast.Document{}, err
	}
	doc, err := parser.Parse(file, string(src))
	var errs parser.ErrorList
	if err != nil && !errors.As(err, &errs) {
		return doc, err
	}
	fail := func(num int, format string, args ...any) {
		errs = append(errs, &parser.Error{File: file, Line: num, Msg: fmt.Sprintf(format, args...)})
	}

	if doc.Details.Title == "" {
		fail(1, "a post needs a title: add :: title at the top")
	}
	dir := filepath.Dir(file)
	if h := doc.Details.Hero; h != "" {
		if msg := checkFile(dir, h); msg != "" {
			fail(doc.Details.HeroLine, "hero: %s", msg)
		}
	}
	for _, f := range figures(doc.Blocks) {
		if msg := checkFile(dir, f.Src); msg != "" {
			fail(f.Line, "picture: %s", msg)
		}
	}
	return doc, errs.Err()
}

// figures finds every picture, including those inside quotes and named
// blocks.
func figures(blocks []ast.Block) []ast.Figure {
	var out []ast.Figure
	for _, b := range blocks {
		switch b := b.(type) {
		case ast.Figure:
			out = append(out, b)
		case ast.Quote:
			out = append(out, figures(b.Blocks)...)
		case ast.NamedBlock:
			out = append(out, figures(b.Blocks)...)
		}
	}
	return out
}

// checkFile returns a message if src is neither a web address nor a file
// inside dir, or "".
func checkFile(dir, src string) string {
	if strings.HasPrefix(src, "https://") || strings.HasPrefix(src, "http://") {
		return ""
	}
	if strings.Contains(src, ":") || strings.HasPrefix(src, "/") || filepath.IsAbs(src) {
		return fmt.Sprintf("%q must be a file in the post's folder, or an https:// address", src)
	}
	clean := filepath.Clean(filepath.FromSlash(src))
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Sprintf("%q is outside the post's folder", src)
	}
	if _, err := os.Stat(filepath.Join(dir, clean)); err != nil {
		return fmt.Sprintf("file %q not found", src)
	}
	return ""
}

// LoadPost checks file and works out its address and dates.
//
// The slug is :: slug if set, otherwise the folder's name for post.manu, or
// the file's name for any other .manu file. Dates come from git: published is
// :: date if set, or the first commit; updated is the latest commit. A file
// that is not in git uses its modification time.
func LoadPost(file string, cfg Config) (Post, error) {
	doc, err := CheckPost(file)
	if err != nil {
		return Post{}, err
	}
	p := Post{Doc: doc, File: file, Slug: doc.Details.Slug, Author: cmp.Or(doc.Details.Author, cfg.Author)}

	if p.Slug == "" {
		base := filepath.Base(file)
		if base == "post.manu" {
			p.Slug = filepath.Base(filepath.Dir(file))
		} else {
			p.Slug = strings.TrimSuffix(base, ".manu")
		}
		if !parser.ValidSlug(p.Slug) {
			return Post{}, parser.ErrorList{{File: file, Line: 1, Msg: fmt.Sprintf(
				"%q cannot be used as the post's address: rename it, or add :: slug", p.Slug)}}
		}
	}

	first, last, gerr := gitDates(file)
	if gerr != nil {
		info, err := os.Stat(file)
		if err != nil {
			return Post{}, err
		}
		first, last = info.ModTime(), info.ModTime()
	}
	p.Published, p.Updated = first, last
	if doc.Details.Date != "" {
		p.Published, _ = time.Parse(time.DateOnly, doc.Details.Date) // checked by Parse
	}

	if cfg.Repo != "" && gerr == nil {
		if path, err := gitPath(file); err == nil {
			p.History = cfg.Repo + "/commits/" + cfg.Branch + "/" + path
		}
	}
	return p, nil
}
