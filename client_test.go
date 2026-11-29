package prismic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewValidation(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("expected error for empty repo")
	}
	if _, err := New("bad/name"); err == nil {
		t.Fatal("expected error for invalid repo")
	}
	c, err := New("demo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.endpoint, "demo.cdn.prismic.io") {
		t.Fatalf("endpoint: %s", c.endpoint)
	}
}

func repoJSON(masterRef string, releases ...Ref) string {
	refs := []Ref{{ID: "master", Ref: masterRef, Label: "Master", IsMasterRef: true}}
	refs = append(refs, releases...)
	b, _ := json.Marshal(map[string]any{
		"refs":       refs,
		"types":      map[string]string{"page": "Page"},
		"languages":  []Lang{{ID: "en-us", Name: "English"}},
		"tags":       []string{},
	})
	return string(b)
}

func searchJSON(page, totalPages int, docs ...map[string]any) string {
	results := append([]map[string]any{}, docs...)
	var next *string
	if page < totalPages {
		s := "https://example/next"
		next = &s
	}
	b, _ := json.Marshal(map[string]any{
		"page":               page,
		"results_per_page":   20,
		"results_size":       len(results),
		"total_results_size": len(results),
		"total_pages":        totalPages,
		"next_page":          next,
		"prev_page":          nil,
		"results":            results,
		"version":            "v1",
		"license":            "",
	})
	return string(b)
}

func doc(id, typ string) map[string]any {
	return map[string]any{
		"id":                     id,
		"uid":                    id,
		"url":                    "",
		"type":                   typ,
		"href":                   "",
		"tags":                   []string{},
		"first_publication_date": nil,
		"last_publication_date":  nil,
		"slugs":                  []string{},
		"linked_documents":       []string{},
		"lang":                   "en-us",
		"alternate_languages":    []any{},
		"data":                   map[string]any{},
	}
}

func TestGetAllPaginationZeroPages(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/api/v2" || r.URL.Path == "/api/v2/" {
			io.WriteString(w, repoJSON("ref-master"))
			return
		}
		io.WriteString(w, searchJSON(1, 0))
	}))
	defer srv.Close()

	c, err := New("demo", WithEndpoint(srv.URL+"/api/v2"), WithRetry(0))
	if err != nil {
		t.Fatal(err)
	}

	docs, err := collectAll(c.GetAll(context.Background(), Query{}))
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 0 {
		t.Fatalf("docs: %d", len(docs))
	}
	// repo + one search
	if hits.Load() < 2 {
		t.Fatalf("hits: %d", hits.Load())
	}
}

func TestGetAllPaginationMultiplePages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "documents/search") {
			io.WriteString(w, repoJSON("ref-master"))
			return
		}
		page := r.URL.Query().Get("page")
		switch page {
		case "1":
			io.WriteString(w, searchJSON(1, 2, doc("a", "page")))
		case "2":
			io.WriteString(w, searchJSON(2, 2, doc("b", "page")))
		default:
			t.Errorf("unexpected page %s", page)
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()

	c, err := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	if err != nil {
		t.Fatal(err)
	}
	docs, err := collectAll(c.GetAll(context.Background(), Query{}))
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 2 || docs[0].ID != "a" || docs[1].ID != "b" {
		t.Fatalf("docs: %+v", docs)
	}
}

func TestAPIErrorJSONAndHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			w.WriteHeader(400)
			io.WriteString(w, `{"type":"api_error","message":"bad query"}`)
			return
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, err := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Get(context.Background(), Query{Ref: "ref-master"})
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError, got %v", err)
	}
	if ae.StatusCode != 400 || ae.Type != "api_error" {
		t.Fatalf("%+v", ae)
	}

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(502)
		io.WriteString(w, `<html>bad gateway</html>`)
	}))
	defer srv2.Close()
	c2, _ := New("demo", WithEndpoint(srv2.URL+"/api/v2"))
	_, err = c2.Repository(context.Background())
	if !errors.As(err, &ae) || ae.StatusCode != 502 {
		t.Fatalf("want 502 APIError, got %v", err)
	}
	if !strings.Contains(ae.Message, "bad gateway") {
		t.Fatalf("message: %q", ae.Message)
	}
}

func TestRetry429(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "documents/search") {
			io.WriteString(w, repoJSON("ref-master"))
			return
		}
		if n.Add(1) == 1 {
			w.WriteHeader(429)
			io.WriteString(w, `{"type":"rate","message":"slow down"}`)
			return
		}
		io.WriteString(w, searchJSON(1, 1, doc("ok", "page")))
	}))
	defer srv.Close()

	c, err := New("demo", WithEndpoint(srv.URL+"/api/v2"), WithRetry(2))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := c.Get(context.Background(), Query{Ref: "ref-master"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("results: %d", len(resp.Results))
	}
}

func TestContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := c.Repository(ctx)
	if err == nil {
		t.Fatal("expected context error")
	}
}

func TestAPIErrorRedactsAccessToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			w.WriteHeader(400)
			io.WriteString(w, `{"message":"nope"}`)
			return
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, err := New("demo", WithEndpoint(srv.URL+"/api/v2"), WithToken("super-secret-token"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Get(context.Background(), Query{Ref: "ref-master"})
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("want APIError, got %v", err)
	}
	if strings.Contains(ae.URL, "super-secret-token") {
		t.Fatalf("token leaked in URL: %s", ae.URL)
	}
	if !strings.Contains(ae.URL, "REDACTED") {
		t.Fatalf("expected REDACTED: %s", ae.URL)
	}
}

func TestGetAllDefaultPageSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			if r.URL.Query().Get("pageSize") != "100" {
				t.Errorf("pageSize=%q want 100", r.URL.Query().Get("pageSize"))
			}
			io.WriteString(w, searchJSON(1, 1))
			return
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	_, err := collectAll(c.GetAll(context.Background(), Query{}))
	if err != nil {
		t.Fatal(err)
	}
}

func TestMasterRefCached(t *testing.T) {
	var repoHits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			io.WriteString(w, searchJSON(1, 1, doc("a", "page")))
			return
		}
		repoHits.Add(1)
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	if _, err := c.Get(context.Background(), Query{}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(context.Background(), Query{}); err != nil {
		t.Fatal(err)
	}
	if repoHits.Load() != 1 {
		t.Fatalf("repo hits: %d want 1", repoHits.Load())
	}
}

func TestTokenInQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("access_token") != "tok" {
			t.Errorf("missing token: %s", r.URL.RawQuery)
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"), WithToken("tok"))
	if _, err := c.Repository(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitRefWins(t *testing.T) {
	var sawRepo atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			if r.URL.Query().Get("ref") != "preview-ref" {
				t.Errorf("ref=%q", r.URL.Query().Get("ref"))
			}
			io.WriteString(w, searchJSON(1, 1))
			return
		}
		sawRepo.Store(true)
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	_, err := c.Get(context.Background(), Query{}.WithRef("preview-ref"))
	if err != nil {
		t.Fatal(err)
	}
	if sawRepo.Load() {
		t.Fatal("should not fetch repository when Ref is set")
	}
}

func TestReleaseByLabel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			if r.URL.Query().Get("ref") != "release-ref" {
				t.Errorf("ref=%q", r.URL.Query().Get("ref"))
			}
			io.WriteString(w, searchJSON(1, 1))
			return
		}
		io.WriteString(w, repoJSON("ref-master", Ref{
			ID: "r1", Ref: "release-ref", Label: "Launch", IsMasterRef: false,
		}))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	_, err := c.Get(context.Background(), Query{}.WithRelease("Launch"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetByUID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			q := r.URL.Query().Get("q")
			if !strings.Contains(q, "document.type") || !strings.Contains(q, "uid") {
				t.Errorf("q=%q", q)
			}
			if r.URL.Query().Get("lang") != "fr-fr" {
				t.Errorf("lang=%q", r.URL.Query().Get("lang"))
			}
			io.WriteString(w, searchJSON(1, 1, doc("home", "page")))
			return
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	d, err := c.GetByUID(context.Background(), "page", "home", Query{}.WithLang("fr-fr"))
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "home" {
		t.Fatalf("%+v", d)
	}
}

func TestGetFirstNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			io.WriteString(w, searchJSON(1, 1))
			return
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	_, err := c.GetFirst(context.Background(), Query{Ref: "ref-master"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestDecode(t *testing.T) {
	type data struct {
		Title string `json:"title"`
	}
	d := &Document{Data: json.RawMessage(`{"title":"Hello"}`)}
	got, err := Decode[data](d)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Hello" {
		t.Fatalf("%+v", got)
	}
}

func TestAsMap(t *testing.T) {
	d := &Document{Data: json.RawMessage(`{"title":"Hello","n":1}`)}
	m, err := AsMap(d)
	if err != nil {
		t.Fatal(err)
	}
	if m["title"] != "Hello" {
		t.Fatalf("%#v", m)
	}
	if _, err := AsMap(nil); err != ErrNilDocument {
		t.Fatalf("nil doc: %v", err)
	}
	empty, err := AsMap(&Document{})
	if err != nil {
		t.Fatal(err)
	}
	if empty != nil {
		t.Fatalf("empty data want nil map, got %#v", empty)
	}
}

func TestAfterQueryParam(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "documents/search") {
			if r.URL.Query().Get("after") != "doc-cursor" {
				t.Errorf("after=%q", r.URL.Query().Get("after"))
			}
			if r.URL.Query().Get("integrationFieldsRef") != "ifr-1" {
				t.Errorf("integrationFieldsRef=%q", r.URL.Query().Get("integrationFieldsRef"))
			}
			io.WriteString(w, searchJSON(1, 1))
			return
		}
		io.WriteString(w, repoJSON("ref-master"))
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	_, err := c.Get(context.Background(), Query{
		Ref:                  "ref-master",
		After:                "doc-cursor",
		IntegrationFieldsRef: "ifr-1",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryIntegrationFieldsRef(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{
			"refs":[{"id":"master","ref":"ref-master","label":"Master","isMasterRef":true,"scheduledAt":null},
			        {"id":"r2","ref":"sched","label":"Soon","isMasterRef":false,"scheduledAt":1696633200000}],
			"types":{},
			"languages":[{"id":"en-us","name":"English"}],
			"tags":[],
			"integrationFieldsRef":"demo~abc-123",
			"license":"All Rights Reserved",
			"version":"1"
		}`)
	}))
	defer srv.Close()

	c, _ := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	repo, err := c.Repository(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if repo.IntegrationFieldsRef != "demo~abc-123" {
		t.Fatalf("got %q", repo.IntegrationFieldsRef)
	}
	if repo.License != "All Rights Reserved" || repo.Version != "1" {
		t.Fatalf("license/version: %#v", repo)
	}
	if len(repo.Languages) != 1 {
		t.Fatalf("languages: %#v", repo.Languages)
	}
	if repo.Refs[1].ScheduledAt == nil || *repo.Refs[1].ScheduledAt != 1696633200000 {
		t.Fatalf("scheduledAt: %#v", repo.Refs[1].ScheduledAt)
	}
}

func TestLinkedDocumentsObjectShape(t *testing.T) {
	raw := `{
		"id":"1","uid":"home","type":"page","url":"","href":"","tags":[],
		"first_publication_date":null,"last_publication_date":null,
		"slugs":[],"lang":"en-us","alternate_languages":[],
		"linked_documents":[{"id":"a","uid":"author","type":"author","lang":"en-us","tags":["x"],"slug":"ada"}],
		"data":{}
	}`
	var d Document
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.LinkedDocuments) != 1 || d.LinkedDocuments[0].ID != "a" || d.LinkedDocuments[0].UID != "author" {
		t.Fatalf("%+v", d.LinkedDocuments)
	}
}
