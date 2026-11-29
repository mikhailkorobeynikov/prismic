package richtext

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/mikhailkorobeynikov/prismic/field"
)

func TestAsHTMLEscapesPlainText(t *testing.T) {
	d := RichText{{Type: "paragraph", Text: `<script>alert(1)</script>`}}
	got := d.AsHTML(nil)
	if strings.Contains(got, "<script>") {
		t.Fatalf("unescaped: %s", got)
	}
	if !strings.Contains(got, "&lt;script&gt;") {
		t.Fatalf("got %s", got)
	}
}

func TestAsHTMLNestedSpans(t *testing.T) {
	d := RichText{{
		Type: "paragraph",
		Text: "abcdefgh",
		Spans: []Span{
			{Type: "strong", Start: 0, End: 5},
			{Type: "em", Start: 3, End: 8},
		},
	}}
	got := d.AsHTML(nil)
	// strong wraps abcde; em overlaps — must be well-formed with close/reopen
	if !strings.Contains(got, "<strong>") || !strings.Contains(got, "<em>") {
		t.Fatalf("got %s", got)
	}
	if strings.Count(got, "<strong>") != strings.Count(got, "</strong>") {
		t.Fatalf("unbalanced strong: %s", got)
	}
	if strings.Count(got, "<em>") != strings.Count(got, "</em>") {
		t.Fatalf("unbalanced em: %s", got)
	}
}

func TestAsHTMLUTF16OffsetsEmoji(t *testing.T) {
	// "hi👍bye" — thumbs up is one rune but two UTF-16 code units
	text := "hi👍bye"
	// UTF-16: h i SURROGATE SURROGATE b y e → indices 0..7
	// Span over emoji only: start=2 end=4
	d := RichText{{
		Type: "paragraph",
		Text: text,
		Spans: []Span{
			{Type: "strong", Start: 2, End: 4},
		},
	}}
	got := d.AsHTML(nil)
	want := "<p>hi<strong>👍</strong>bye</p>"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAsHTMLUTF16Cyrillic(t *testing.T) {
	text := "привет"
	// each cyrillic letter is one UTF-16 unit
	d := RichText{{
		Type: "paragraph",
		Text: text,
		Spans: []Span{
			{Type: "em", Start: 0, End: 3}, // при
		},
	}}
	got := d.AsHTML(nil)
	want := "<p><em>при</em>вет</p>"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAsHTMLSerbianLatin(t *testing.T) {
	text := "čućč"
	d := RichText{{
		Type: "paragraph",
		Text: text,
		Spans: []Span{
			{Type: "strong", Start: 0, End: 2}, // ču
		},
	}}
	got := d.AsHTML(nil)
	want := "<p><strong>ču</strong>ćč</p>"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAsHTMLLists(t *testing.T) {
	d := RichText{
		{Type: "list-item", Text: "a"},
		{Type: "list-item", Text: "b"},
		{Type: "paragraph", Text: "x"},
		{Type: "o-list-item", Text: "1"},
		{Type: "o-list-item", Text: "2"},
	}
	got := d.AsHTML(nil)
	if !strings.Contains(got, "<ul><li>a</li><li>b</li></ul>") {
		t.Fatalf("ul: %s", got)
	}
	if !strings.Contains(got, "<ol><li>1</li><li>2</li></ol>") {
		t.Fatalf("ol: %s", got)
	}
	if !strings.Contains(got, "<p>x</p>") {
		t.Fatalf("p: %s", got)
	}
}

func TestAsHTMLImageEmbedLabel(t *testing.T) {
	d := RichText{
		{
			Type: "image",
			URL:  "https://example.com/a.png",
			Alt:  `a"b`,
			Dimensions: &field.Dimensions{Width: 10, Height: 20},
		},
		{
			Type: "embed",
			OEmbed: &EmbedData{HTML: `<iframe src="https://ex"></iframe>`},
		},
		{
			Type: "paragraph",
			Text: "code",
			Spans: []Span{
				{Type: "label", Start: 0, End: 4, Data: &SpanData{Label: "codespan"}},
			},
		},
	}
	got := d.AsHTML(nil)
	if !strings.Contains(got, `src="https://example.com/a.png"`) || !strings.Contains(got, `alt="a&#34;b"`) {
		t.Fatalf("image: %s", got)
	}
	if !strings.Contains(got, `<iframe src="https://ex"></iframe>`) {
		t.Fatalf("embed: %s", got)
	}
	if !strings.Contains(got, `<span class="codespan">code</span>`) {
		t.Fatalf("label: %s", got)
	}
}

func TestAsHTMLHyperlinkSafe(t *testing.T) {
	d := RichText{{
		Type: "paragraph",
		Text: "click",
		Spans: []Span{{
			Type:  "hyperlink",
			Start: 0,
			End:   5,
			Data:  &SpanData{Link: field.Link{URL: "javascript:alert(1)", Target: "_blank"}},
		}},
	}}
	got := d.AsHTML(nil)
	if strings.Contains(got, "javascript:") {
		t.Fatalf("unsafe href: %s", got)
	}
	if !strings.Contains(got, `href=""`) {
		t.Fatalf("expected empty href: %s", got)
	}
}

func TestAsHTMLUnknownBlockSkipped(t *testing.T) {
	d := RichText{
		{Type: "mystery", Text: "nope"},
		{Type: "paragraph", Text: "ok"},
	}
	got := d.AsHTML(nil)
	if strings.Contains(got, "nope") || strings.Contains(got, "<>") {
		t.Fatalf("got %s", got)
	}
	if got != "<p>ok</p>" {
		t.Fatalf("got %q", got)
	}
}

func TestAsHTMLFromJSON(t *testing.T) {
	raw := `[
		{"type":"paragraph","text":"Hello","spans":[{"type":"strong","start":0,"end":5}]},
		{"type":"list-item","text":"one","spans":[]},
		{"type":"list-item","text":"two","spans":[]}
	]`
	var d RichText
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatal(err)
	}
	got := d.AsHTML(nil)
	want := "<p><strong>Hello</strong></p><ul><li>one</li><li>two</li></ul>"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestAsText(t *testing.T) {
	d := RichText{
		{Type: "paragraph", Text: "a"},
		{Type: "image", URL: "x"},
		{Type: "heading1", Text: "b"},
	}
	if got := d.AsText(); got != "a b" {
		t.Fatalf("%q", got)
	}
}

func TestAsTitle(t *testing.T) {
	if (RichText{}).AsTitle() != "" {
		t.Fatal("empty")
	}
	d := RichText{
		{Type: "image", URL: "x"},
		{Type: "heading1", Text: "  Hello  "},
		{Type: "paragraph", Text: "body"},
	}
	if got := d.AsTitle(); got != "Hello" {
		t.Fatalf("%q", got)
	}
}

func FuzzAsHTML(f *testing.F) {
	f.Add("hello", 0, 5, "paragraph")
	f.Add("привет👍", 0, 3, "paragraph")
	f.Add("<&>", 0, 3, "heading1")
	f.Add("", 0, 0, "list-item")

	f.Fuzz(func(t *testing.T, text string, start, end int, typ string) {
		if len(text) > 512 {
			text = text[:512]
		}
		if start < 0 {
			start = 0
		}
		if end < start {
			end = start
		}
		if end > len(text)*2+8 {
			end = len(text)*2 + 8
		}
		d := RichText{{
			Type: typ,
			Text: text,
			Spans: []Span{
				{Type: "strong", Start: start, End: end},
				{Type: "em", Start: start / 2, End: end},
				{Type: "hyperlink", Start: 0, End: end, Data: &SpanData{Link: field.Link{URL: "https://ex.am"}}},
			},
		}}
		got := d.AsHTML(nil)
		if !utf8.ValidString(got) {
			t.Fatalf("invalid utf8: %q", got)
		}
	})
}
