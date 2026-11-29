package prismic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"

	"github.com/mikhailkorobeynikov/prismic/filter"
)

const (
	maxPages       = 10_000
	getAllPageSize = 100
)

// Get returns a single page of search results.
// On a cached-master ref expiry, the cache is cleared and the request retried once.
func (c *Client) Get(ctx context.Context, q Query) (*Response, error) {
	explicit := q.Ref != "" || q.Release != ""
	for attempt := 0; attempt < 2; attempt++ {
		ref, err := c.resolveRef(ctx, q)
		if err != nil {
			return nil, err
		}
		req := q
		req.Ref = ref

		body, err := c.makeReq(ctx, searchPath, req)
		if err != nil {
			if !explicit && attempt == 0 && errors.Is(err, ErrRefExpired) {
				c.InvalidateRef()
				continue
			}
			return nil, err
		}
		var resp Response
		if err := json.Unmarshal(body, &resp); err != nil {
			return nil, fmt.Errorf("prismic: decode search: %w", err)
		}
		return &resp, nil
	}
	return nil, ErrRefExpired
}

// GetAll yields every document matching q, paging until exhausted.
// When PageSize is unset (0), defaults to 100 (matching @prismicio/client getAll*).
func (c *Client) GetAll(ctx context.Context, q Query) iter.Seq2[*Document, error] {
	return func(yield func(*Document, error) bool) {
		if q.PageSize == 0 {
			q.PageSize = getAllPageSize
		}

		explicit := q.Ref != "" || q.Release != ""
		ref, err := c.resolveRef(ctx, q)
		if err != nil {
			yield(nil, err)
			return
		}
		q.Ref = ref

		page := q.Page
		if page <= 0 {
			page = 1
		}

		retried := false
		for i := 0; i < maxPages; i++ {
			pageQ := q.WithPage(page)
			body, err := c.makeReq(ctx, searchPath, pageQ)
			if err != nil {
				if !explicit && !retried && errors.Is(err, ErrRefExpired) {
					c.InvalidateRef()
					ref, err = c.resolveRef(ctx, Query{})
					if err != nil {
						yield(nil, err)
						return
					}
					q.Ref = ref
					retried = true
					i--
					continue
				}
				yield(nil, err)
				return
			}

			var resp Response
			if err := json.Unmarshal(body, &resp); err != nil {
				yield(nil, fmt.Errorf("prismic: decode search: %w", err))
				return
			}

			for _, doc := range resp.Results {
				if !yield(doc, nil) {
					return
				}
			}

			if resp.NextPage == nil || page >= resp.TotalPages || len(resp.Results) == 0 {
				return
			}
			page++
		}
		yield(nil, fmt.Errorf("prismic: exceeded max pages (%d)", maxPages))
	}
}

// GetByUID returns the document of the given type and UID.
func (c *Client) GetByUID(ctx context.Context, typ, uid string, q ...Query) (*Document, error) {
	if typ == "" || uid == "" {
		return nil, fmt.Errorf("prismic: type and uid are required")
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.AtType(typ), filter.AtUID(typ, uid))
	return c.GetFirst(ctx, base)
}

// GetByID returns the document with the given id.
func (c *Client) GetByID(ctx context.Context, id string, q ...Query) (*Document, error) {
	if id == "" {
		return nil, fmt.Errorf("prismic: id is required")
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.AtID(id))
	return c.GetFirst(ctx, base)
}

// GetByIDs returns documents whose ids are in the given list.
// An empty ids slice returns (nil, nil) without calling the API.
func (c *Client) GetByIDs(ctx context.Context, ids []string, q ...Query) ([]*Document, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.In("document.id", ids))
	return collectAll(c.GetAll(ctx, base))
}

// GetSingle returns the singleton document of the given type.
func (c *Client) GetSingle(ctx context.Context, typ string, q ...Query) (*Document, error) {
	return c.GetByTypeFirst(ctx, typ, q...)
}

// GetFirst returns the first document matching q, or ErrNotFound.
func (c *Client) GetFirst(ctx context.Context, q Query) (*Document, error) {
	q = q.WithPage(1).WithPageSize(1)
	resp, err := c.Get(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(resp.Results) == 0 {
		return nil, ErrNotFound
	}
	return resp.Results[0], nil
}

// GetAllByType returns all documents of the given custom type.
func (c *Client) GetAllByType(ctx context.Context, typ string, q ...Query) ([]*Document, error) {
	if typ == "" {
		return nil, fmt.Errorf("prismic: type is required")
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.AtType(typ))
	return collectAll(c.GetAll(ctx, base))
}

// GetByTypeFirst returns the first document of the given type.
func (c *Client) GetByTypeFirst(ctx context.Context, typ string, q ...Query) (*Document, error) {
	if typ == "" {
		return nil, fmt.Errorf("prismic: type is required")
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.AtType(typ))
	return c.GetFirst(ctx, base)
}

// GetAllByTag returns all documents that have the given tag.
func (c *Client) GetAllByTag(ctx context.Context, tag string, q ...Query) ([]*Document, error) {
	if tag == "" {
		return nil, fmt.Errorf("prismic: tag is required")
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.AtTag(tag))
	return collectAll(c.GetAll(ctx, base))
}

// GetAllByEveryTag returns documents that have every tag in tags (AND).
func (c *Client) GetAllByEveryTag(ctx context.Context, tags []string, q ...Query) ([]*Document, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	base := mergeQuery(q...)
	fs := make([]string, 0, len(tags))
	for _, tag := range tags {
		fs = append(fs, filter.AtTag(tag))
	}
	base = base.WithFilters(fs...)
	return collectAll(c.GetAll(ctx, base))
}

// GetAllBySomeTags returns documents that have at least one of the tags (OR via any).
func (c *Client) GetAllBySomeTags(ctx context.Context, tags []string, q ...Query) ([]*Document, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	base := mergeQuery(q...)
	base = base.WithFilters(filter.Any("document.tags", tags))
	return collectAll(c.GetAll(ctx, base))
}

// GetAllByUIDs returns documents of typ whose UIDs are in uids.
func (c *Client) GetAllByUIDs(ctx context.Context, typ string, uids []string, q ...Query) ([]*Document, error) {
	if typ == "" {
		return nil, fmt.Errorf("prismic: type is required")
	}
	if len(uids) == 0 {
		return nil, nil
	}
	base := mergeQuery(q...)
	base = base.WithFilters(
		filter.AtType(typ),
		filter.In("my."+typ+".uid", uids),
	)
	return collectAll(c.GetAll(ctx, base))
}

// mergeQuery combines optional Query values. Later queries win for scalar fields;
// Filters, Orderings, FetchLinks, and Routes are concatenated.
func mergeQuery(qs ...Query) Query {
	var out Query
	for _, q := range qs {
		if len(q.Filters) > 0 {
			out.Filters = append(out.Filters, q.Filters...)
		}
		if len(q.Orderings) > 0 {
			out.Orderings = append(out.Orderings, q.Orderings...)
		}
		if q.Lang != "" {
			out.Lang = q.Lang
		}
		if q.Page != 0 {
			out.Page = q.Page
		}
		if q.PageSize != 0 {
			out.PageSize = q.PageSize
		}
		if len(q.FetchLinks) > 0 {
			out.FetchLinks = append(out.FetchLinks, q.FetchLinks...)
		}
		if q.GraphQuery != "" {
			out.GraphQuery = q.GraphQuery
		}
		if len(q.Routes) > 0 {
			out.Routes = append(out.Routes, q.Routes...)
		}
		if q.BrokenRoute != "" {
			out.BrokenRoute = q.BrokenRoute
		}
		if q.Ref != "" {
			out.Ref = q.Ref
		}
		if q.Release != "" {
			out.Release = q.Release
		}
		if q.After != "" {
			out.After = q.After
		}
		if q.IntegrationFieldsRef != "" {
			out.IntegrationFieldsRef = q.IntegrationFieldsRef
		}
	}
	return out
}

func collectAll(seq iter.Seq2[*Document, error]) ([]*Document, error) {
	var out []*Document
	for doc, err := range seq {
		if err != nil {
			return nil, err
		}
		out = append(out, doc)
	}
	return out, nil
}
