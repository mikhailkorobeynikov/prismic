package field

import "strings"

// LinkAttrs holds HTML attributes for an <a> element, mirroring asLinkAttrs.
type LinkAttrs struct {
	Href   string
	Target string
	Rel    string
}

// AsLinkAttrs resolves a link field to href/target/rel attributes.
// Empty links yield a zero LinkAttrs.
// External hrefs get Rel "noreferrer"; target _blank also gets "noopener noreferrer".
func AsLinkAttrs(l Link, resolver LinkResolver) LinkAttrs {
	href := AsLink(l, resolver)
	if href == "" {
		return LinkAttrs{}
	}
	attrs := LinkAttrs{
		Href:   href,
		Target: l.Target,
	}
	switch {
	case l.Target == "_blank":
		attrs.Rel = "noopener noreferrer"
	case isExternalHref(href):
		attrs.Rel = "noreferrer"
	}
	return attrs
}

// AsLinkAttrsFromRelationship resolves a content relationship to link attributes.
func AsLinkAttrsFromRelationship[T any](cr ContentRelationship[T], resolver LinkResolver) LinkAttrs {
	return AsLinkAttrs(cr.Link, resolver)
}

func isExternalHref(href string) bool {
	i := strings.Index(href, "://")
	return i > 0
}
