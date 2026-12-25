package ast_test

import (
	"encoding/json"
	"testing"

	"github.com/manwindersingh1712/manu-lang/parser"
)

func TestJSON(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"empty", "", `{"details":{},"blocks":null}`},
		{"details", ":: title T\n:: tags a, b", `{"details":{"title":"T","tags":["a","b"]},"blocks":null}`},
		{"paragraph", "Hi *you*.", `{"details":{},"blocks":[{"type":"paragraph","content":[` +
			`{"type":"text","text":"Hi "},{"type":"strong","content":[{"type":"text","text":"you"}]},{"type":"text","text":"."}]}]}`},
		{"heading", "= Why git", `{"details":{},"blocks":[{"type":"heading","level":1,"text":"Why git","id":"why-git"}]}`},
		{"list", "1. a", `{"details":{},"blocks":[{"type":"list","ordered":true,"items":[[{"type":"text","text":"a"}]]}]}`},
		{"update", "::: update 2027-01-10\nx\n:::", `{"details":{},"blocks":[{"type":"named","kind":"update","date":"2027-01-10",` +
			`"blocks":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`},
		{"code and divider", "```go\nx\n```\n---", `{"details":{},"blocks":[{"type":"code","lang":"go","code":"x"},{"type":"divider"}]}`},
		{"quote and figure", "> q\n\n![C](c.png)", `{"details":{},"blocks":[{"type":"quote","blocks":[` +
			`{"type":"paragraph","content":[{"type":"text","text":"q"}]}]},{"type":"figure","caption":"C","src":"c.png"}]}`},
		{"link and code", "[a](/b) `c` _d_", `{"details":{},"blocks":[{"type":"paragraph","content":[` +
			`{"type":"link","url":"/b","content":[{"type":"text","text":"a"}]},{"type":"text","text":" "},` +
			`{"type":"code","text":"c"},{"type":"text","text":" "},{"type":"emphasis","content":[{"type":"text","text":"d"}]}]}]}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := parser.Parse("f.manu", tc.src)
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("JSON of %q =\n%s\nwant\n%s", tc.src, got, tc.want)
			}
		})
	}
}
