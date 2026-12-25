package parser

import (
	"slices"
	"strings"
	"time"

	"github.com/manwindersingh1712/manu-lang/ast"
)

// details reads the ":: key value" lines at the top and returns the lines
// after them.
func (p *parser) details(d *ast.Details, lines []line) []line {
	seen := map[string]bool{}
	for i, ln := range lines {
		t := strings.TrimSpace(ln.text)
		switch {
		case t == "" || strings.HasPrefix(t, "//"):
			continue
		case strings.HasPrefix(t, "::") && !strings.HasPrefix(t, ":::"):
			p.detail(d, ln.num, t, seen)
		default:
			return lines[i:]
		}
	}
	return nil
}

var detailKeys = []string{"title", "summary", "hero", "tags", "date", "status", "author", "slug"}

func (p *parser) detail(d *ast.Details, num int, t string, seen map[string]bool) {
	if !strings.HasPrefix(t, ":: ") {
		p.errorf(num, "write a space after ::")
		return
	}
	key, value, _ := strings.Cut(strings.TrimSpace(t[3:]), " ")
	value = strings.TrimSpace(value)

	lower := strings.ToLower(key)
	switch {
	case key != lower:
		p.errorf(num, "detail keys are lowercase: write %q", lower)
		return
	case !slices.Contains(detailKeys, key):
		p.errorf(num, "unknown detail %q (known: %s)", key, strings.Join(detailKeys, ", "))
		return
	case seen[key]:
		p.errorf(num, "%s is set twice", key)
		return
	case value == "":
		p.errorf(num, "%s has no value", key)
		return
	}
	seen[key] = true

	switch key {
	case "title":
		d.Title = value
	case "summary":
		d.Summary = value
	case "hero":
		d.Hero = value
		d.HeroLine = num
		if msg := checkURL(value); msg != "" {
			p.errorf(num, "hero: %s", msg)
		}
	case "tags":
		d.Tags = splitTags(value)
		seenTag := map[string]bool{}
		for _, tag := range d.Tags {
			switch {
			case tag == "":
				p.errorf(num, "tags has an empty tag between commas")
			case !ValidSlug(tag):
				p.errorf(num, "tag may use only a-z, 0-9 and single hyphens inside, not %q", tag)
			case seenTag[tag]:
				p.errorf(num, "tag %q is repeated", tag)
			}
			seenTag[tag] = true
		}
	case "date":
		d.Date = value
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			p.errorf(num, "date must be a real date written YYYY-MM-DD, not %q", value)
		}
	case "status":
		d.Status = value
		if value != "draft" && value != "published" {
			p.errorf(num, "status must be draft or published, not %q", value)
		}
	case "author":
		d.Author = value
	case "slug":
		d.Slug = value
		if !ValidSlug(value) {
			p.errorf(num, "slug may use only a-z, 0-9 and single hyphens inside, not %q", value)
		}
	}
}

// ValidSlug reports whether s can be used as the address of a post:
// lowercase ASCII letters and digits, with single hyphens between them.
func ValidSlug(s string) bool {
	if s == "" || s[0] == '-' || s[len(s)-1] == '-' || strings.Contains(s, "--") {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// splitTags splits "go, git" into its tags, with the spaces around each one
// removed.
func splitTags(value string) []string {
	tags := strings.Split(value, ",")
	for i, tag := range tags {
		tags[i] = strings.TrimSpace(tag)
	}
	return tags
}
