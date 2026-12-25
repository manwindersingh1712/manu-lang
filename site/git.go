package site

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var errNotInGit = errors.New("file has no git history")

// gitDates returns the author dates of the first and the latest commit of
// file, following renames.
func gitDates(file string) (first, last time.Time, err error) {
	dir, name := filepath.Split(file)
	if dir == "" {
		dir = "."
	}
	out, err := exec.Command("git", "-C", dir, "log", "--follow", "--format=%aI", "--", name).Output()
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	dates := strings.Fields(string(out))
	if len(dates) == 0 {
		return time.Time{}, time.Time{}, errNotInGit
	}
	// git lists the newest commit first.
	if last, err = time.Parse(time.RFC3339, dates[0]); err != nil {
		return time.Time{}, time.Time{}, err
	}
	if first, err = time.Parse(time.RFC3339, dates[len(dates)-1]); err != nil {
		return time.Time{}, time.Time{}, err
	}
	return first, last, nil
}

// gitPath returns file's path inside its repository, such as
// posts/why-git/post.manu.
//
// It asks git for the folder's place in the repository rather than comparing
// full paths, because on macOS /var is a link to /private/var and the two
// spellings of a path do not match.
func gitPath(file string) (string, error) {
	dir, name := filepath.Split(file)
	if dir == "" {
		dir = "."
	}
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-prefix").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)) + name, nil
}
