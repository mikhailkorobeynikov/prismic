package slices_test

import (
	"encoding/json"
	"fmt"

	"github.com/mikhailkorobeynikov/prismic/slices"
)

func ExampleRegistry() {
	type hero struct {
		Heading string `json:"heading"`
	}

	reg := slices.NewRegistry()
	reg.Register("hero", "default", func() any { return &hero{} })

	zone := slices.NewZone(reg)
	raw := []byte(`[{"slice_type":"hero","variation":"default","id":"1","primary":{"heading":"Welcome"},"items":[]}]`)
	if err := json.Unmarshal(raw, zone); err != nil {
		panic(err)
	}
	h := zone.Slices[0].Primary.(*hero)
	fmt.Println(h.Heading)
	// Output: Welcome
}
