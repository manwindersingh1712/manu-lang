package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/manwindersingh1712/manu-lang/ast"
	"github.com/manwindersingh1712/manu-lang/render"
	"github.com/manwindersingh1712/manu-lang/site"
)

// readOne parses the single file named in args.
func readOne(name string, args []string, stderr io.Writer) (ast.Document, string, int) {
	if len(args) != 1 {
		fmt.Fprintf(stderr, "usage: manu %s <file>\n", name)
		return ast.Document{}, "", exitUsage
	}
	doc, err := site.CheckPost(args[0])
	if err != nil {
		return doc, "", fail(stderr, err)
	}
	return doc, args[0], exitOK
}

func runAST(args []string, stdout, stderr io.Writer) int {
	doc, _, code := readOne("ast", args, stderr)
	if code != exitOK {
		return code
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintln(stdout, string(data))
	return exitOK
}

func runMarkdown(args []string, stdout, stderr io.Writer) int {
	f := flags("md", stderr)
	write := f.Bool("w", false, "write README.md beside the post instead of printing")
	if err := f.Parse(args); err != nil {
		return exitUsage
	}
	doc, file, code := readOne("md", f.Args(), stderr)
	if code != exitOK {
		return code
	}
	text := render.Markdown(doc)
	if !*write {
		fmt.Fprint(stdout, text)
		return exitOK
	}
	out := filepath.Join(filepath.Dir(file), "README.md")
	if err := os.WriteFile(out, []byte(text), 0o644); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintln(stdout, "wrote", out)
	return exitOK
}
