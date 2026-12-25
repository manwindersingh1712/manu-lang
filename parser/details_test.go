package parser

import (
	"reflect"
	"testing"

	"github.com/manwindersingh1712/manu-lang/ast"
)

func TestParseDetails(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		wantDetails ast.Details
		wantBlocks  []ast.Block
	}{
		{"no details", "Hello.", ast.Details{}, []ast.Block{para("Hello.")}},
		{"title only", ":: title Why git\n\nHello.",
			ast.Details{Title: "Why git"}, []ast.Block{para("Hello.")}},
		{"all keys", ":: title T\n:: summary S\n:: hero h.png\n:: tags git, writing\n" +
			":: date 2026-12-24\n:: status draft\n:: author M\n:: slug my-post",
			ast.Details{Title: "T", Summary: "S", Hero: "h.png", HeroLine: 3, Tags: []string{"git", "writing"},
				Date: "2026-12-24", Status: "draft", Author: "M", Slug: "my-post"}, nil},
		{"tags trimmed", ":: tags  go ,git,  writing ",
			ast.Details{Tags: []string{"go", "git", "writing"}}, nil},
		{"aligned values", ":: title   Why git\n:: summary Every edit.",
			ast.Details{Title: "Why git", Summary: "Every edit."}, nil},
		{"inner spaces kept", ":: title  Two  spaces  ",
			ast.Details{Title: "Two  spaces"}, nil},
		{"blank lines between details", "\n:: title T\n\n\n:: date 2026-12-24\n\nBody",
			ast.Details{Title: "T", Date: "2026-12-24"}, []ast.Block{para("Body")}},
		{"comment between details", ":: title T\n// draft idea\n:: status draft",
			ast.Details{Title: "T", Status: "draft"}, nil},
		{"body straight after details", ":: title T\nBody",
			ast.Details{Title: "T"}, []ast.Block{para("Body")}},
		{"heading after details", ":: title T\n\n= Start",
			ast.Details{Title: "T"}, []ast.Block{ast.Heading{Level: 1, Text: "Start", ID: "start"}}},
		{"windows line endings", ":: title T\r\n:: date 2026-12-24\r\n\r\nBody\r\n",
			ast.Details{Title: "T", Date: "2026-12-24"}, []ast.Block{para("Body")}},
		{"named block is not a detail", ":: title T\n::: note\nx\n:::",
			ast.Details{Title: "T"}, []ast.Block{ast.NamedBlock{Kind: "note", Blocks: []ast.Block{para("x")}}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := mustParse(t, tc.src)
			if !reflect.DeepEqual(got.Details, tc.wantDetails) {
				t.Errorf("Parse(%q).Details = %+v, want %+v", tc.src, got.Details, tc.wantDetails)
			}
			if !reflect.DeepEqual(got.Blocks, tc.wantBlocks) {
				t.Errorf("Parse(%q).Blocks = %#v, want %#v", tc.src, got.Blocks, tc.wantBlocks)
			}
		})
	}
}
