package manu

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Block
	}{
		// Paragraphs
		{"empty", "", nil},
		{"whitespace only", " \n\t\n", nil},
		{"one line", "hello", []Block{Paragraph{"hello"}}},
		{"lines join with a space", "one\ntwo", []Block{Paragraph{"one two"}}},
		{"blank line splits", "one\n\ntwo", []Block{Paragraph{"one"}, Paragraph{"two"}}},
		{"extra blank lines", "\n\none\n\n\n\ntwo\n\n", []Block{Paragraph{"one"}, Paragraph{"two"}}},
		{"spaces-only line is blank", "one\n  \t\ntwo", []Block{Paragraph{"one"}, Paragraph{"two"}}},
		{"surrounding spaces trimmed", "  one  \n\ttwo", []Block{Paragraph{"one two"}}},
		{"windows line endings", "one\r\ntwo\r\n\r\nthree\r\n", []Block{Paragraph{"one two"}, Paragraph{"three"}}},
		{"unicode kept", "naïve café 🌍", []Block{Paragraph{"naïve café 🌍"}}},

		// Headings
		{"section", "= Why git", []Block{Heading{Level: 1, Text: "Why git"}}},
		{"subsection", "== The short answer", []Block{Heading{Level: 2, Text: "The short answer"}}},
		{"sub-subsection", "=== A detail", []Block{Heading{Level: 3, Text: "A detail"}}},
		{"heading text trimmed", "=   Spaced out  ", []Block{Heading{Level: 1, Text: "Spaced out"}}},
		{"heading ends a paragraph", "some text\n= Next", []Block{Paragraph{"some text"}, Heading{Level: 1, Text: "Next"}}},
		{"heading then paragraph", "= Title\nbody text", []Block{Heading{Level: 1, Text: "Title"}, Paragraph{"body text"}}},
		{"mixed in order", "= A\n\none\n\n== B\ntwo\nthree", []Block{
			Heading{Level: 1, Text: "A"},
			Paragraph{"one"},
			Heading{Level: 2, Text: "B"},
			Paragraph{"two three"},
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.src)
			if !slices.Equal(got.Blocks, tc.want) {
				t.Errorf("Parse(%q).Blocks = %#v, want %#v", tc.src, got.Blocks, tc.want)
			}
		})
	}
}
