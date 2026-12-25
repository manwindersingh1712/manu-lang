package parser

import (
	"testing"
)

func TestParseNoErrorIsNil(t *testing.T) {
	// An empty ErrorList inside an error is not nil; Parse must return a real nil.
	if _, err := Parse("f.manu", "hello"); err != nil {
		t.Errorf("Parse of valid text returned %#v, want nil", err)
	}
}

func TestErrorListSorted(t *testing.T) {
	list := ErrorList{
		{File: "b.manu", Line: 1, Msg: "x"},
		{File: "a.manu", Line: 9, Msg: "y"},
		{File: "a.manu", Line: 2, Msg: "z"},
	}
	want := "a.manu:2: z\na.manu:9: y\nb.manu:1: x"
	if got := list.Err().Error(); got != want {
		t.Errorf("Err() =\n%s\nwant\n%s", got, want)
	}
}
