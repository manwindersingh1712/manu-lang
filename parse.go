package manu

import "strings"

// Parse reads src in one pass and splits it into blocks.
// Lines next to each other form a paragraph; a blank line or a heading ends it.
func Parse(src string) Document {
	var doc Document
	var lines []string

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
		if h, ok := parseHeading(line); ok {
			flush()
			doc.Blocks = append(doc.Blocks, h)
			continue
		}
		lines = append(lines, line)
	}
	flush()

	return doc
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
