// Package field provides JSON types and helpers for Prismic field values
// (links, images, content relationships, scalars) plus IsFilled and AsLink.
package field

// Link is a Prismic link field (link_type Document, Media, Web, or Any).
// Type is the linked document's custom type when link_type is Document.
// LinkType is the Prismic link_type discriminator.
type Link struct {
	Text     string `json:"text"`
	Type     string `json:"type"`      // document type when linking to a document
	ID       string `json:"id"`
	LinkType string `json:"link_type"` // "Document", "Media", "Web", or "Any"
	Target   string `json:"target"`
	Key      string `json:"key"`
	UID      string `json:"uid"`
	URL      string `json:"url"`
	Slug     string `json:"slug"`
	Tags     []string `json:"tags"`
	Lang     string `json:"lang"`
	IsBroken bool   `json:"isBroken"`
}

// Link type constants matching the Content API.
const (
	LinkTypeDocument = "Document"
	LinkTypeMedia    = "Media"
	LinkTypeWeb      = "Web"
	LinkTypeAny      = "Any"
)

// IsDocument reports whether the link points to a Prismic document.
func (l Link) IsDocument() bool {
	return l.LinkType == LinkTypeDocument
}

// IsMedia reports whether the link points to a media asset.
func (l Link) IsMedia() bool {
	return l.LinkType == LinkTypeMedia
}

// IsWeb reports whether the link is an external web URL.
func (l Link) IsWeb() bool {
	return l.LinkType == LinkTypeWeb
}
