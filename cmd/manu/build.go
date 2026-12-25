package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/manwindersingh1712/manu-lang/site"
)

func runBuild(args []string, stdout, stderr io.Writer) int {
	f := flags("build", stderr)
	out := f.String("o", "public", "output folder")
	drafts := f.Bool("drafts", false, "include draft posts")
	if err := f.Parse(args); err != nil {
		return exitUsage
	}
	if f.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: manu build [-o dir] [-drafts] <folder or file>")
		return exitUsage
	}
	src := f.Arg(0)
	info, err := os.Stat(src)
	if err != nil {
		return fail(stderr, err)
	}
	if !info.IsDir() {
		p, err := site.BuildPost(src, *out)
		if err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintln(stdout, "built", filepath.Join(*out, p.Slug, "index.html"))
		return exitOK
	}
	if err := site.Build(src, *out, site.Options{Drafts: *drafts}); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintln(stdout, "built", *out)
	return exitOK
}
