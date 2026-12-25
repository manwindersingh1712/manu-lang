package site

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"

	"github.com/manwindersingh1712/manu-lang/parser"
)

// Options change what a build includes.
type Options struct {
	Drafts bool // include posts marked :: status draft
}

// tagsDir is where tag pages are written, so no post may use it as its address.
const tagsDir = "tags"

// Build turns srcDir into a website in outDir. srcDir holds site.manu and a
// posts folder with one folder per post, each holding post.manu and its
// pictures. Every mistake in every post is reported together.
func Build(srcDir, outDir string, opts Options) error {
	cfg, err := LoadConfig(filepath.Join(srcDir, "site.manu"))
	if err != nil {
		return err
	}
	posts, err := loadPosts(srcDir, cfg, opts)
	if err != nil {
		return err
	}

	if err := writeTheme(outDir); err != nil {
		return err
	}
	for _, p := range posts {
		if err := writePost(outDir, cfg, p, true); err != nil {
			return err
		}
	}
	if err := writeHome(outDir, cfg, posts); err != nil {
		return err
	}
	if err := writeTags(outDir, cfg, posts); err != nil {
		return err
	}
	if err := writeSitemap(filepath.Join(outDir, "sitemap.xml"), cfg, posts); err != nil {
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

// loadPosts reads every posts/*/post.manu under srcDir, newest first. Drafts
// are left out unless opts.Drafts is set. Every mistake in every post is
// collected into one ErrorList.
func loadPosts(srcDir string, cfg Config, opts Options) ([]Post, error) {
	files, err := filepath.Glob(filepath.Join(srcDir, "posts", "*", "post.manu"))
	if err != nil {
		return nil, err
	}

	var errs parser.ErrorList
	var posts []Post
	bySlug := map[string]string{} // slug to the file that uses it
	for _, file := range files {
		p, err := LoadPost(file, cfg)
		var list parser.ErrorList
		switch {
		case errors.As(err, &list):
			errs = append(errs, list...)
			continue
		case err != nil:
			return nil, err
		}
		if p.Draft() && !opts.Drafts {
			continue
		}
		if p.Slug == tagsDir {
			errs = append(errs, &parser.Error{File: file, Line: 1,
				Msg: fmt.Sprintf("address %q is kept for tag pages: rename the folder or set :: slug", tagsDir)})
			continue
		}
		if other, ok := bySlug[p.Slug]; ok {
			errs = append(errs, &parser.Error{File: file, Line: 1,
				Msg: fmt.Sprintf("address %q is also used by %s", p.Slug, other)})
			continue
		}
		bySlug[p.Slug] = file
		posts = append(posts, p)
	}
	if err := errs.Err(); err != nil {
		return nil, err
	}

	slices.SortFunc(posts, newestFirst)
	return posts, nil
}

// newestFirst orders posts by published date, newest first, then by slug so
// the order never depends on the order files were found in.
func newestFirst(a, b Post) int {
	if c := b.Published.Compare(a.Published); c != 0 {
		return c
	}
	return cmp.Compare(a.Slug, b.Slug)
}
