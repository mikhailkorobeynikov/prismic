package prismic_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/mikhailkorobeynikov/prismic"
	"github.com/mikhailkorobeynikov/prismic/filter"
)

func ExampleClient_GetByUID() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v2" || r.URL.Path == "/api/v2/" {
			io.WriteString(w, `{"refs":[{"id":"master","ref":"master-ref","label":"Master","isMasterRef":true}],"types":{},"languages":[],"tags":[]}`)
			return
		}
		io.WriteString(w, `{
			"page":1,"results_per_page":1,"results_size":1,"total_results_size":1,"total_pages":1,
			"next_page":null,"prev_page":null,
			"results":[{"id":"1","uid":"home","type":"page","url":"","href":"","tags":[],"slugs":[],"lang":"en-us","data":{}}],
			"version":"","license":""
		}`)
	}))
	defer srv.Close()

	client, err := prismic.New("demo", prismic.WithEndpoint(srv.URL+"/api/v2"))
	if err != nil {
		panic(err)
	}
	doc, err := client.GetByUID(context.Background(), "page", "home",
		prismic.Query{}.WithFilters(filter.At("document.tags", []string{"nav"})))
	if err != nil {
		panic(err)
	}
	fmt.Println(doc.UID, doc.Type)
	// Output: home page
}

func ExampleDecode() {
	doc := &prismic.Document{Data: json.RawMessage(`{"title":"Hello"}`)}
	type page struct {
		Title string `json:"title"`
	}
	data, err := prismic.Decode[page](doc)
	if err != nil {
		panic(err)
	}
	fmt.Println(data.Title)
	// Output: Hello
}

func ExampleAsMap() {
	doc := &prismic.Document{Data: json.RawMessage(`{"title":"Hello"}`)}
	m, err := prismic.AsMap(doc)
	if err != nil {
		panic(err)
	}
	fmt.Println(m["title"])
	// Output: Hello
}
