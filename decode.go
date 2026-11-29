package prismic

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mikhailkorobeynikov/prismic/filter"
)

// Decode unmarshals the document's data JSON into T.
func Decode[T any](d *Document) (T, error) {
	var v T
	if d == nil {
		return v, ErrNilDocument
	}
	if len(d.Data) == 0 || string(d.Data) == "null" {
		return v, nil
	}
	if err := json.Unmarshal(d.Data, &v); err != nil {
		return v, err
	}
	return v, nil
}

// AsMap unmarshals the document's data JSON into map[string]any.
// It matches Decode: nil document returns ErrNilDocument; empty or null data returns a nil map.
func AsMap(d *Document) (map[string]any, error) {
	return Decode[map[string]any](d)
}

// GetAllByType fetches all documents of typ and decodes each data payload as T
// while iterating (lower peak memory than buffering then decoding).
// Prefer this over Client.GetAllByType when you need typed data.
func GetAllByType[T any](ctx context.Context, c *Client, typ string, q ...Query) ([]Typed[T], error) {
	if typ == "" {
		return nil, fmt.Errorf("prismic: type is required")
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.AtType(typ))

	var out []Typed[T]
	for doc, err := range c.GetAll(ctx, base) {
		if err != nil {
			return nil, err
		}
		data, err := Decode[T](doc)
		if err != nil {
			return nil, err
		}
		out = append(out, Typed[T]{Document: doc, Data: data})
	}
	return out, nil
}
