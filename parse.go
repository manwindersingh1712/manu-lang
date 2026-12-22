package manu

import "strings"

// Parse reads src in one pass and splits it into paragraphs.
// Lines next to each other form a paragraph; a blank line ends it.
func Parse(src string) Document {
	var doc Document
	var lines []string

	flush := func() {
		if len(lines) > 0 {
			text := strings.Join(lines, " ")
			doc.Paragraphs = append(doc.Paragraphs, Paragraph{Text: text})
			lines = nil
		}
	}

	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		lines = append(lines, line)
	}
	flush()

	return doc
}
