package prismic

import (
	"strings"
	"testing"
)

func TestQueryValuesDefaults(t *testing.T) {
	v, err := Query{}.Values()
	if err != nil {
		t.Fatal(err)
	}
	if v.Get("page") != "1" {
		t.Fatalf("page: got %q", v.Get("page"))
	}
	if v.Get("pageSize") != "20" {
		t.Fatalf("pageSize: got %q", v.Get("pageSize"))
	}
	q2 := Query{FetchLinks: []string{"a"}, GraphQuery: "{ page {..} }"}
	if _, err := q2.Values(); err == nil {
		t.Fatal("expected fetchLinks+graphQuery error")
	}
}

func TestQueryValidation(t *testing.T) {
	if _, err := (Query{Page: -1}).Values(); err == nil {
		t.Fatal("expected error for negative page")
	}
	if _, err := (Query{PageSize: 101}).Values(); err == nil {
		t.Fatal("expected error for pageSize 101")
	}
	if _, err := (Query{PageSize: -1}).Values(); err == nil {
		t.Fatal("expected error for negative pageSize")
	}
	if _, err := (Query{PageSize: 50}).Values(); err != nil {
		t.Fatal(err)
	}
}

func TestQueryOrderings(t *testing.T) {
	q := Query{}.WithOrderings(
		Order{Field: "document.first_publication_date", Desc: true},
		Order{Field: "my.page.title"},
	)
	v, err := q.Values()
	if err != nil {
		t.Fatal(err)
	}
	got := v.Get("orderings")
	want := "[document.first_publication_date desc,my.page.title]"
	if got != want {
		t.Fatalf("orderings: got %q want %q", got, want)
	}
}

func TestQueryWithFiltersFluent(t *testing.T) {
	q := Query{}.WithFilters("[at(document.type,\"page\")]").WithLang("*")
	v, err := q.Values()
	if err != nil {
		t.Fatal(err)
	}
	if v.Get("lang") != "*" {
		t.Fatalf("lang: %q", v.Get("lang"))
	}
	if !strings.Contains(v.Get("q"), "document.type") {
		t.Fatalf("q: %q", v.Get("q"))
	}
}

func TestMergeQuery(t *testing.T) {
	a := Query{Lang: "en-us", Filters: []string{"[a]"}}
	b := Query{Ref: "master-ref", Filters: []string{"[b]"}, PageSize: 50, After: "doc1", IntegrationFieldsRef: "ifr"}
	got := mergeQuery(a, b)
	if got.Lang != "en-us" {
		t.Fatalf("lang: %q", got.Lang)
	}
	if got.Ref != "master-ref" {
		t.Fatalf("ref: %q", got.Ref)
	}
	if got.PageSize != 50 {
		t.Fatalf("pageSize: %d", got.PageSize)
	}
	if len(got.Filters) != 2 || got.Filters[0] != "[a]" || got.Filters[1] != "[b]" {
		t.Fatalf("filters: %#v", got.Filters)
	}
	if got.After != "doc1" || got.IntegrationFieldsRef != "ifr" {
		t.Fatalf("after/ifr: %#v", got)
	}
}

func TestQueryAfterAndIntegrationFieldsRef(t *testing.T) {
	q := Query{}.WithAfter("VkRmhykAAFA6PoBj").WithIntegrationFieldsRef("repo~uuid")
	v, err := q.Values()
	if err != nil {
		t.Fatal(err)
	}
	if v.Get("after") != "VkRmhykAAFA6PoBj" {
		t.Fatalf("after: %q", v.Get("after"))
	}
	if v.Get("integrationFieldsRef") != "repo~uuid" {
		t.Fatalf("integrationFieldsRef: %q", v.Get("integrationFieldsRef"))
	}
}

func TestQueryRoutesExtended(t *testing.T) {
	q := Query{}.WithRoutes(Route{
		Type: "page",
		UID:  "home",
		Lang: "en-us",
		Path: "/:lang/:uid",
		Resolvers: map[string]string{"parent": "parent"},
	})
	v, err := q.Values()
	if err != nil {
		t.Fatal(err)
	}
	routes := v.Get("routes")
	if !strings.Contains(routes, `"type":"page"`) || !strings.Contains(routes, `"uid":"home"`) {
		t.Fatalf("routes: %s", routes)
	}
}
