package field

import (
	"net/url"
	"testing"
	"time"
)

func TestIsFilledLink(t *testing.T) {
	if IsFilledLink(Link{}) {
		t.Fatal("empty")
	}
	if !IsFilledLink(Link{LinkType: LinkTypeDocument, IsBroken: true, ID: "x"}) {
		t.Fatal("broken with id still filled")
	}
	if !IsFilledLink(Link{LinkType: LinkTypeDocument, IsBroken: true, URL: "/404"}) {
		t.Fatal("brokenRoute url")
	}
	if !IsFilledLink(Link{LinkType: LinkTypeDocument, ID: "x"}) {
		t.Fatal("document")
	}
	if !IsFilledLink(Link{LinkType: LinkTypeWeb, URL: "https://x"}) {
		t.Fatal("web")
	}
}

func TestAsLink(t *testing.T) {
	if AsLink(Link{LinkType: LinkTypeWeb, URL: "https://a"}, nil) != "https://a" {
		t.Fatal("web url")
	}
	got := AsLink(Link{LinkType: LinkTypeDocument, ID: "1"}, func(l Link) string {
		return "/d/" + l.ID
	})
	if got != "/d/1" {
		t.Fatalf("got %q", got)
	}
	got = AsLink(Link{LinkType: LinkTypeDocument, ID: "1", URL: "/from-routes"}, nil)
	if got != "/from-routes" {
		t.Fatalf("got %q", got)
	}
	// Media must not use document resolver
	media := Link{LinkType: LinkTypeMedia, ID: "media1", URL: "https://cdn/x.jpg"}
	if AsLink(media, func(Link) string { return "/wrong" }) != "https://cdn/x.jpg" {
		t.Fatal("media url")
	}
	mediaNoURL := Link{LinkType: LinkTypeMedia, ID: "media1"}
	if AsLink(mediaNoURL, func(Link) string { return "/wrong" }) != "" {
		t.Fatal("media without url must not resolve")
	}
	if AsLink(Link{IsBroken: true, URL: "/404", LinkType: LinkTypeDocument}, nil) != "/404" {
		t.Fatal("brokenRoute")
	}
}

func TestAsLinkAttrs(t *testing.T) {
	if got := AsLinkAttrs(Link{}, nil); got != (LinkAttrs{}) {
		t.Fatalf("empty: %+v", got)
	}
	ext := AsLinkAttrs(Link{LinkType: LinkTypeWeb, URL: "https://example.com", Target: "_blank"}, nil)
	if ext.Href != "https://example.com" || ext.Target != "_blank" || ext.Rel != "noopener noreferrer" {
		t.Fatalf("external blank: %+v", ext)
	}
	ext2 := AsLinkAttrs(Link{LinkType: LinkTypeWeb, URL: "https://example.com"}, nil)
	if ext2.Rel != "noreferrer" {
		t.Fatalf("external: %+v", ext2)
	}
	internal := AsLinkAttrs(Link{LinkType: LinkTypeDocument, ID: "1", URL: "/page"}, nil)
	if internal.Href != "/page" || internal.Rel != "" {
		t.Fatalf("internal: %+v", internal)
	}
	cr := ContentRelationship[struct{}]{Link: Link{LinkType: LinkTypeWeb, URL: "https://x.test"}}
	if got := AsLinkAttrsFromRelationship(cr, nil); got.Href != "https://x.test" || got.Rel != "noreferrer" {
		t.Fatalf("relationship: %+v", got)
	}
}

func TestIsFilledDateTimestamp(t *testing.T) {
	if IsFilledDate(Date{}) {
		t.Fatal("empty date")
	}
	if IsFilledTimestamp(Timestamp{}) {
		t.Fatal("empty timestamp")
	}
	d := Date(time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	if !IsFilledDate(d) {
		t.Fatal("filled date")
	}
	ts := Timestamp(time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC))
	if !IsFilledTimestamp(ts) {
		t.Fatal("filled timestamp")
	}
}

func TestIsFilledNumberGeoEmbed(t *testing.T) {
	if !IsFilledNumber(0) {
		t.Fatal("zero number is filled")
	}
	if IsFilledGeoPoint(GeoPoint{}) {
		t.Fatal("absent geopoint")
	}
	if !IsFilledGeoPoint(GeoPoint{Present: true}) {
		t.Fatal("(0,0) present")
	}
	if IsFilledEmbed(Embed{HTML: "<iframe></iframe>"}) {
		t.Fatal("html-only embed not filled")
	}
	if !IsFilledEmbed(Embed{EmbedURL: "https://x"}) {
		t.Fatal("embed_url")
	}
}

func TestImageSrc(t *testing.T) {
	if (Image{}).Src(nil) != "" {
		t.Fatal("empty")
	}
	img := Image{ImageView: ImageView{URL: "https://img.example/a.jpg"}}
	if got := img.Src(nil); got != "https://img.example/a.jpg" {
		t.Fatalf("nil params: %q", got)
	}
	got := img.Src(url.Values{"w": {"200"}})
	if !contains(got, "w=200") {
		t.Fatalf("params: %q", got)
	}
}

func TestWidthSrcSet(t *testing.T) {
	img := Image{ImageView: ImageView{URL: "https://img.example/a.jpg", Dimensions: Dimensions{Width: 1000, Height: 500}}}
	ss, ok := img.WidthSrcSet([]int{400, 800}, false, nil)
	if !ok || ss.Src == "" || ss.SrcSet == "" {
		t.Fatalf("%+v ok=%v", ss, ok)
	}
	if !containsAll(ss.SrcSet, "w=400", "w=800", "400w", "800w") {
		t.Fatalf("srcset: %s", ss.SrcSet)
	}

	img.Views = map[string]ImageView{
		"mobile": {URL: "https://img.example/m.jpg", Dimensions: Dimensions{Width: 400, Height: 200}},
	}
	ss, ok = img.WidthSrcSet(nil, true, nil)
	if !ok || !containsAll(ss.SrcSet, "1000w", "400w") {
		t.Fatalf("thumbnails: %s", ss.SrcSet)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		if !contains(s, p) {
			return false
		}
	}
	return true
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
