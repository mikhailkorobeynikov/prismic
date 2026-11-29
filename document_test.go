package prismic

import (
	"testing"

	"github.com/mikhailkorobeynikov/prismic/field"
)

func TestDocumentToLink(t *testing.T) {
	if got := DocumentToLink(nil); got.ID != "" || got.LinkType != "" {
		t.Fatalf("nil: %+v", got)
	}

	d := &Document{
		ID:    "doc1",
		UID:   "home",
		URL:   "/en/home",
		Type:  "page",
		Lang:  "en-us",
		Tags:  []string{"nav"},
		Slugs: []string{"home", "old-home"},
	}
	l := DocumentToLink(d)
	if l.LinkType != field.LinkTypeDocument || l.ID != "doc1" || l.UID != "home" ||
		l.Type != "page" || l.Lang != "en-us" || l.URL != "/en/home" || l.Slug != "home" {
		t.Fatalf("got %+v", l)
	}
	if len(l.Tags) != 1 || l.Tags[0] != "nav" {
		t.Fatalf("tags: %#v", l.Tags)
	}
}

func TestAsDocumentLink(t *testing.T) {
	if AsDocumentLink(nil, nil) != "" {
		t.Fatal("nil")
	}
	d := &Document{ID: "1", URL: "/from-api"}
	if got := AsDocumentLink(d, nil); got != "/from-api" {
		t.Fatalf("api url: %q", got)
	}
	d.URL = ""
	got := AsDocumentLink(d, func(l field.Link) string { return "/r/" + l.ID })
	if got != "/r/1" {
		t.Fatalf("resolver: %q", got)
	}
}

func TestAlternateLanguage(t *testing.T) {
	d := &Document{
		AlternateLanguages: []AlternateLanguage{
			{ID: "fr1", UID: "accueil", Type: "page", Lang: "fr-fr"},
			{ID: "de1", UID: "start", Type: "page", Lang: "de-de"},
		},
	}
	alt, ok := d.AlternateLanguage("fr-fr")
	if !ok || alt.ID != "fr1" || alt.UID != "accueil" {
		t.Fatalf("got %+v ok=%v", alt, ok)
	}
	if _, ok := d.AlternateLanguage("es-es"); ok {
		t.Fatal("missing should be false")
	}
	if _, ok := (*Document)(nil).AlternateLanguage("fr-fr"); ok {
		t.Fatal("nil doc")
	}
}

func TestAlternateLanguageToLink(t *testing.T) {
	if got := AlternateLanguageToLink(AlternateLanguage{}); got.ID != "" {
		t.Fatalf("empty: %+v", got)
	}
	l := AlternateLanguageToLink(AlternateLanguage{ID: "x", UID: "u", Type: "page", Lang: "fr-fr"})
	if l.LinkType != field.LinkTypeDocument || l.ID != "x" || l.UID != "u" ||
		l.Type != "page" || l.Lang != "fr-fr" || l.URL != "" {
		t.Fatalf("got %+v", l)
	}
}

func TestAsAlternateLink(t *testing.T) {
	d := &Document{
		AlternateLanguages: []AlternateLanguage{
			{ID: "fr1", UID: "accueil", Type: "page", Lang: "fr-fr"},
		},
	}
	got := d.AsAlternateLink("fr-fr", func(l field.Link) string {
		return "/" + l.Lang + "/" + l.UID
	})
	if got != "/fr-fr/accueil" {
		t.Fatalf("got %q", got)
	}
	if d.AsAlternateLink("es-es", nil) != "" {
		t.Fatal("missing lang")
	}
}
