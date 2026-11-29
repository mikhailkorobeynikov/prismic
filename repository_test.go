package prismic

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRepositoryHelpers(t *testing.T) {
	release := Ref{ID: "rel-1", Ref: "ref-launch", Label: "Launch", IsMasterRef: false}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refs := []Ref{
			{ID: "master", Ref: "ref-master", Label: "Master", IsMasterRef: true},
			release,
		}
		b, _ := json.Marshal(map[string]any{
			"refs":      refs,
			"types":     map[string]string{"page": "Page"},
			"languages": []Lang{{ID: "en-us", Name: "English"}},
			"tags":      []string{"featured", "nav"},
		})
		io.Writer.Write(w, b)
	}))
	defer srv.Close()

	c, err := New("demo", WithEndpoint(srv.URL+"/api/v2"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	refs, err := c.GetRefs(ctx)
	if err != nil || len(refs) != 2 {
		t.Fatalf("GetRefs: %#v %v", refs, err)
	}

	master, err := c.GetMasterRef(ctx)
	if err != nil || master != "ref-master" {
		t.Fatalf("GetMasterRef: %q %v", master, err)
	}
	c.refMu.Lock()
	cached := c.masterRef
	c.refMu.Unlock()
	if cached != "ref-master" {
		t.Fatalf("cache not updated: %q", cached)
	}

	byLabel, err := c.GetRefByLabel(ctx, "Launch")
	if err != nil || byLabel.Ref != "ref-launch" {
		t.Fatalf("GetRefByLabel: %#v %v", byLabel, err)
	}
	if _, err := c.GetRefByLabel(ctx, ""); err == nil {
		t.Fatal("empty label")
	}
	if _, err := c.GetRefByLabel(ctx, "missing"); err == nil {
		t.Fatal("missing label")
	}

	releases, err := c.GetReleases(ctx)
	if err != nil || len(releases) != 1 || releases[0].ID != "rel-1" {
		t.Fatalf("GetReleases: %#v %v", releases, err)
	}

	byID, err := c.GetReleaseByID(ctx, "rel-1")
	if err != nil || byID.Label != "Launch" {
		t.Fatalf("GetReleaseByID: %#v %v", byID, err)
	}
	if _, err := c.GetReleaseByID(ctx, "master"); err == nil {
		t.Fatal("master id must not match GetReleaseByID")
	}
	if _, err := c.GetReleaseByID(ctx, ""); err == nil {
		t.Fatal("empty id")
	}

	byRelLabel, err := c.GetReleaseByLabel(ctx, "Launch")
	if err != nil || byRelLabel.ID != "rel-1" {
		t.Fatalf("GetReleaseByLabel: %#v %v", byRelLabel, err)
	}
	if _, err := c.GetReleaseByLabel(ctx, "Master"); err == nil {
		t.Fatal("Master must not match GetReleaseByLabel")
	}

	tags, err := c.GetTags(ctx)
	if err != nil || len(tags) != 2 || tags[0] != "featured" {
		t.Fatalf("GetTags: %#v %v", tags, err)
	}
	tags[0] = "mutated"
	tags2, _ := c.GetTags(ctx)
	if tags2[0] != "featured" {
		t.Fatal("GetTags must copy")
	}
}
