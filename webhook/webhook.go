// Package webhook provides Prismic webhook payload types and secret verification.
package webhook

import (
	"crypto/subtle"
	"encoding/json"
)

// Trigger type constants.
const (
	TypeTest   = "test-trigger"
	TypeUpdate = "api-update"
)

// Payload is a Prismic webhook body.
type Payload struct {
	Type        string               `json:"type"`
	MasterRef   string               `json:"masterRef"`
	Releases    map[string][]Release `json:"releases"`
	Masks       []string             `json:"masks"`
	Tags        map[string][]Tag     `json:"tags"`
	Experiments []string             `json:"experiments"`
	Documents   []string             `json:"documents"`
	Domain      string               `json:"domain"`
	APIURL      string               `json:"apiUrl"`
	Secret      string               `json:"secret"`
}

// Release is a release entry in a webhook payload.
type Release struct {
	ID        string   `json:"id"`
	Ref       string   `json:"ref"`
	Label     string   `json:"label"`
	Documents []string `json:"documents"`
}

// Tag is a tag entry in a webhook payload.
type Tag struct {
	ID string `json:"id"`
}

// Parse unmarshals a webhook body into Payload.
func Parse(body []byte) (*Payload, error) {
	var p Payload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Verify checks the payload secret against expected using constant-time comparison
// when the lengths match. Unequal lengths return false immediately (length is not
// secret in the Prismic body-secret scheme). An empty expected secret never matches.
// Prefer not logging Payload.Secret after Parse.
func Verify(body []byte, secret string) bool {
	if secret == "" {
		return false
	}
	p, err := Parse(body)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(p.Secret), []byte(secret)) == 1
}
