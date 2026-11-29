package prismic

import (
	"encoding/json"
	"time"

	"github.com/mikhailkorobeynikov/prismic/field"
)

// AlternateLanguage describes a translation of a document.
type AlternateLanguage struct {
	ID   string `json:"id"`
	UID  string `json:"uid"`
	Type string `json:"type"`
	Lang string `json:"lang"`
}

// LinkedDocument is a deprecated Content API entry for pages that link to this document.
type LinkedDocument struct {
	ID   string `json:"id"`
	UID  string `json:"uid"`
	Type string `json:"type"`
	Lang string `json:"lang"`
	Tags []string `json:"tags"`
	Slug string `json:"slug"`
}

// Document is a Prismic document (page) from the Content API.
type Document struct {
	ID                   string              `json:"id"`
	UID                  string              `json:"uid"`
	URL                  string              `json:"url"`
	Type                 string              `json:"type"`
	Href                 string              `json:"href"`
	Tags                 []string            `json:"tags"`
	FirstPublicationDate field.Timestamp     `json:"first_publication_date"`
	LastPublicationDate  field.Timestamp     `json:"last_publication_date"`
	Slugs                []string            `json:"slugs"`
	LinkedDocuments      []LinkedDocument    `json:"linked_documents"`
	Lang                 string              `json:"lang"`
	AlternateLanguages   []AlternateLanguage `json:"alternate_languages"`
	Data                 json.RawMessage     `json:"data"`
}

// PublishedAt returns the first publication time.
func (d *Document) PublishedAt() time.Time {
	return d.FirstPublicationDate.Time()
}

// DocumentToLink converts a document into a link field suitable for AsLink.
// Mirrors @prismicio/client documentToLinkField.
func DocumentToLink(d *Document) field.Link {
	if d == nil {
		return field.Link{}
	}
	l := field.Link{
		LinkType: field.LinkTypeDocument,
		ID:       d.ID,
		UID:      d.UID,
		Type:     d.Type,
		Lang:     d.Lang,
		URL:      d.URL,
	}
	if len(d.Tags) > 0 {
		l.Tags = append([]string{}, d.Tags...)
	}
	if len(d.Slugs) > 0 {
		l.Slug = d.Slugs[0]
	}
	return l
}

// AsDocumentLink returns a URL for a document, preferring the API url,
// otherwise using the link resolver. Empty/nil → "".
func AsDocumentLink(d *Document, resolver field.LinkResolver) string {
	if d == nil {
		return ""
	}
	if d.URL != "" {
		return d.URL
	}
	return field.AsLink(DocumentToLink(d), resolver)
}

// AlternateLanguage returns the first alternate language entry matching lang.
func (d *Document) AlternateLanguage(lang string) (AlternateLanguage, bool) {
	if d == nil {
		return AlternateLanguage{}, false
	}
	for _, alt := range d.AlternateLanguages {
		if alt.Lang == lang {
			return alt, true
		}
	}
	return AlternateLanguage{}, false
}

// AlternateLanguageToLink converts alternate language metadata into a document link.
func AlternateLanguageToLink(alt AlternateLanguage) field.Link {
	if alt.ID == "" && alt.UID == "" {
		return field.Link{}
	}
	return field.Link{
		LinkType: field.LinkTypeDocument,
		ID:       alt.ID,
		UID:      alt.UID,
		Type:     alt.Type,
		Lang:     alt.Lang,
	}
}

// AsAlternateLink returns a URL for the document's translation in lang,
// using the link resolver. Missing language → "".
func (d *Document) AsAlternateLink(lang string, resolver field.LinkResolver) string {
	alt, ok := d.AlternateLanguage(lang)
	if !ok {
		return ""
	}
	return field.AsLink(AlternateLanguageToLink(alt), resolver)
}

// Response is the documents/search API response envelope.
type Response struct {
	Page             int         `json:"page"`
	ResultsPerPage   int         `json:"results_per_page"`
	ResultsSize      int         `json:"results_size"`
	TotalResultsSize int         `json:"total_results_size"`
	TotalPages       int         `json:"total_pages"`
	NextPage         *string     `json:"next_page"`
	PrevPage         *string     `json:"prev_page"`
	Results          []*Document `json:"results"`
	Version          string      `json:"version"`
	License          string      `json:"license"`
}

// Typed pairs a document with its decoded data payload.
type Typed[T any] struct {
	Document *Document
	Data     T
}
