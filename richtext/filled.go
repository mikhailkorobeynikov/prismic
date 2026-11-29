package richtext

// IsFilled reports whether a rich text field is filled, mirroring @prismicio/client
// isFilled.richText: empty array is unfilled; a single block is filled when it has
// text (including whitespace), an image url, or an embed_url; multiple blocks are
// filled whenever the array is non-empty.
func IsFilled(rt RichText) bool {
	n := len(rt)
	if n == 0 {
		return false
	}
	if n != 1 {
		return true
	}
	b := rt[0]
	switch b.Type {
	case "image":
		return b.URL != ""
	case "embed":
		return b.OEmbed != nil && b.OEmbed.EmbedURL != ""
	default:
		return b.Text != ""
	}
}

// IsFilledTitle reports whether a title-like rich text field is filled.
// Same rules as IsFilled (JS title uses the richText filled check).
func IsFilledTitle(rt RichText) bool {
	return IsFilled(rt)
}
