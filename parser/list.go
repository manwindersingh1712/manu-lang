package parser

import (
	"strconv"
	"strings"
)

// indented reports whether a line starts with at least two spaces or a tab.
func indented(s string) bool {
	return strings.HasPrefix(s, "  ") || strings.HasPrefix(s, "\t")
}

// listMarker reads "- text" or "N. text". num is set for numbered items.
func listMarker(t string) (ordered bool, num int, text string, ok bool) {
	if t == "-" || strings.HasPrefix(t, "- ") {
		return false, 0, strings.TrimSpace(t[1:]), true
	}
	digits := 0
	for digits < len(t) && t[digits] >= '0' && t[digits] <= '9' {
		digits++
	}
	if digits == 0 || digits == len(t) || t[digits] != '.' {
		return false, 0, "", false
	}
	rest := t[digits+1:]
	if rest != "" && rest[0] != ' ' {
		return false, 0, "", false
	}
	n, err := strconv.Atoi(t[:digits])
	if err != nil {
		return false, 0, "", false
	}
	return true, n, strings.TrimSpace(rest), true
}
