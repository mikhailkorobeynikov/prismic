package slices

import (
	"encoding/json"
	"testing"
)

type primary struct {
	Title string `json:"title"`
}

type item struct {
	N int `json:"n"`
}

func TestSliceZoneDecode(t *testing.T) {
	reg := NewRegistry()
	reg.Register("content", "default", func() any { return &primary{} })

	raw := []byte(`[
		{"slice_type":"content","variation":"default","id":"1","primary":{"title":"Hi"},"items":[{"n":1}]},
		{"slice_type":"unknown","variation":"default","id":"2","primary":{},"items":[]}
	]`)

	z := NewZone(reg)
	if err := json.Unmarshal(raw, z); err == nil {
		t.Fatal("expected error for unknown slice")
	}

	regSkip := NewRegistry(WithSkipUnknown())
	regSkip.RegisterWithItems("content", "default",
		func() any { return &primary{} },
		func() any { return &item{} },
	)
	z2 := NewZone(regSkip)
	if err := json.Unmarshal(raw, z2); err != nil {
		t.Fatal(err)
	}
	if len(z2.Slices) != 1 {
		t.Fatalf("len=%d", len(z2.Slices))
	}
	p, ok := z2.Slices[0].Primary.(*primary)
	if !ok || p.Title != "Hi" {
		t.Fatalf("primary: %#v", z2.Slices[0].Primary)
	}
	if string(z2.Slices[0].RawItems) != `[{"n":1}]` {
		t.Fatalf("raw items: %s", z2.Slices[0].RawItems)
	}
	items, ok := z2.Slices[0].Items.([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items: %#v", z2.Slices[0].Items)
	}
	it, ok := items[0].(*item)
	if !ok || it.N != 1 {
		t.Fatalf("item: %#v", items[0])
	}
}

func TestSliceZoneNilRegistry(t *testing.T) {
	var z SliceZone
	err := z.UnmarshalJSON([]byte(`[]`))
	if err == nil {
		t.Fatal("expected error")
	}
}
