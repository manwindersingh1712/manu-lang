package manu

import "encoding/json"

// Blocks and inlines are stored behind interfaces, so on their own they would
// turn into JSON without saying what kind they are. Each one adds a "type"
// field, which is what a program reading `manu ast` switches on.

func (b Paragraph) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type    string   `json:"type"`
		Content []Inline `json:"content"`
	}{"paragraph", b.Content})
}

func (b Heading) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type  string `json:"type"`
		Level int    `json:"level"`
		Text  string `json:"text"`
		ID    string `json:"id"`
	}{"heading", b.Level, b.Text, b.ID})
}

func (Divider) MarshalJSON() ([]byte, error) {
	return []byte(`{"type":"divider"}`), nil
}

func (b List) MarshalJSON() ([]byte, error) {
	items := make([][]Inline, len(b.Items))
	for i, item := range b.Items {
		items[i] = item.Content
	}
	return json.Marshal(struct {
		Type    string     `json:"type"`
		Ordered bool       `json:"ordered"`
		Items   [][]Inline `json:"items"`
	}{"list", b.Ordered, items})
}

func (b Quote) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type   string  `json:"type"`
		Blocks []Block `json:"blocks"`
	}{"quote", b.Blocks})
}

func (b CodeBlock) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type string `json:"type"`
		Lang string `json:"lang,omitempty"`
		Code string `json:"code"`
	}{"code", b.Lang, b.Code})
}

func (b NamedBlock) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type   string  `json:"type"`
		Kind   string  `json:"kind"`
		Date   string  `json:"date,omitempty"`
		Blocks []Block `json:"blocks"`
	}{"named", b.Kind, b.Date, b.Blocks})
}

func (b Figure) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type    string `json:"type"`
		Caption string `json:"caption"`
		Src     string `json:"src"`
	}{"figure", b.Caption, b.Src})
}

func (n Text) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}{"text", n.Text})
}

func (n Code) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}{"code", n.Text})
}

func (n Strong) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type    string   `json:"type"`
		Content []Inline `json:"content"`
	}{"strong", n.Content})
}

func (n Emphasis) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type    string   `json:"type"`
		Content []Inline `json:"content"`
	}{"emphasis", n.Content})
}

func (n Link) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type    string   `json:"type"`
		URL     string   `json:"url"`
		Content []Inline `json:"content"`
	}{"link", n.URL, n.Content})
}
