package parser

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Error is one mistake in a file, with the line it is on.
type Error struct {
	File string
	Line int
	Msg  string
}

func (e *Error) Error() string {
	if e.File == "" {
		return fmt.Sprintf("line %d: %s", e.Line, e.Msg)
	}
	return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg)
}

// ErrorList is every mistake found, so they can all be fixed in one go.
// It is itself an error, printed one mistake per line.
type ErrorList []*Error

func (l ErrorList) Error() string {
	msgs := make([]string, len(l))
	for i, e := range l {
		msgs[i] = e.Error()
	}
	return strings.Join(msgs, "\n")
}

// Err sorts the list by file and line and returns it as an error, or nil if
// it is empty.
//
// Returning nil explicitly matters: an empty ErrorList stored in an error
// variable is not equal to nil, so callers would think something went wrong.
func (l ErrorList) Err() error {
	if len(l) == 0 {
		return nil
	}
	slices.SortStableFunc(l, func(a, b *Error) int {
		if c := cmp.Compare(a.File, b.File); c != 0 {
			return c
		}
		return cmp.Compare(a.Line, b.Line)
	})
	return l
}
