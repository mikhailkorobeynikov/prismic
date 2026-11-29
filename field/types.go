package field

import "encoding/json"

// GeoPoint is a Prismic geopoint field.
// Present is true when the API sent an object (including coordinates at 0,0).
type GeoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Present   bool    `json:"-"`
}

// UnmarshalJSON sets Present when the value is a non-null object.
func (g *GeoPoint) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*g = GeoPoint{}
		return nil
	}
	type geoAlias struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	var tmp geoAlias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*g = GeoPoint{Latitude: tmp.Latitude, Longitude: tmp.Longitude, Present: true}
	return nil
}

// Embed is a Prismic embed field (oEmbed payload).
type Embed struct {
	Type         string         `json:"type"`
	EmbedURL     string         `json:"embed_url"`
	ProviderName string         `json:"provider_name"`
	ProviderURL  string         `json:"provider_url"`
	HTML         string         `json:"html"`
	Width        int            `json:"width"`
	Height       int            `json:"height"`
	ThumbnailURL string         `json:"thumbnail_url"`
	Title        string         `json:"title"`
	AuthorName   string         `json:"author_name"`
	AuthorURL    string         `json:"author_url"`
	Version      string         `json:"version"`
	Extra        map[string]any `json:"-"`
}

var embedKnown = map[string]struct{}{
	"type": {}, "embed_url": {}, "provider_name": {}, "provider_url": {},
	"html": {}, "width": {}, "height": {}, "thumbnail_url": {},
	"title": {}, "author_name": {}, "author_url": {}, "version": {},
}

// UnmarshalJSON decodes known oEmbed fields and stores the rest in Extra.
func (e *Embed) UnmarshalJSON(data []byte) error {
	type embedAlias Embed
	var tmp embedAlias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	var extra map[string]any
	for k, v := range raw {
		if _, ok := embedKnown[k]; ok {
			continue
		}
		var val any
		if err := json.Unmarshal(v, &val); err != nil {
			continue
		}
		if extra == nil {
			extra = make(map[string]any)
		}
		extra[k] = val
	}
	*e = Embed(tmp)
	e.Extra = extra
	return nil
}

// Group is a Prismic repeatable group of items of type T.
type Group[T any] []T

// Select is a Prismic select field.
type Select string

// Boolean is a Prismic boolean field.
type Boolean bool

// Color is a Prismic color field (hex string).
type Color string

// KeyText is a Prismic key text field.
type KeyText string

// Number is a Prismic number field.
type Number float64
