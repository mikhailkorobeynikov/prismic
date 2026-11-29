package prismic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
)

// Ref is a Prismic content reference (master, release, or preview).
type Ref struct {
	ID          string `json:"id"`
	Ref         string `json:"ref"`
	Label       string `json:"label"`
	IsMasterRef bool   `json:"isMasterRef"`
	ScheduledAt *int64 `json:"scheduledAt,omitempty"` // unix ms for scheduled releases
}

// Lang is a repository language locale.
type Lang struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Repository is the Repository API root payload.
type Repository struct {
	Refs                 []Ref             `json:"refs"`
	Types                map[string]string `json:"types"`
	Languages            []Lang            `json:"languages"`
	Tags                 []string          `json:"tags"`
	IntegrationFieldsRef string            `json:"integrationFieldsRef"`
	License              string            `json:"license"`
	Version              string            `json:"version"`
}

// Repository fetches the API root for the configured repository.
func (c *Client) Repository(ctx context.Context) (*Repository, error) {
	return c.fetchRepository(ctx)
}

// GetRefs returns all active refs from the repository API.
func (c *Client) GetRefs(ctx context.Context) ([]Ref, error) {
	repo, err := c.Repository(ctx)
	if err != nil {
		return nil, err
	}
	return append([]Ref{}, repo.Refs...), nil
}

// GetMasterRef returns the master ref string and updates the client's cached master ref.
func (c *Client) GetMasterRef(ctx context.Context) (string, error) {
	repo, err := c.Repository(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range repo.Refs {
		if r.IsMasterRef {
			c.refMu.Lock()
			c.masterRef = r.Ref
			c.refMu.Unlock()
			return r.Ref, nil
		}
	}
	return "", fmt.Errorf("prismic: no master ref found")
}

// GetRefByLabel returns the first ref with the given label (master or release).
func (c *Client) GetRefByLabel(ctx context.Context, label string) (Ref, error) {
	if label == "" {
		return Ref{}, fmt.Errorf("prismic: label is required")
	}
	repo, err := c.Repository(ctx)
	if err != nil {
		return Ref{}, err
	}
	for _, r := range repo.Refs {
		if r.Label == label {
			return r, nil
		}
	}
	return Ref{}, fmt.Errorf("prismic: ref %q not found", label)
}

// GetReleases returns refs that are not the master ref.
func (c *Client) GetReleases(ctx context.Context) ([]Ref, error) {
	repo, err := c.Repository(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Ref, 0, len(repo.Refs))
	for _, r := range repo.Refs {
		if !r.IsMasterRef {
			out = append(out, r)
		}
	}
	return out, nil
}

// GetReleaseByID returns a non-master ref with the given id.
func (c *Client) GetReleaseByID(ctx context.Context, id string) (Ref, error) {
	if id == "" {
		return Ref{}, fmt.Errorf("prismic: id is required")
	}
	repo, err := c.Repository(ctx)
	if err != nil {
		return Ref{}, err
	}
	for _, r := range repo.Refs {
		if !r.IsMasterRef && r.ID == id {
			return r, nil
		}
	}
	return Ref{}, fmt.Errorf("prismic: release id %q not found", id)
}

// GetReleaseByLabel returns a non-master ref with the given label.
func (c *Client) GetReleaseByLabel(ctx context.Context, label string) (Ref, error) {
	if label == "" {
		return Ref{}, fmt.Errorf("prismic: label is required")
	}
	repo, err := c.Repository(ctx)
	if err != nil {
		return Ref{}, err
	}
	for _, r := range repo.Refs {
		if !r.IsMasterRef && r.Label == label {
			return r, nil
		}
	}
	return Ref{}, fmt.Errorf("prismic: release %q not found", label)
}

// GetTags returns the repository's tags (copied; never nil).
func (c *Client) GetTags(ctx context.Context) ([]string, error) {
	repo, err := c.Repository(ctx)
	if err != nil {
		return nil, err
	}
	if len(repo.Tags) == 0 {
		return []string{}, nil
	}
	return append([]string{}, repo.Tags...), nil
}

// fetchRepository GETs the API root with only access_token (no search params).
func (c *Client) fetchRepository(ctx context.Context) (*Repository, error) {
	u, err := joinAPI(c.endpoint, "")
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		q := url.Values{}
		q.Set("access_token", c.token)
		u.RawQuery = q.Encode()
	}

	body, status, _, err := c.doOnce(ctx, u.String())
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, parseAPIError(status, u.String(), body)
	}

	var repo Repository
	if err := json.Unmarshal(body, &repo); err != nil {
		return nil, fmt.Errorf("prismic: decode repository: %w", err)
	}
	return &repo, nil
}
