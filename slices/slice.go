package slices

import (
	"encoding/json"
	"fmt"
)

// Base holds common slice metadata from the API.
type Base struct {
	ID         string `json:"id"`
	Variation  string `json:"variation"`
	Version    string `json:"version"`
	SliceType  string `json:"slice_type"`
	SliceLabel string `json:"slice_label"`
}

// Slice is one decoded slice with typed Primary (and optionally typed Items).
type Slice struct {
	Base
	Primary any
	Items   any             // []T when an item builder is registered; otherwise nil
	RawItems json.RawMessage // always preserved
}

type rawSlice struct {
	Base
	RawPrimary json.RawMessage `json:"primary"`
	RawItems   json.RawMessage `json:"items"`
}

// SliceZone is a Prismic slice zone that unmarshals via a Registry.
// Set the registry with NewZone before unmarshalling JSON into it.
type SliceZone struct {
	registry *Registry
	Slices   []Slice
}

// NewZone returns a SliceZone bound to reg.
func NewZone(reg *Registry) *SliceZone {
	return &SliceZone{registry: reg}
}

// SetRegistry sets the registry used during UnmarshalJSON.
func (z *SliceZone) SetRegistry(reg *Registry) {
	z.registry = reg
}

// UnmarshalJSON decodes a slice zone array using the bound registry.
func (z *SliceZone) UnmarshalJSON(data []byte) error {
	if z.registry == nil {
		return fmt.Errorf("slices: SliceZone has no registry; use NewZone or SetRegistry")
	}

	var raw []rawSlice
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	out := make([]Slice, 0, len(raw))
	for _, rs := range raw {
		reg, err := z.registry.lookup(rs.SliceType, rs.Variation)
		if err != nil {
			if z.registry.skipUnknown {
				continue
			}
			return err
		}

		primary := reg.primary()
		if len(rs.RawPrimary) > 0 && string(rs.RawPrimary) != "null" {
			if err := json.Unmarshal(rs.RawPrimary, primary); err != nil {
				return fmt.Errorf("slices: decode primary %s/%s: %w", rs.SliceType, rs.Variation, err)
			}
		}

		var items any
		if reg.item != nil && len(rs.RawItems) > 0 && string(rs.RawItems) != "null" {
			decoded, err := decodeItems(rs.RawItems, reg.item)
			if err != nil {
				return fmt.Errorf("slices: decode items %s/%s: %w", rs.SliceType, rs.Variation, err)
			}
			items = decoded
		}

		out = append(out, Slice{
			Base:     rs.Base,
			Primary:  primary,
			Items:    items,
			RawItems: rs.RawItems,
		})
	}
	z.Slices = out
	return nil
}

func decodeItems(raw json.RawMessage, builder ItemBuilder) ([]any, error) {
	var elems []json.RawMessage
	if err := json.Unmarshal(raw, &elems); err != nil {
		return nil, err
	}
	out := make([]any, 0, len(elems))
	for _, el := range elems {
		item := builder()
		if len(el) > 0 && string(el) != "null" {
			if err := json.Unmarshal(el, item); err != nil {
				return nil, err
			}
		}
		out = append(out, item)
	}
	return out, nil
}

// MarshalJSON encodes the zone as a JSON array of slice metadata (not a full round-trip of Primary).
func (z SliceZone) MarshalJSON() ([]byte, error) {
	return json.Marshal(z.Slices)
}
