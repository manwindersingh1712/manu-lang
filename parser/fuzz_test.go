package parser

import (
	"encoding/json"
	"testing"

	"github.com/manwindersingh1712/manu-lang/render"
)

// FuzzParse feeds the parser random text. Whatever the input, Parse must
// return, never panic, and its result must render and marshal cleanly.
//
// go test runs only the seeds below. To search for new failures, run:
//
//	go test ./parser -run '^$' -fuzz FuzzParse -fuzztime 1m
func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		":: title T\n:: tags go, git\n\nHi *there* _you_ `x` [link](https://go.dev)",
		"= A\n== B\n=== C\n- one\n  two\n1. first\n> quote\n---",
		"```go\nfmt.Println(1)\n```\n::: note\ninside\n:::\n![caption](pic.png)",
		"::: update 2026-12-25\n```\n  ```\n:::\n```\n:::",
		"*_`[\\", "::", ":::", "=", "1.", "> >", "![](",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		doc, _ := Parse("f.manu", src)
		render.HTML(doc)
		render.Markdown(doc)
		if _, err := json.Marshal(doc); err != nil {
			t.Fatalf("json.Marshal failed for %q: %v", src, err)
		}
	})
}
