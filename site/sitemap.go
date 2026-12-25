package site

import (
	"encoding/xml"
	"time"
)

type urlSet struct {
	XMLName xml.Name     `xml:"urlset"`
	XMLNS   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// writeSitemap writes a sitemap of the homepage, every post and every tag
// page, for search engines. Drafts are never included.
func writeSitemap(path string, cfg Config, posts []Post) error {
	set := urlSet{XMLNS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	set.URLs = append(set.URLs, sitemapURL{Loc: cfg.address("")})
	seen := map[string]bool{}
	var tags []string
	for _, p := range posts {
		if p.Draft() {
			continue
		}
		set.URLs = append(set.URLs, sitemapURL{Loc: postAddress(cfg, p), LastMod: p.Updated.Format(time.DateOnly)})
		for _, tag := range p.Doc.Details.Tags {
			if !seen[tag] {
				seen[tag] = true
				tags = append(tags, tag)
			}
		}
	}
	for _, tag := range tags {
		set.URLs = append(set.URLs, sitemapURL{Loc: cfg.address(tagsDir + "/" + tag + "/")})
	}
	data, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append([]byte(xml.Header), append(data, '\n')...))
}
