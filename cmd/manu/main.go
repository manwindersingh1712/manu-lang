// Command manu checks .manu posts and turns them into a website.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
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
		return runCheck(rest, stdout, stderr)
	case "ast":
		return runAST(rest, stdout, stderr)
	case "md":
		return runMarkdown(rest, stdout, stderr)
	case "build":
		return runBuild(rest, stdout, stderr)
	case "new":
		return runNew(rest, stdout, stderr)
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
