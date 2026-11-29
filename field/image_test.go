package field

import (
	"encoding/json"
	"net/url"
	"testing"
)

func TestImageViewsUnmarshal(t *testing.T) {
	raw := `{
		"url": "https://images.example/main.jpg",
		"alt": "Main",
		"copyright": null,
		"dimensions": {"width": 100, "height": 80},
		"edit": {"x": 0, "y": 0, "zoom": 1, "background": "#fff"},
		"desktop": {
			"url": "https://images.example/desktop.jpg",
			"dimensions": {"width": 800, "height": 600},
			"alt": "Desktop",
			"edit": {"x": 0, "y": 0, "zoom": 1, "background": "#000"}
		},
		"mobile": {
			"url": "https://images.example/mobile.jpg",
			"dimensions": {"width": 400, "height": 300}
		}
	}`
	var img Image
	if err := json.Unmarshal([]byte(raw), &img); err != nil {
		t.Fatal(err)
	}
	if img.URL != "https://images.example/main.jpg" {
		t.Fatalf("main url: %s", img.URL)
	}
	if img.Alt == nil || *img.Alt != "Main" {
		t.Fatalf("alt: %#v", img.Alt)
	}
	desktop, ok := img.View("desktop")
	if !ok || desktop.URL != "https://images.example/desktop.jpg" {
		t.Fatalf("desktop: %#v ok=%v", desktop, ok)
	}
	mobile, ok := img.View("mobile")
	if !ok || mobile.Dimensions.Width != 400 {
		t.Fatalf("mobile: %#v", mobile)
	}
	if _, ok := img.View("missing"); ok {
		t.Fatal("expected missing view")
	}
}

func TestImageURLWithParams(t *testing.T) {
	img := Image{ImageView: ImageView{URL: "https://images.example/a.jpg?auto=format"}}
	got := img.URLWithParams(url.Values{"w": {"200"}})
	if got != "https://images.example/a.jpg?auto=format&w=200" && got != "https://images.example/a.jpg?w=200&auto=format" {
		// order may vary
		u, err := url.Parse(got)
		if err != nil {
			t.Fatal(err)
		}
		if u.Query().Get("w") != "200" || u.Query().Get("auto") != "format" {
			t.Fatalf("got %s", got)
		}
	}
}

func TestImageMarshalRoundTrip(t *testing.T) {
	alt := "A"
	img := Image{
		ImageView: ImageView{URL: "https://x/m.jpg", Alt: &alt, Dimensions: Dimensions{Width: 1, Height: 2}},
		Views: map[string]ImageView{
			"thumb": {URL: "https://x/t.jpg", Dimensions: Dimensions{Width: 10, Height: 10}},
		},
	}
	b, err := json.Marshal(img)
	if err != nil {
		t.Fatal(err)
	}
	var out Image
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	if out.URL != img.URL {
		t.Fatalf("url %s", out.URL)
	}
	if v, ok := out.View("thumb"); !ok || v.URL != "https://x/t.jpg" {
		t.Fatalf("thumb %#v", v)
	}
}
