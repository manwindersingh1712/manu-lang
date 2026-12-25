// Package site turns a folder of .manu posts into a static website.
package site

import (
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	manu "github.com/manwindersingh1712/manu-lang"
)

// Config is the blog's own details, read from site.manu.
type Config struct {
	Title       string // name of the blog
	Author      string // default author of every post
	URL         string // full address of the homepage, such as https://manwindersingh.tech/blog
	Description string // one line for the homepage and the feed
	Repo        string // GitHub address of the posts' repository, for revision links
	Branch      string // branch for revision links; "main" if not set
}

var configKeys = []string{"title", "author", "url", "description", "repo", "branch"}

// LoadConfig reads site.manu. It uses the same ":: key value" lines as a
// post's details, with its own keys. title and url are required.
func LoadConfig(path string) (Config, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return parseConfig(path, string(src))
}

func parseConfig(path, src string) (Config, error) {
	var cfg Config
	var errs manu.ErrorList
	fail := func(num int, format string, args ...any) {
		errs = append(errs, &manu.Error{File: path, Line: num, Msg: fmt.Sprintf(format, args...)})
	}

	seen := map[string]bool{}
	for i, raw := range strings.Split(src, "\n") {
		num := i + 1
		t := strings.TrimSpace(raw)
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		if !strings.HasPrefix(t, ":: ") {
			fail(num, "site.manu holds only :: key value lines")
			continue
		}
		key, value, _ := strings.Cut(strings.TrimSpace(t[3:]), " ")
		value = strings.TrimSpace(value)
		switch {
		case !slices.Contains(configKeys, key):
			fail(num, "unknown site detail %q (known: %s)", key, strings.Join(configKeys, ", "))
			continue
		case seen[key]:
			fail(num, "%s is set twice", key)
			continue
		case value == "":
			fail(num, "%s has no value", key)
			continue
		}
		seen[key] = true

		switch key {
		case "title":
			cfg.Title = value
		case "author":
			cfg.Author = value
		case "url":
			cfg.URL = strings.TrimSuffix(value, "/")
			if u, err := url.Parse(value); err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				fail(num, "url must be a full address such as https://example.com/blog")
			}
		case "description":
			cfg.Description = value
		case "repo":
			cfg.Repo = strings.TrimSuffix(value, "/")
		case "branch":
			cfg.Branch = value
		}
	}
	if cfg.Title == "" {
		fail(1, "site.manu needs a title")
	}
	if cfg.URL == "" {
		fail(1, "site.manu needs a url, for links in the feed")
	}
	if cfg.Branch == "" {
		cfg.Branch = "main"
	}
	return cfg, errs.Err()
}
