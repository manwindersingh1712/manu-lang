package site

import (
	"testing"
)

func TestParseConfig(t *testing.T) {
	cfg, err := parseConfig("site.manu", siteManu+":: repo https://github.com/me/posts\n")
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Title: "Notes", URL: "https://example.com/blog", Description: "Things I learned.",
		Repo: "https://github.com/me/posts", Branch: "main"}
	if cfg != want {
		t.Errorf("parseConfig = %+v, want %+v", cfg, want)
	}
}

func TestParseConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"empty", "", "site.manu:1: site.manu needs a title\nsite.manu:1: site.manu needs a url, for links in the feed"},
		{"unknown key", siteManu + ":: colour red", `site.manu:4: unknown site detail "colour" (known: title, author, url, description, repo, branch)`},
		{"not a detail", siteManu + "hello", "site.manu:4: site.manu holds only :: key value lines"},
		{"bad url", ":: title T\n:: url example.com", "site.manu:2: url must be a full address such as https://example.com/blog"},
		{"repeated", siteManu + ":: title Again", "site.manu:4: title is set twice"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseConfig("site.manu", tc.src)
			if err == nil || err.Error() != tc.want {
				t.Errorf("parseConfig error =\n%v\nwant\n%s", err, tc.want)
			}
		})
	}
}
