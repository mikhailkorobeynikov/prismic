package prismic

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Order is a single document field ordering.
type Order struct {
	Field string
	Desc  bool
}

// Route maps a custom type to a path pattern for the link resolver.
type Route struct {
	Type      string            `json:"type"`
	UID       string            `json:"uid,omitempty"`
	Lang      string            `json:"lang,omitempty"`
	Path      string            `json:"path"`
	Resolvers map[string]string `json:"resolvers,omitempty"`
}

// Query holds Content API search parameters.
// Use struct literals or the With* methods (which return a new Query by value).
type Query struct {
	Filters              []string
	Orderings            []Order
	Lang                 string
	Page                 int
	PageSize             int
	FetchLinks           []string
	GraphQuery           string
	Routes               []Route
	BrokenRoute          string
	Ref                  string // explicit ref; wins over Release and master
	Release              string // release label resolved via Repository
	After                string // document id cursor (with orderings)
	IntegrationFieldsRef string
}

// WithFilters appends predicate strings (from the filter package).
func (q Query) WithFilters(fs ...string) Query {
	q.Filters = append(append([]string{}, q.Filters...), fs...)
	return q
}

// WithOrderings replaces orderings.
func (q Query) WithOrderings(orders ...Order) Query {
	q.Orderings = append([]Order{}, orders...)
	return q
}

// WithLang sets the lang parameter (use "*" for all languages).
func (q Query) WithLang(lang string) Query {
	q.Lang = lang
	return q
}

// WithPage sets the page number (1-based).
func (q Query) WithPage(page int) Query {
	q.Page = page
	return q
}

// WithPageSize sets results per page (1–100).
func (q Query) WithPageSize(size int) Query {
	q.PageSize = size
	return q
}

// WithFetchLinks sets fetchLinks field paths (e.g. "author.name").
func (q Query) WithFetchLinks(links ...string) Query {
	q.FetchLinks = append(append([]string{}, q.FetchLinks...), links...)
	return q
}

// WithGraphQuery sets the graphQuery parameter.
func (q Query) WithGraphQuery(gq string) Query {
	q.GraphQuery = gq
	return q
}

// WithRoutes sets route resolver definitions.
func (q Query) WithRoutes(routes ...Route) Query {
	q.Routes = append([]Route{}, routes...)
	return q
}

// WithBrokenRoute sets the brokenRoute path.
func (q Query) WithBrokenRoute(route string) Query {
	q.BrokenRoute = route
	return q
}

// WithRef pins an explicit content ref.
func (q Query) WithRef(ref string) Query {
	q.Ref = ref
	return q
}

// WithRelease selects a release by label (resolved before the request).
func (q Query) WithRelease(label string) Query {
	q.Release = label
	return q
}

// WithPreviewRef is an alias for WithRef for preview tokens.
func (q Query) WithPreviewRef(ref string) Query {
	return q.WithRef(ref)
}

// WithAfter sets the after cursor (document id) used with orderings.
func (q Query) WithAfter(documentID string) Query {
	q.After = documentID
	return q
}

// WithIntegrationFieldsRef sets the integration fields ref.
func (q Query) WithIntegrationFieldsRef(ref string) Query {
	q.IntegrationFieldsRef = ref
	return q
}

// Values encodes the query as URL values. accessToken and ref are applied by the client.
func (q Query) Values() (url.Values, error) {
	if err := q.validate(); err != nil {
		return nil, err
	}

	v := make(url.Values)

	page := q.Page
	if page == 0 {
		page = 1
	}
	v.Set("page", strconv.Itoa(page))

	pageSize := q.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	v.Set("pageSize", strconv.Itoa(pageSize))

	if q.Lang != "" {
		v.Set("lang", q.Lang)
	}

	if q.Ref != "" {
		v.Set("ref", q.Ref)
	}

	if len(q.Orderings) > 0 {
		parts := make([]string, 0, len(q.Orderings))
		for _, o := range q.Orderings {
			if o.Field == "" {
				continue
			}
			if o.Desc {
				parts = append(parts, o.Field+" desc")
			} else {
				parts = append(parts, o.Field)
			}
		}
		v.Set("orderings", "["+strings.Join(parts, ",")+"]")
	}

	if len(q.Filters) > 0 {
		v.Set("q", "["+strings.Join(q.Filters, "")+"]")
	}

	if len(q.FetchLinks) > 0 {
		if len(q.FetchLinks) == 1 {
			v.Set("fetchLinks", q.FetchLinks[0])
		} else {
			v.Set("fetchLinks", "["+strings.Join(q.FetchLinks, ",")+"]")
		}
	}

	if q.GraphQuery != "" {
		v.Set("graphQuery", q.GraphQuery)
	}

	if len(q.Routes) > 0 {
		b, err := json.Marshal(q.Routes)
		if err != nil {
			return nil, fmt.Errorf("prismic: marshal routes: %w", err)
		}
		v.Set("routes", string(b))
	}

	if q.BrokenRoute != "" {
		v.Set("brokenRoute", q.BrokenRoute)
	}

	if q.After != "" {
		v.Set("after", q.After)
	}

	if q.IntegrationFieldsRef != "" {
		v.Set("integrationFieldsRef", q.IntegrationFieldsRef)
	}

	return v, nil
}

func (q Query) validate() error {
	// Page 0 means default (1); negative is invalid.
	if q.Page < 0 {
		return fmt.Errorf("prismic: page must be >= 0 (0 means default)")
	}
	// PageSize 0 means default (20); a set value must be 1–100.
	if q.PageSize < 0 || q.PageSize > 100 {
		return fmt.Errorf("prismic: pageSize must be 0 (default) or between 1 and 100")
	}
	if len(q.FetchLinks) > 0 && q.GraphQuery != "" {
		return fmt.Errorf("prismic: fetchLinks and graphQuery are mutually exclusive")
	}
	return nil
}

// withAccessToken returns a copy of values with the token set (client-internal).
func withAccessToken(v url.Values, token string) url.Values {
	if token == "" {
		return v
	}
	out := cloneValues(v)
	out.Set("access_token", token)
	return out
}

func cloneValues(v url.Values) url.Values {
	out := make(url.Values, len(v))
	for k, vs := range v {
		out[k] = append([]string{}, vs...)
	}
	return out
}
