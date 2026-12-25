package parser

import (
	"testing"
)

func TestHeadingID(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"Why git", "why-git"},
		{"Q&A: what's new?", "qa-whats-new"},
		{"Café 🌍", "café"},
		{"Version 2", "version-2"},
		{"one - two", "one-two"},
		{"  -lots   of   space-  ", "lots-of-space"},
		{"ÜBER", "über"},
		{"snake_case", "snakecase"},
		{"!!!", ""},
	}

	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			if got := headingID(tc.text); got != tc.want {
				t.Errorf("headingID(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
