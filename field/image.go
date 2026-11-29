package field

import (
	"encoding/json"
	"net/url"
	"strings"
)

// Dimensions are pixel size of an image.
type Dimensions struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Edit holds Prismic image crop/zoom metadata.
type Edit struct {
	X          int     `json:"x"`
	Y          int     `json:"y"`
	Zoom       float64 `json:"zoom"`
	Background string  `json:"background"`
}

// ImageView is a single image variant (main image or a named responsive view).
type ImageView struct {
	ID         string     `json:"id,omitempty"`
	URL        string     `json:"url"`
	Alt        *string    `json:"alt,omitempty"`
	Copyright  *string    `json:"copyright,omitempty"`
	Edit       Edit       `json:"edit"`
	Dimensions Dimensions `json:"dimensions"`
}

// URLWithParams appends imgix-style query parameters to the view URL.
func (v ImageView) URLWithParams(params url.Values) string {
	if v.URL == "" || len(params) == 0 {
		return v.URL
	}
	u, err := url.Parse(v.URL)
	if err != nil {
		return v.URL
	}
	q := u.Query()
	for k, vs := range params {
		for _, val := range vs {
			q.Set(k, val)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// HasURL reports whether the view has a non-empty URL.
func (v ImageView) HasURL() bool {
	return strings.TrimSpace(v.URL) != ""
}

// Image is a Prismic image field with optional named responsive views.
type Image struct {
	ImageView
	Views map[string]ImageView `json:"-"`
}

// View returns a named responsive view, if present.
func (img Image) View(name string) (ImageView, bool) {
	if img.Views == nil {
		return ImageView{}, false
	}
	v, ok := img.Views[name]
	return v, ok
}

// URLWithParams appends imgix-style query parameters to the main image URL.
func (img Image) URLWithParams(params url.Values) string {
	return img.ImageView.URLWithParams(params)
}

// Src returns the image URL with optional imgix params, or "" if empty.
// Mirrors @prismicio/client asImageSrc.
func (img Image) Src(params url.Values) string {
	if !IsFilledImage(img) {
		return ""
	}
	return img.URLWithParams(params)
}

// HasURL reports whether the main image has a non-empty URL.
func (img Image) HasURL() bool {
	return img.ImageView.HasURL()
}

// UnmarshalJSON decodes the main image fields and any extra object keys as Views.
func (img *Image) UnmarshalJSON(data []byte) error {
	var iv ImageView
	if err := json.Unmarshal(data, &iv); err != nil {
		return err
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	known := map[string]struct{}{
		"url": {}, "alt": {}, "copyright": {}, "edit": {}, "dimensions": {}, "id": {},
	}
	var views map[string]ImageView
	for k, v := range raw {
		if _, ok := known[k]; ok {
			continue
		}
		var view ImageView
		if err := json.Unmarshal(v, &view); err != nil {
			continue
		}
		if view.URL != "" || view.Dimensions.Width != 0 || view.Dimensions.Height != 0 {
			if views == nil {
				views = make(map[string]ImageView)
			}
			views[k] = view
		}
	}
	img.ImageView = iv
	img.Views = views
	return nil
}

// MarshalJSON encodes the main image and merges Views as sibling keys.
func (img Image) MarshalJSON() ([]byte, error) {
	raw := map[string]any{
		"id":         img.ID,
		"url":        img.URL,
		"alt":        img.Alt,
		"copyright":  img.Copyright,
		"edit":       img.Edit,
		"dimensions": img.Dimensions,
	}
	for name, view := range img.Views {
		raw[name] = view
	}
	return json.Marshal(raw)
}
