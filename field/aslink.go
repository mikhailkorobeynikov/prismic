package field

// LinkResolver resolves a document link to a URL when the API did not provide one
// (for example when routes were not configured).
type LinkResolver func(link Link) string

// AsLink returns a URL for a link field, or "" if empty.
// Prefers the API url when present (including brokenRoute URLs when isBroken is true).
// The resolver is only used for document links when url is empty; Media and Web use url only.
func AsLink(l Link, resolver LinkResolver) string {
	if l.LinkType == LinkTypeAny {
		return ""
	}
	if l.URL != "" {
		return l.URL
	}
	switch l.LinkType {
	case LinkTypeMedia, LinkTypeWeb:
		return ""
	case LinkTypeDocument, "":
		if l.ID == "" {
			return ""
		}
		if resolver != nil {
			if u := resolver(l); u != "" {
				return u
			}
		}
	}
	return ""
}

// AsLinkFromRelationship returns a URL for a content relationship field.
func AsLinkFromRelationship[T any](cr ContentRelationship[T], resolver LinkResolver) string {
	return AsLink(cr.Link, resolver)
}
