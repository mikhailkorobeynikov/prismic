// Package slices decodes Prismic slice zones with an instance Registry
// (no global init). Map (slice_type, variation) to primary constructors, and
// optionally item constructors via RegisterWithItems.
//
// Register all types before unmarshalling. Registry is not safe for concurrent
// Register calls during UnmarshalJSON; treat it as read-only after setup.
// PrimaryBuilder and ItemBuilder must return non-nil pointers suitable for
// json.Unmarshal (e.g. func() any { return &Hero{} }).
package slices

import "fmt"

// PrimaryBuilder constructs a zero value for a slice primary payload.
// Must return a non-nil pointer.
type PrimaryBuilder func() any

// ItemBuilder constructs a zero value for one repeatable slice item.
// Must return a non-nil pointer.
type ItemBuilder func() any

type registration struct {
	primary PrimaryBuilder
	item    ItemBuilder
}

// Option configures a Registry.
type Option func(*Registry)

// WithSkipUnknown makes unknown slice types/variations skipped instead of errored.
// Skipped slices are dropped silently with no callback — prefer failing closed
// in production unless unknown slices are expected.
func WithSkipUnknown() Option {
	return func(r *Registry) {
		r.skipUnknown = true
	}
}

// Registry maps (slice_type, variation) to primary (and optional item) constructors.
// It has no global state; callers create and pass a Registry to SliceZone.
// Safe for concurrent unmarshalling after registration is complete.
type Registry struct {
	entries     map[string]map[string]registration
	skipUnknown bool
}

// NewRegistry returns an empty slice registry.
func NewRegistry(opts ...Option) *Registry {
	r := &Registry{
		entries: make(map[string]map[string]registration),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Register associates a primary constructor with a slice type and variation.
func (r *Registry) Register(sliceType, variation string, builder PrimaryBuilder) {
	r.register(sliceType, variation, registration{primary: builder})
}

// RegisterWithItems associates primary and item constructors for a slice type and variation.
func (r *Registry) RegisterWithItems(sliceType, variation string, primary PrimaryBuilder, item ItemBuilder) {
	r.register(sliceType, variation, registration{primary: primary, item: item})
}

func (r *Registry) register(sliceType, variation string, reg registration) {
	if r.entries == nil {
		r.entries = make(map[string]map[string]registration)
	}
	variations, ok := r.entries[sliceType]
	if !ok {
		variations = make(map[string]registration)
		r.entries[sliceType] = variations
	}
	variations[variation] = reg
}

func (r *Registry) lookup(sliceType, variation string) (registration, error) {
	if r == nil {
		return registration{}, fmt.Errorf("slices: nil registry")
	}
	variations, ok := r.entries[sliceType]
	if !ok {
		return registration{}, fmt.Errorf("slices: unknown slice type %q", sliceType)
	}
	reg, ok := variations[variation]
	if !ok {
		return registration{}, fmt.Errorf("slices: unknown variation %q for type %q", variation, sliceType)
	}
	if reg.primary == nil {
		return registration{}, fmt.Errorf("slices: nil primary builder for %q/%q", sliceType, variation)
	}
	return reg, nil
}
