// Command manu checks .manu posts and turns them into a website.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	manu "github.com/manwindersingh1712/manu-lang"
	"github.com/manwindersingh1712/manu-lang/site"
)

const usage = `manu turns .manu posts into a website.

Usage:
  manu check <file or folder>...      report every mistake
  manu ast <file>                     print the parsed post as JSON
  manu md [-w] <file>                 print the post as Markdown; -w writes README.md beside it
  manu build [-o dir] [-drafts] <folder or file>
                                      build the site (default output: public)
  manu new [-dir posts] <title>       start a new draft post
`

// Exit codes: 0 when all is well, 1 when a post has mistakes or a build
// fails, 2 when the command itself is used wrongly.
const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is main without the os calls, so tests can call it.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "check":
		return check(rest, stdout, stderr)
	case "ast":
		return ast(rest, stdout, stderr)
	case "md":
		return md(rest, stdout, stderr)
	case "build":
		return build(rest, stdout, stderr)
	case "new":
		return newPost(rest, stdout, stderr)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "manu: unknown command %q\n\n%s", cmd, usage)
		return exitUsage
	}
}

// flags makes a flag set that reports mistakes on stderr instead of exiting.
func flags(name string, stderr io.Writer) *flag.FlagSet {
	set := flag.NewFlagSet("manu "+name, flag.ContinueOnError)
	set.SetOutput(stderr)
	return set
}

// fail prints err and returns the right exit code: content mistakes are 1.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, err)
	return exitFail
}

func check(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: manu check <file or folder>...")
		return exitUsage
	}
	var errs manu.ErrorList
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
			var list manu.ErrorList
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

// readOne parses the single file named in args.
func readOne(name string, args []string, stderr io.Writer) (manu.Document, string, int) {
	if len(args) != 1 {
		fmt.Fprintf(stderr, "usage: manu %s <file>\n", name)
		return manu.Document{}, "", exitUsage
	}
	doc, err := site.CheckPost(args[0])
	if err != nil {
		return doc, "", fail(stderr, err)
	}
	return doc, args[0], exitOK
}

func ast(args []string, stdout, stderr io.Writer) int {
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

func md(args []string, stdout, stderr io.Writer) int {
	f := flags("md", stderr)
	write := f.Bool("w", false, "write README.md beside the post instead of printing")
	if err := f.Parse(args); err != nil {
		return exitUsage
	}
	doc, file, code := readOne("md", f.Args(), stderr)
	if code != exitOK {
		return code
	}
	text := manu.Markdown(doc)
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

func build(args []string, stdout, stderr io.Writer) int {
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

func newPost(args []string, stdout, stderr io.Writer) int {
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
