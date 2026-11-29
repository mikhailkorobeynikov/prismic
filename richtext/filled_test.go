package richtext

import "testing"

func TestIsFilled(t *testing.T) {
	if IsFilled(nil) {
		t.Fatal("nil")
	}
	if !IsFilled(RichText{{Type: "paragraph", Text: "  "}}) {
		t.Fatal("whitespace text is filled (JS parity)")
	}
	if !IsFilled(RichText{{Type: "paragraph", Text: "hi"}}) {
		t.Fatal("text")
	}
	if !IsFilled(RichText{{Type: "image", URL: "https://x"}}) {
		t.Fatal("image")
	}
	if !IsFilled(RichText{
		{Type: "paragraph", Text: ""},
		{Type: "paragraph", Text: ""},
	}) {
		t.Fatal("multi-block empty still filled in JS")
	}
	if IsFilled(RichText{{Type: "paragraph", Text: ""}}) {
		t.Fatal("single empty text block")
	}
}
