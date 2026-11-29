package richtext_test

import (
	"fmt"

	"github.com/mikhailkorobeynikov/prismic/field"
	"github.com/mikhailkorobeynikov/prismic/richtext"
)

func ExampleRichText_AsHTML() {
	doc := richtext.RichText{
		{
			Type: "paragraph",
			Text: "Hello world",
			Spans: []richtext.Span{
				{Type: "strong", Start: 0, End: 5},
				{
					Type:  "hyperlink",
					Start: 6,
					End:   11,
					Data:  &richtext.SpanData{Link: field.Link{URL: "https://example.com"}},
				},
			},
		},
	}
	html := doc.AsHTML(func(l field.Link) string { return l.URL })
	fmt.Println(html)
	// Output: <p><strong>Hello</strong> <a href="https://example.com">world</a></p>
}
