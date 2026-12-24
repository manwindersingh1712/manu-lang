package manu

import (
	"strconv"
	"strings"
	"unicode"
)

// Parse reads src in one pass and splits it into blocks.
// Lines next to each other form a paragraph; a blank line or a heading ends it.
func Parse(src string) Document {
	var doc Document
	var lines []string
	used := map[string]bool{}
	inBody := false

	flush := func() {
		if len(lines) > 0 {
			text := strings.Join(lines, " ")
			doc.Blocks = append(doc.Blocks, Paragraph{Text: text})
			lines = nil
		}
	}

	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		if !inBody && strings.HasPrefix(line, ":: ") {
			setDetail(&doc.Details, line)
			continue
		}
		inBody = true
		if h, ok := parseHeading(line); ok {
			flush()
			h.ID = uniqueID(headingID(h.Text), used)
			doc.Blocks = append(doc.Blocks, h)
			continue
		}
		lines = append(lines, line)
	}
	flush()

	return doc
}

// setDetail reads one ":: key value" line into d. Unknown keys are ignored
// for now.
func setDetail(d *Details, line string) {
	key, value, _ := strings.Cut(strings.TrimPrefix(line, ":: "), " ")
	value = strings.TrimSpace(value)
	switch key {
	case "title":
		d.Title = value
	case "summary":
		d.Summary = value
	case "hero":
		d.Hero = value
	case "tags":
		d.Tags = value
	case "date":
		d.Date = value
	case "status":
		d.Status = value
	case "author":
		d.Author = value
	case "slug":
		d.Slug = value
	}
}

// parseHeading reports whether line is a heading: one to three "=" signs,
// then a space, then the text.
func parseHeading(line string) (Heading, bool) {
	level := 0
	for level < len(line) && line[level] == '=' {
		level++
	}
	if level < 1 || level > 3 || level == len(line) || line[level] != ' ' {
		return Heading{}, false
	}
	return Heading{Level: level, Text: strings.TrimSpace(line[level:])}, true
}

// headingID makes a link id from heading text: lowercase letters and digits,
// with spaces and hyphens turned into single hyphens. Everything else is dropped.
func headingID(text string) string {
	var b strings.Builder
	pending := false
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if pending && b.Len() > 0 {
				b.WriteByte('-')
			}
			pending = false
			b.WriteRune(unicode.ToLower(r))
		case r == ' ' || r == '-':
			pending = true
		}
	}
	return b.String()
}

// uniqueID returns id, or id-2, id-3 and so on if it is taken, and marks the
// result as used.
func uniqueID(id string, used map[string]bool) string {
	result := id
	for n := 2; used[result]; n++ {
		result = id + "-" + strconv.Itoa(n)
	}
	used[result] = true
	return result
}
