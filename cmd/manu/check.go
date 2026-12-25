package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/manwindersingh1712/manu-lang/parser"
	"github.com/manwindersingh1712/manu-lang/site"
)

func runCheck(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: manu check <file or folder>...")
		return exitUsage
	}
	var errs parser.ErrorList
	count := 0
	for _, arg := range args {
		err := filepath.WalkDir(arg, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && path != arg && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			if d.IsDir() || !strings.HasSuffix(path, ".manu") {
				return nil
			}
			count++
			var cerr error
			if d.Name() == "site.manu" {
				_, cerr = site.LoadConfig(path)
			} else {
				_, cerr = site.CheckPost(path)
			}
			var list parser.ErrorList
			if errors.As(cerr, &list) {
				errs = append(errs, list...)
				return nil
			}
			return cerr
		})
		if err != nil {
			return fail(stderr, err)
		}
	}
	if err := errs.Err(); err != nil {
		return fail(stderr, err)
	}
	fmt.Fprintf(stdout, "%d files, no mistakes\n", count)
	return exitOK
}
