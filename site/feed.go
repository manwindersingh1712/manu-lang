package site

import (
	"encoding/xml"
	"time"
)

type rss struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel channel  `xml:"channel"`
}

type channel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        string   `xml:"guid"`
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description,omitempty"`
	Categories  []string `xml:"category"`
}

// writeFeed writes an RSS 2.0 feed of posts. Drafts are never included, even
// when a build shows them.
func writeFeed(path string, cfg Config, posts []Post) error {
	feed := rss{Version: "2.0", Channel: channel{
		Title:       cfg.Title,
		Link:        cfg.URL + "/",
		Description: cfg.Description,
	}}
	for _, p := range posts {
		if p.Draft() {
			continue
		}
		link := cfg.URL + "/" + p.Slug + "/"
		feed.Channel.Items = append(feed.Channel.Items, rssItem{
			Title:       p.Doc.Details.Title,
			Link:        link,
			GUID:        link,
			PubDate:     p.Published.Format(time.RFC1123Z),
			Description: p.Doc.Details.Summary,
			Categories:  p.Doc.Details.TagList(),
		})
	}
	data, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append([]byte(xml.Header), append(data, '\n')...))
}
