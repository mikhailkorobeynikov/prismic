package field

import (
	"net/url"
	"strconv"
	"strings"
)

// DefaultSrcSetWidths are common responsive widths used for imgix srcset generation.
var DefaultSrcSetWidths = []int{640, 750, 828, 1080, 1200, 1920, 2048, 3840}

// SrcSet is an <img> src / srcset pair.
type SrcSet struct {
	Src    string
	SrcSet string
}

// WidthSrcSet builds a width-based srcset for an image field.
// If useThumbnails is true and the image has responsive views, those view widths are used;
// otherwise widths (or DefaultSrcSetWidths) are requested via the imgix w= parameter.
func (img Image) WidthSrcSet(widths []int, useThumbnails bool, params url.Values) (SrcSet, bool) {
	if !img.HasURL() {
		return SrcSet{}, false
	}
	if params == nil {
		params = url.Values{}
	}

	src := img.URLWithParams(params)

	if useThumbnails && len(img.Views) > 0 {
		var b strings.Builder
		if img.Dimensions.Width > 0 {
			b.WriteString(src)
			b.WriteByte(' ')
			b.WriteString(strconv.Itoa(img.Dimensions.Width))
			b.WriteByte('w')
		}
		for _, v := range img.Views {
			if !v.HasURL() {
				continue
			}
			w := v.Dimensions.Width
			if w <= 0 {
				continue
			}
			if b.Len() > 0 {
				b.WriteString(", ")
			}
			b.WriteString(v.URLWithParams(params))
			b.WriteByte(' ')
			b.WriteString(strconv.Itoa(w))
			b.WriteByte('w')
		}
		if b.Len() == 0 {
			return SrcSet{Src: src, SrcSet: src}, true
		}
		return SrcSet{Src: src, SrcSet: b.String()}, true
	}

	if len(widths) == 0 {
		widths = DefaultSrcSetWidths
	}

	base, err := url.Parse(img.URL)
	if err != nil {
		return SrcSet{Src: src, SrcSet: src}, true
	}
	baseQuery := base.Query()
	for k, vs := range params {
		for _, val := range vs {
			baseQuery.Set(k, val)
		}
	}

	var b strings.Builder
	for _, w := range widths {
		if w <= 0 {
			continue
		}
		q := cloneValues(baseQuery)
		q.Set("w", strconv.Itoa(w))
		u := *base
		u.RawQuery = q.Encode()
		if b.Len() > 0 {
			b.WriteString(", ")
		}
		b.WriteString(u.String())
		b.WriteByte(' ')
		b.WriteString(strconv.Itoa(w))
		b.WriteByte('w')
	}
	return SrcSet{Src: src, SrcSet: b.String()}, true
}

func cloneValues(v url.Values) url.Values {
	out := make(url.Values, len(v))
	for k, vs := range v {
		out[k] = append([]string{}, vs...)
	}
	return out
}
