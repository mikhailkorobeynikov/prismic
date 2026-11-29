package field

import "strings"

// IsFilledLink reports whether a link field has a usable value.
// A non-empty url counts even when isBroken is true (brokenRoute).
// Mirrors @prismicio/client isFilled.link (id or url present).
func IsFilledLink(l Link) bool {
	if l.LinkType == LinkTypeAny {
		return false
	}
	if strings.TrimSpace(l.URL) != "" {
		return true
	}
	switch l.LinkType {
	case LinkTypeDocument, "":
		return l.ID != ""
	case LinkTypeMedia, LinkTypeWeb:
		return false
	default:
		return l.ID != ""
	}
}

// IsFilledContentRelationship reports whether a content relationship is filled.
func IsFilledContentRelationship[T any](cr ContentRelationship[T]) bool {
	return IsFilledLink(cr.Link)
}

// IsFilledImage reports whether an image field has a URL.
func IsFilledImage(img Image) bool {
	return img.HasURL()
}

// IsFilledImageView reports whether an image view has a URL.
func IsFilledImageView(v ImageView) bool {
	return v.HasURL()
}

// IsFilledGroup reports whether a group has at least one item.
func IsFilledGroup[T any](g Group[T]) bool {
	return len(g) > 0
}

// IsFilledKeyText reports whether a key text field is non-empty.
func IsFilledKeyText(v KeyText) bool {
	return strings.TrimSpace(string(v)) != ""
}

// IsFilledSelect reports whether a select field is non-empty.
func IsFilledSelect(v Select) bool {
	return strings.TrimSpace(string(v)) != ""
}

// IsFilledEmbed reports whether an embed has an embed_url (mirrors JS isFilled.embed).
func IsFilledEmbed(e Embed) bool {
	return strings.TrimSpace(e.EmbedURL) != ""
}

// IsFilledGeoPoint reports whether a geopoint field was present in JSON.
// Empty API values unmarshal to Present=false; (0,0) is a valid filled point.
func IsFilledGeoPoint(g GeoPoint) bool {
	return g.Present
}

// IsFilledColor reports whether a color field is non-empty.
func IsFilledColor(c Color) bool {
	return strings.TrimSpace(string(c)) != ""
}

// IsFilledNumber reports whether a number field is present once decoded.
// Value-typed Number cannot distinguish JSON null from 0; empty fields should
// stay as null in JSON or use *Number. Always true for a decoded Number value,
// matching JS isFilled.number (0 is filled).
func IsFilledNumber(_ Number) bool {
	return true
}

// IsFilledBoolean reports that a boolean value is present (booleans have no empty API shape once decoded).
func IsFilledBoolean(_ Boolean) bool {
	return true
}

// IsFilledDate reports whether a date field has a value.
func IsFilledDate(d Date) bool {
	return !d.IsZero()
}

// IsFilledTimestamp reports whether a timestamp field has a value.
func IsFilledTimestamp(t Timestamp) bool {
	return !t.IsZero()
}
