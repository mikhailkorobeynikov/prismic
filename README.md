# Prismic

Typed, zero-dependency Go client for the [Prismic Content API](https://prismic.io/docs/content-api) v2.

## Install

```bash
go get github.com/mikhailkorobeynikov/prismic
```

Requires Go 1.23+.

**For agents:** see [AGENTS.md](AGENTS.md), [llms.txt](llms.txt), and [skills/prismic](skills/prismic/SKILL.md).

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/mikhailkorobeynikov/prismic"
	"github.com/mikhailkorobeynikov/prismic/filter"
)

func main() {
	client, err := prismic.New("your-repo", prismic.WithToken("optional-access-token"))
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	doc, err := client.GetByUID(ctx, "page", "home", prismic.Query{}.WithLang("en-us"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(doc.UID, doc.Type)

	for d, err := range client.GetAll(ctx, prismic.Query{
		Filters: []string{filter.AtType("page")},
	}) {
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(d.ID)
	}
}
```

## Client API

| Method                                                  | Purpose                                                      |
| ------------------------------------------------------- | ------------------------------------------------------------ |
| `Get`                                                   | One search page                                              |
| `GetAll`                                                | Iterator over all matching docs (`pageSize` defaults to 100) |
| `GetFirst`                                              | First match or `ErrNotFound`                                 |
| `GetByUID` / `GetByID` / `GetByIDs`                     | Lookup helpers                                               |
| `GetSingle` / `GetByTypeFirst` / `GetAllByType`         | By custom type                                               |
| `GetAllByTag` / `GetAllByEveryTag` / `GetAllBySomeTags` | By tags                                                      |
| `GetAllByUIDs`                                          | By type + UID list                                           |
| `Repository`                                            | API root (refs, languages, types)                            |
| `GetRefs` / `GetMasterRef` / `GetRefByLabel`            | Repo refs                                                    |
| `GetReleases` / `GetReleaseByID` / `GetReleaseByLabel`  | Non-master refs                                              |
| `GetTags`                                               | Repository tags                                              |
| `InvalidateRef`                                         | Clear cached master ref                                      |

**Query builders:** `WithFilters`, `WithOrderings`, `WithLang`, `WithPage`, `WithPageSize`, `WithFetchLinks`, `WithGraphQuery`, `WithRoutes`, `WithBrokenRoute`, `WithRef` / `WithPreviewRef`, `WithRelease`, `WithAfter`, `WithIntegrationFieldsRef`.

**Options:** `WithToken`, `WithHTTPClient`, `WithEndpoint`, `WithUserAgent`, `WithRetry`.

**Errors:** `ErrNotFound` (empty search result), `ErrNilDocument`, `ErrRefExpired` (via `errors.Is` on `*APIError`), `*APIError` (HTTP failures; `URL` never includes a raw access token).

## Typed decode

```go
type PageData struct {
	Title string `json:"title"`
}

data, err := prismic.Decode[PageData](doc)
```

Untyped: `prismic.AsMap(doc)`. Fetch + decode: `prismic.GetAllByType[T](ctx, client, "page")` (package-level). Prefer `Client.GetAllByType` when you only need `*Document`.

## Filters

`filter` package: `At`, `Not`, `Any`, `In`, `FullText`, `Has`, `Missing`, `Similar`, number/date/geopoint helpers, plus `AtType`, `AtID`, `AtUID`, `AtTag`. Booleans are supported in `At`/`Not`/`Any`.

## Slices

```go
import (
	"encoding/json"

	"github.com/mikhailkorobeynikov/prismic/slices"
)

reg := slices.NewRegistry()
reg.Register("hero", "default", func() any { return &HeroPrimary{} })
// reg.RegisterWithItems("list", "default", primaryCtor, itemCtor)

zone := slices.NewZone(reg)
_ = json.Unmarshal(rawSliceZone, zone)
_ = zone.Slices[0].Primary
```

Unknown slices error by default; `slices.WithSkipUnknown()` skips them silently. Register before unmarshalling; builders must return non-nil pointers.

## Rich text and field helpers

```go
import (
	"github.com/mikhailkorobeynikov/prismic"
	"github.com/mikhailkorobeynikov/prismic/field"
	"github.com/mikhailkorobeynikov/prismic/richtext"
)

var rich richtext.RichText
html := rich.AsHTML(func(l field.Link) string { return l.URL })
title := rich.AsTitle()

if field.IsFilledLink(link) {
	href := field.AsLink(link, resolver)
	attrs := field.AsLinkAttrs(link, resolver)
}

src := img.Src(nil) // field.Image
if ss, ok := img.WidthSrcSet(nil, false, nil); ok {
	_ = ss.SrcSet
}

href := prismic.AsDocumentLink(doc, resolver)
_ = prismic.DocumentToLink(doc)
fr := doc.AsAlternateLink("fr-fr", resolver)
```

Offsets follow Prismic’s UTF-16 indexing. Lists, images, embeds, labels, nested spans, and `javascript:` rejection are handled.

## Webhooks

```go
if webhook.Verify(body, secret) {
	payload, _ := webhook.Parse(body)
	_ = payload.MasterRef
}
```

## Previews and releases

```go
q := prismic.Query{}.WithPreviewRef(previewRef)
// or
q = prismic.Query{}.WithRelease("Launch")
```

If neither `Ref` nor `Release` is set, the client resolves and **caches** the master ref. Call `InvalidateRef` after a publish if you need a fresh ref immediately (webhooks help here).

## Production notes

- Prefer pinning `Query.Ref` (or a release) for long `GetAll` jobs so pagination stays on one snapshot.
- `GetAll` uses `pageSize=100` when unset; override with `WithPageSize` if needed.
- `fetchLinks` and `graphQuery` are mutually exclusive.
- Value-typed `Number` / `Boolean` cannot represent JSON `null`; use pointers in your structs if you need absence.
- Do not log `webhook.Payload.Secret`.

## Scope

**In:** Content API read path — repository, search, filters, getters, field types, rich text, slices, webhooks.

**Out:** Migration / Custom Types / Asset write APIs, caching proxies, preview cookies, Markdown rendering.

## License

MIT
