// Package richtext models Prismic rich text fields and renders them as HTML or plain text.
//
// Span offsets use UTF-16 code units (JavaScript string indices). Use IsFilled to
// check for non-empty content.
package richtext

import (
	"fmt"
	"html"
	"sort"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/mikhailkorobeynikov/prismic/field"
)

// LinkResolver resolves a Prismic link to an href string.
// It matches field.LinkResolver so the same function can be used with field.AsLink.
type LinkResolver = field.LinkResolver

// Serializer can override rendering for a single block. Return ok=false to use the default.
type Serializer func(block Block, rendered string) (out string, ok bool)

// SpanData holds optional span payload (hyperlink link fields and/or a label name).
type SpanData struct {
	field.Link
	Label string `json:"label"`
}

// Span is an inline mark within a rich text block.
// Start and End are UTF-16 code unit offsets (JavaScript string indices).
type Span struct {
	Type  string    `json:"type"`
	Start int       `json:"start"`
	End   int       `json:"end"`
	Data  *SpanData `json:"data,omitempty"`
}

// EmbedData holds oEmbed payload for embed blocks.
type EmbedData struct {
	Type         string `json:"type"`
	EmbedURL     string `json:"embed_url"`
	ProviderName string `json:"provider_name"`
	HTML         string `json:"html"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Title        string `json:"title"`
	ThumbnailURL string `json:"thumbnail_url"`
}

// Block is one rich text block.
type Block struct {
	Type       string            `json:"type"`
	Text       string            `json:"text"`
	Spans      []Span            `json:"spans"`
	Label      string            `json:"label,omitempty"`
	Direction  string            `json:"direction,omitempty"` // "rtl" when set
	URL        string            `json:"url,omitempty"`
	Alt        string            `json:"alt,omitempty"`
	Copyright  string            `json:"copyright,omitempty"`
	Dimensions *field.Dimensions `json:"dimensions,omitempty"`
	OEmbed     *EmbedData        `json:"oembed,omitempty"`
}

// RichText is a Prismic rich text field (an array of blocks).
type RichText []Block

var blockTags = map[string]string{
	"heading1":     "h1",
	"heading2":     "h2",
	"heading3":     "h3",
	"heading4":     "h4",
	"heading5":     "h5",
	"heading6":     "h6",
	"paragraph":    "p",
	"preformatted": "pre",
}

// AsText concatenates block text with spaces.
func (d RichText) AsText() string {
	parts := make([]string, 0, len(d))
	for _, b := range d {
		switch b.Type {
		case "image", "embed":
			continue
		}
		if b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, " ")
}

// AsTitle returns the first non-empty block text (trimmed), or "".
// Useful for title fields that are usually a single heading block.
func (d RichText) AsTitle() string {
	for _, b := range d {
		switch b.Type {
		case "image", "embed":
			continue
		}
		if t := strings.TrimSpace(b.Text); t != "" {
			return t
		}
	}
	return ""
}

// AsHTML renders the rich text as an HTML string.
// Only the first Serializer in serializers is used (if any).
func (d RichText) AsHTML(resolve LinkResolver, serializers ...Serializer) string {
	var ser Serializer
	if len(serializers) > 0 {
		ser = serializers[0]
	}
	if resolve == nil {
		resolve = defaultResolver
	}

	var b strings.Builder
	i := 0
	for i < len(d) {
		blk := d[i]
		switch blk.Type {
		case "list-item", "o-list-item":
			listHTML, n := renderList(d[i:], resolve)
			if ser != nil {
				if custom, ok := ser(blk, listHTML); ok {
					listHTML = custom
				}
			}
			b.WriteString(listHTML)
			i += n
			continue
		}

		rendered := renderBlock(blk, resolve)
		if ser != nil {
			if custom, ok := ser(blk, rendered); ok {
				rendered = custom
			}
		}
		b.WriteString(rendered)
		i++
	}
	return b.String()
}

func renderList(blocks []Block, resolve LinkResolver) (string, int) {
	if len(blocks) == 0 {
		return "", 0
	}
	listType := blocks[0].Type
	tag := "ul"
	if listType == "o-list-item" {
		tag = "ol"
	}

	var items []string
	n := 0
	for _, b := range blocks {
		if b.Type != listType {
			break
		}
		inner := renderSpans(b.Text, b.Spans, resolve)
		items = append(items, "<li>"+inner+"</li>")
		n++
	}
	return "<" + tag + ">" + strings.Join(items, "") + "</" + tag + ">", n
}

func renderBlock(b Block, resolve LinkResolver) string {
	switch b.Type {
	case "image":
		return renderImage(b)
	case "embed":
		return renderEmbed(b)
	}

	if b.Text == "" {
		if _, ok := blockTags[b.Type]; ok {
			return "<br/>"
		}
		return ""
	}

	inner := renderSpans(b.Text, b.Spans, resolve)
	tag, ok := blockTags[b.Type]
	if !ok {
		return ""
	}
	return fmt.Sprintf("<%s>%s</%s>", tag, inner, tag)
}

func renderImage(b Block) string {
	if b.URL == "" {
		return ""
	}
	alt := html.EscapeString(b.Alt)
	src := html.EscapeString(b.URL)
	var dims string
	if b.Dimensions != nil {
		dims = fmt.Sprintf(` width="%d" height="%d"`, b.Dimensions.Width, b.Dimensions.Height)
	}
	return fmt.Sprintf(`<img src="%s" alt="%s"%s/>`, src, alt, dims)
}

func renderEmbed(b Block) string {
	if b.OEmbed == nil {
		return ""
	}
	if b.OEmbed.HTML != "" {
		return b.OEmbed.HTML
	}
	if b.OEmbed.EmbedURL == "" {
		return ""
	}
	return fmt.Sprintf(`<div data-oembed="%s"></div>`, html.EscapeString(b.OEmbed.EmbedURL))
}

type spanRange struct {
	start int
	end   int
	span  Span
}

func renderSpans(text string, spans []Span, resolve LinkResolver) string {
	text = ensureUTF8(text)
	if len(spans) == 0 {
		return html.EscapeString(text)
	}

	units := utf16.Encode([]rune(text))
	n := len(units)

	ranges := make([]spanRange, 0, len(spans))
	for _, s := range spans {
		start, end := s.Start, s.End
		if start < 0 {
			start = 0
		}
		if end > n {
			end = n
		}
		if start >= end {
			continue
		}
		ranges = append(ranges, spanRange{start: start, end: end, span: s})
	}
	if len(ranges) == 0 {
		return html.EscapeString(text)
	}

	boundSet := map[int]struct{}{0: {}, n: {}}
	for _, r := range ranges {
		boundSet[r.start] = struct{}{}
		boundSet[r.end] = struct{}{}
	}
	bounds := make([]int, 0, len(boundSet))
	for pos := range boundSet {
		bounds = append(bounds, pos)
	}
	sort.Ints(bounds)

	var b strings.Builder
	stack := make([]spanRange, 0, len(ranges))

	for i := 0; i < len(bounds)-1; i++ {
		from, to := bounds[i], bounds[i+1]

		stack = closeAt(&b, stack, from, resolve)

		var starting []spanRange
		for _, r := range ranges {
			if r.start == from {
				starting = append(starting, r)
			}
		}
		sort.SliceStable(starting, func(i, j int) bool {
			li := starting[i].end - starting[i].start
			lj := starting[j].end - starting[j].start
			if li != lj {
				return li > lj
			}
			return starting[i].span.Type < starting[j].span.Type
		})
		for _, r := range starting {
			writeOpen(&b, r.span, resolve)
			stack = append(stack, r)
		}

		if to > from {
			b.WriteString(html.EscapeString(string(utf16.Decode(units[from:to]))))
		}
	}

	stack = closeAt(&b, stack, n, resolve)
	for len(stack) > 0 {
		writeClose(&b, stack[len(stack)-1].span)
		stack = stack[:len(stack)-1]
	}

	return b.String()
}

func closeAt(b *strings.Builder, stack []spanRange, pos int, resolve LinkResolver) []spanRange {
	for guard := 0; guard < len(stack)+1; guard++ {
		idx := -1
		for i, r := range stack {
			if r.end == pos {
				idx = i
				break
			}
		}
		if idx < 0 {
			return stack
		}

		var reopen []spanRange
		for len(stack) > idx+1 {
			top := stack[len(stack)-1]
			writeClose(b, top.span)
			stack = stack[:len(stack)-1]
			if top.end > pos {
				reopen = append(reopen, top)
			}
		}
		writeClose(b, stack[len(stack)-1].span)
		stack = stack[:len(stack)-1]

		for i := len(reopen) - 1; i >= 0; i-- {
			writeOpen(b, reopen[i].span, resolve)
			stack = append(stack, reopen[i])
		}
	}
	return stack
}

func writeOpen(b *strings.Builder, sp Span, resolve LinkResolver) {
	switch sp.Type {
	case "hyperlink":
		href := ""
		if sp.Data != nil {
			href = field.AsLink(sp.Data.Link, resolve)
		}
		href = sanitizeHref(href)
		b.WriteString(`<a href="`)
		b.WriteString(html.EscapeString(href))
		b.WriteString(`"`)
		if sp.Data != nil && sp.Data.Target == "_blank" {
			b.WriteString(` target="_blank" rel="noopener noreferrer"`)
		}
		b.WriteString(`>`)
	case "em":
		b.WriteString("<em>")
	case "strong":
		b.WriteString("<strong>")
	case "label":
		label := ""
		if sp.Data != nil {
			label = sp.Data.Label
		}
		if label != "" {
			b.WriteString(`<span class="`)
			b.WriteString(html.EscapeString(label))
			b.WriteString(`">`)
		} else {
			b.WriteString("<span>")
		}
	default:
		b.WriteString("<span>")
	}
}

func writeClose(b *strings.Builder, sp Span) {
	switch sp.Type {
	case "hyperlink":
		b.WriteString("</a>")
	case "em":
		b.WriteString("</em>")
	case "strong":
		b.WriteString("</strong>")
	default:
		b.WriteString("</span>")
	}
}

func defaultResolver(l field.Link) string {
	return l.URL
}

func sanitizeHref(href string) string {
	lower := strings.ToLower(strings.TrimSpace(href))
	if strings.HasPrefix(lower, "javascript:") {
		return ""
	}
	return href
}

func ensureUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "\uFFFD")
}
