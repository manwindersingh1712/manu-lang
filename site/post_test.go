package site

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/manwindersingh1712/manu-lang/parser"
)

func TestCheckPost(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"p/pic.png": "png",
		"other.png": "png",
	})
	tests := []struct {
		name string
		src  string
		want string // "" for no mistakes; otherwise the message after "post.manu:N: "
	}{
		{"fine", ":: title T\n\n![Cap](pic.png)", ""},
		{"web picture", ":: title T\n\n![Cap](https://example.com/a.png)", ""},
		{"no title", "Hello.", "1: a post needs a title: add :: title at the top"},
		{"missing picture", ":: title T\n\n![Cap](gone.png)", `3: picture: file "gone.png" not found`},
		{"outside the folder", ":: title T\n\n![Cap](../other.png)", `3: picture: "../other.png" is outside the post's folder`},
		{"absolute path", ":: title T\n\n![Cap](/etc/x.png)", `3: picture: "/etc/x.png" must be a file in the post's folder, or an https:// address`},
		{"picture in a note", ":: title T\n\n::: note\n![Cap](gone.png)\n:::", `4: picture: file "gone.png" not found`},
		{"missing hero", ":: title T\n:: hero gone.jpg", `2: hero: file "gone.jpg" not found`},
		{"language mistakes too", ":: title T\n\n*open", "3: * is never closed (write \\* for a literal one)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			file := filepath.Join(dir, "p", "post.manu")
			write(t, dir, map[string]string{"p/post.manu": tc.src})
			_, err := CheckPost(file)
			got := ""
			if err != nil {
				got = strings.TrimPrefix(err.Error(), file+":")
			}
			if got != tc.want {
				t.Errorf("CheckPost error = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadingMinutes(t *testing.T) {
	tests := []struct {
		words, want int
	}{
		{0, 1}, {1, 1}, {200, 1}, {201, 2}, {1000, 5},
	}
	for _, tt := range tests {
		doc, err := parser.Parse("f.manu", ":: title T\n\n"+strings.Repeat("word ", tt.words))
		if err != nil {
			t.Fatal(err)
		}
		if got := (Post{Doc: doc}).ReadingMinutes(); got != tt.want {
			t.Errorf("%d words: ReadingMinutes() = %d, want %d", tt.words, got, tt.want)
		}
	}
}

func TestAuthor(t *testing.T) {
	tests := []struct {
		name, src, siteAuthor, want string
	}{
		{"post sets it", ":: title T\n:: author Pat", "Sam", "Pat"},
		{"site default", ":: title T", "Sam", "Sam"},
		{"neither", ":: title T", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, map[string]string{"post.manu": tc.src})
			p, err := LoadPost(filepath.Join(dir, "post.manu"), Config{Author: tc.siteAuthor})
			if err != nil {
				t.Fatal(err)
			}
			if p.Author != tc.want {
				t.Errorf("Author = %q, want %q", p.Author, tc.want)
			}
		})
	}
}
