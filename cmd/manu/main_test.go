package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runManu runs the command with args and returns its exit code and output.
func runManu(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUsage(t *testing.T) {
	tests := []struct {
		args []string
		code int
	}{
		{nil, exitUsage},
		{[]string{"shout"}, exitUsage},
		{[]string{"help"}, exitOK},
		{[]string{"check"}, exitUsage},
		{[]string{"ast"}, exitUsage},
		{[]string{"build"}, exitUsage},
		{[]string{"new"}, exitUsage},
		{[]string{"build", "-nope", "x"}, exitUsage},
	}
	for _, tc := range tests {
		if code, _, _ := runManu(tc.args...); code != tc.code {
			t.Errorf("manu %q exit code = %d, want %d", tc.args, code, tc.code)
		}
	}
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good", "post.manu")
	bad := filepath.Join(dir, "bad", "post.manu")
	writeFile(t, good, ":: title Good\n\nFine.")
	writeFile(t, bad, ":: title Bad\n\n==== deep\n\n*open")

	code, out, _ := runManu("check", good)
	if code != exitOK || out != "1 files, no mistakes\n" {
		t.Errorf("check good: code %d, output %q", code, out)
	}

	code, _, errOut := runManu("check", dir)
	want := bad + ":3: a heading has at most three = signs\n" +
		bad + ":5: * is never closed (write \\* for a literal one)\n"
	if code != exitFail || errOut != want {
		t.Errorf("check folder: code %d, errors\n%s\nwant\n%s", code, errOut, want)
	}
}

func TestAst(t *testing.T) {
	file := filepath.Join(t.TempDir(), "p.manu")
	writeFile(t, file, ":: title T\n\nHi.")
	code, out, _ := runManu("ast", file)
	if code != exitOK || !strings.Contains(out, `"type": "paragraph"`) || !strings.Contains(out, `"title": "T"`) {
		t.Errorf("ast: code %d, output\n%s", code, out)
	}
}

func TestMd(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "post.manu")
	writeFile(t, file, ":: title T\n\n*Hi*.")

	code, out, _ := runManu("md", file)
	if want := "# T\n\n**Hi**.\n"; code != exitOK || out != want {
		t.Errorf("md: code %d, output %q, want %q", code, out, want)
	}

	if code, _, _ := runManu("md", "-w", file); code != exitOK {
		t.Fatalf("md -w: code %d", code)
	}
	data, err := os.ReadFile(filepath.Join(dir, "README.md"))
	if err != nil || string(data) != "# T\n\n**Hi**.\n" {
		t.Errorf("README.md = %q, %v", data, err)
	}
}

func TestNewThenBuild(t *testing.T) {
	dir := t.TempDir()
	posts := filepath.Join(dir, "posts")

	code, out, _ := runManu("new", "-dir", posts, "Hello, World!")
	file := filepath.Join(posts, "hello-world", "post.manu")
	if code != exitOK || out != "created "+file+"\n" {
		t.Fatalf("new: code %d, output %q", code, out)
	}
	if code, _, errOut := runManu("new", "-dir", posts, "Hello, World!"); code != exitFail || !strings.Contains(errOut, "already exists") {
		t.Errorf("new twice: code %d, %q", code, errOut)
	}

	writeFile(t, filepath.Join(dir, "site.manu"), ":: title Blog\n:: url https://example.com/blog")
	out1 := filepath.Join(dir, "out1")
	if code, _, errOut := runManu("build", "-o", out1, dir); code != exitOK {
		t.Fatalf("build: code %d, %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(out1, "hello-world")); err == nil {
		t.Error("a new post is a draft, and drafts are skipped unless asked for")
	}

	out2 := filepath.Join(dir, "out2")
	if code, _, errOut := runManu("build", "-drafts", "-o", out2, dir); code != exitOK {
		t.Fatalf("build -drafts: code %d, %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(out2, "hello-world", "index.html")); err != nil {
		t.Error("build -drafts did not build the draft")
	}

	out3 := filepath.Join(dir, "out3")
	code, out, _ = runManu("build", "-o", out3, file)
	if want := "built " + filepath.Join(out3, "hello-world", "index.html") + "\n"; code != exitOK || out != want {
		t.Errorf("build one post: code %d, output %q, want %q", code, out, want)
	}
}

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"Hello, World!":       "hello-world",
		"  Why git?  ":        "why-git",
		"Café in 2026":        "caf-in-2026",
		"!!!":                 "",
		"Go -- the good bits": "go-the-good-bits",
	}
	for title, want := range tests {
		if got := slugify(title); got != want {
			t.Errorf("slugify(%q) = %q, want %q", title, got, want)
		}
	}
}
