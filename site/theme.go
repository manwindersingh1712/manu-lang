package site

import (
	"embed"
	"html/template"
	"path/filepath"
	"time"
)

// theme holds the page templates, the stylesheet and the globe script. It is
// built into the binary, so `go install` gives a manu that needs no other files.
//
//go:embed theme
var theme embed.FS

// staticFiles are copied from the theme to the top of every site as they are.
var staticFiles = []string{"style.css", "globe.js"}

var templates = template.Must(template.New("").Funcs(template.FuncMap{
	"date":    func(t time.Time) string { return t.Format("Jan 2, 2006") },
	"iso":     func(t time.Time) string { return t.Format(time.DateOnly) },
	"rfc3339": timestamp,
	"sameDay": func(a, b time.Time) bool { return a.Format(time.DateOnly) == b.Format(time.DateOnly) },
}).ParseFS(theme, "theme/*.html"))

// writeTheme copies the static theme files into outDir.
func writeTheme(outDir string) error {
	for _, name := range staticFiles {
		data, err := theme.ReadFile("theme/" + name)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(outDir, name), data); err != nil {
			return err
		}
	}
	return nil
}
