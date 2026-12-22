package manu

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []Paragraph
	}{
		{"empty", "", nil},
		{"whitespace only", " \n\t\n", nil},
		{"one line", "hello", []Paragraph{{"hello"}}},
		{"lines join with a space", "one\ntwo", []Paragraph{{"one two"}}},
		{"blank line splits", "one\n\ntwo", []Paragraph{{"one"}, {"two"}}},
		{"extra blank lines", "\n\none\n\n\n\ntwo\n\n", []Paragraph{{"one"}, {"two"}}},
		{"spaces-only line is blank", "one\n  \t\ntwo", []Paragraph{{"one"}, {"two"}}},
		{"surrounding spaces trimmed", "  one  \n\ttwo", []Paragraph{{"one two"}}},
		{"windows line endings", "one\r\ntwo\r\n\r\nthree\r\n", []Paragraph{{"one two"}, {"three"}}},
		{"unicode kept", "naïve café 🌍", []Paragraph{{"naïve café 🌍"}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.src)
			if !slices.Equal(got.Paragraphs, tc.want) {
				t.Errorf("Parse(%q).Paragraphs = %v, want %v", tc.src, got.Paragraphs, tc.want)
			}
		})
	}
}
