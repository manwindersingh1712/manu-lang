package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func runNew(args []string, stdout, stderr io.Writer) int {
	f := flags("new", stderr)
	dir := f.String("dir", "posts", "folder that holds the posts")
	if err := f.Parse(args); err != nil {
		return exitUsage
	}
	title := strings.TrimSpace(strings.Join(f.Args(), " "))
	if title == "" {
		fmt.Fprintln(stderr, `usage: manu new [-dir posts] "Post title"`)
		return exitUsage
	}
	slug := slugify(title)
	if slug == "" {
		fmt.Fprintf(stderr, "manu: %q has no letters or digits to make an address from\n", title)
		return exitUsage
	}
	file := filepath.Join(*dir, slug, "post.manu")
	if _, err := os.Stat(file); err == nil {
		fmt.Fprintf(stderr, "manu: %s already exists\n", file)
		return exitFail
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return fail(stderr, err)
	}
	text := ":: title  " + title + "\n:: status draft\n\nStart writing here.\n"
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintln(stdout, "created", file)
	return exitOK
}

// slugify makes a post address from a title: lowercase a-z and 0-9, with
// single hyphens between words. Other letters are dropped, so the address is
// plain ASCII.
func slugify(title string) string {
	var b strings.Builder
	pending := false
	for _, r := range strings.ToLower(title) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if pending && b.Len() > 0 {
				b.WriteByte('-')
			}
			pending = false
			b.WriteRune(r)
		} else {
			pending = true
		}
	}
	return b.String()
}
