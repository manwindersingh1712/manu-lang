package site

import "time"

// This file holds what search engines and answer engines read: full
// addresses for each page and schema.org data, which the templates write as
// JSON-LD inside <script type="application/ld+json">. html/template encodes
// the value as JSON there, so these are plain structs with json tags.

// address returns the full address of path under the blog's url, or "" when
// the blog has no url, as when one post is built on its own.
func (c Config) address(path string) string {
	if c.URL == "" {
		return ""
	}
	return c.URL + "/" + path
}

// postAddress is the full address of a post's page.
func postAddress(cfg Config, p Post) string { return cfg.address(p.Slug + "/") }

// heroAddress is the full address of a post's hero picture, or "".
func heroAddress(cfg Config, p Post) string {
	if p.Doc.Details.Hero == "" {
		return ""
	}
	return cfg.address(p.Slug + "/" + p.Doc.Details.Hero)
}

type person struct {
	Type string `json:"@type"`
	Name string `json:"name"`
}

func newPerson(name string) *person {
	if name == "" {
		return nil
	}
	return &person{Type: "Person", Name: name}
}

// blogPosting is schema.org/BlogPosting, for a post's page.
type blogPosting struct {
	Context       string  `json:"@context,omitempty"`
	Type          string  `json:"@type"`
	Headline      string  `json:"headline"`
	Description   string  `json:"description,omitempty"`
	URL           string  `json:"url,omitempty"`
	MainEntity    string  `json:"mainEntityOfPage,omitempty"`
	DatePublished string  `json:"datePublished,omitempty"`
	DateModified  string  `json:"dateModified,omitempty"`
	Author        *person `json:"author,omitempty"`
	Image         string  `json:"image,omitempty"`
	Keywords      string  `json:"keywords,omitempty"`
	WordCount     int     `json:"wordCount,omitempty"`
	Language      string  `json:"inLanguage,omitempty"`
	IsPartOf      *blog   `json:"isPartOf,omitempty"`
}

// blog is schema.org/Blog, for the homepage. Inside a post it names the blog
// the post belongs to.
type blog struct {
	Context     string        `json:"@context,omitempty"`
	Type        string        `json:"@type"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	URL         string        `json:"url,omitempty"`
	Author      *person       `json:"author,omitempty"`
	Posts       []blogPosting `json:"blogPost,omitempty"`
}

func timestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// postSchema describes one post in full, for its own page.
func postSchema(cfg Config, p Post, hasHome bool) blogPosting {
	s := blogPosting{
		Context:       "https://schema.org",
		Type:          "BlogPosting",
		Headline:      p.Doc.Details.Title,
		Description:   p.Doc.Details.Summary,
		URL:           postAddress(cfg, p),
		MainEntity:    postAddress(cfg, p),
		DatePublished: timestamp(p.Published),
		DateModified:  timestamp(p.Updated),
		Author:        newPerson(p.Author),
		Image:         heroAddress(cfg, p),
		WordCount:     p.WordCount(),
		Language:      "en",
	}
	for i, tag := range p.Doc.Details.Tags {
		if i > 0 {
			s.Keywords += ", "
		}
		s.Keywords += tag
	}
	if hasHome {
		s.IsPartOf = &blog{Type: "Blog", Name: cfg.Title, URL: cfg.address("")}
	}
	return s
}

// blogSchema describes the blog and lists its posts briefly, for the homepage.
func blogSchema(cfg Config, posts []Post) blog {
	s := blog{
		Context:     "https://schema.org",
		Type:        "Blog",
		Name:        cfg.Title,
		Description: cfg.Description,
		URL:         cfg.address(""),
		Author:      newPerson(cfg.Author),
	}
	for _, p := range posts {
		if p.Draft() {
			continue
		}
		s.Posts = append(s.Posts, blogPosting{
			Type:          "BlogPosting",
			Headline:      p.Doc.Details.Title,
			Description:   p.Doc.Details.Summary,
			URL:           postAddress(cfg, p),
			DatePublished: timestamp(p.Published),
		})
	}
	return s
}
