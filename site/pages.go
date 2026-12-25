package site

import (
	"html/template"
	"path/filepath"
	"strings"

	"github.com/manwindersingh1712/manu-lang/render"
)

// page is what the templates are given.
type page struct {
	Site    Config
	Post    Post
	Body    template.HTML
	Posts   []Post
	HasHome bool   // false when building a single post
	Tag     string // the tag a tag page is for
	Root    string // the path from this page back to the homepage
	URL     string // full address of this page, or "" when the blog has none
	Image   string // full address of the page's picture, or ""
	Schema  any    // schema.org data, written as JSON-LD
}

// writePost writes outDir/<slug>/index.html and copies the post's pictures
// beside it. hasHome is false for a post built on its own, which then links
// to no homepage, feed or tag pages.
func writePost(outDir string, cfg Config, p Post, hasHome bool) error {
	dir := filepath.Join(outDir, p.Slug)
	data := page{Site: cfg, Post: p, HasHome: hasHome,
		URL:    postAddress(cfg, p),
		Image:  heroAddress(cfg, p),
		Schema: postSchema(cfg, p, hasHome),
		// The renderer escapes every piece of text, so its output is safe to
		// place in the page as it is.
		Body: template.HTML(render.BodyHTML(p.Doc)),
	}
	if err := renderPage(filepath.Join(dir, "index.html"), "post.html", data); err != nil {
		return err
	}
	return copyAssets(filepath.Dir(p.File), dir)
}

// writeHome writes the homepage, listing every post.
func writeHome(outDir string, cfg Config, posts []Post) error {
	data := page{Site: cfg, Posts: posts, HasHome: true, URL: cfg.address(""), Schema: blogSchema(cfg, posts)}
	return renderPage(filepath.Join(outDir, "index.html"), "home.html", data)
}

// writeTags writes tags/<tag>/index.html for every tag, listing its posts in
// the same order as posts.
func writeTags(outDir string, cfg Config, posts []Post) error {
	byTag := map[string][]Post{}
	for _, p := range posts {
		for _, tag := range p.Doc.Details.Tags {
			byTag[tag] = append(byTag[tag], p)
		}
	}
	for tag, tagged := range byTag {
		data := page{Site: cfg, Posts: tagged, HasHome: true, Tag: tag, Root: "../../",
			URL: cfg.address(tagsDir + "/" + tag + "/")}
		if err := renderPage(filepath.Join(outDir, tagsDir, tag, "index.html"), "tag.html", data); err != nil {
			return err
		}
	}
	return nil
}

// renderPage runs the template called name and writes the result to path.
func renderPage(path, name string, data page) error {
	var b strings.Builder
	if err := templates.ExecuteTemplate(&b, name, data); err != nil {
		return err
	}
	return writeFile(path, []byte(b.String()))
}
