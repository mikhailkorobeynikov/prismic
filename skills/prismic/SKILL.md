---
name: prismic
description: >-
  Integrates and queries Prismic CMS with the stdlib-only Go client
  github.com/mikhailkorobeynikov/prismic. Use when building or editing Go code
  that calls the Prismic Content API, GetByUID/GetAll, filters, Decode, field
  types, rich text AsHTML, slice zones, document links, i18n alternate
  languages, or webhook Verify/Parse.
---

# Prismic Go client

Read [reference.md](reference.md) for the full API checklist. Follow [AGENTS.md](../../AGENTS.md) for repo rules.

## 1. Install and construct

```go
import "github.com/mikhailkorobeynikov/prismic"

client, err := prismic.New("repo-name",
    prismic.WithToken(os.Getenv("PRISMIC_TOKEN")), // optional for public repos
)
```

Options: `WithHTTPClient`, `WithEndpoint` (tests), `WithUserAgent`, `WithRetry`.

## 2. Query and filters

```go
import "github.com/mikhailkorobeynikov/prismic/filter"

q := prismic.Query{}.
    WithLang("en-us").
    WithFilters(filter.AtType("page"), filter.AtUID("page", "home"))

doc, err := client.GetByUID(ctx, "page", "home", q)
// GetAll iterates all pages (pageSize defaults to 100)
for d, err := range client.GetAll(ctx, prismic.Query{Filters: []string{filter.AtType("blog_post")}}) {
    _ = d
}
```

Sugar: `AtType`, `AtID`, `AtUID`, `AtTag`. Also `At`/`Not`/`Any`/`In`/`FullText`/`Has`/`Missing`/`Similar`, number/date/geopoint (bool literals OK in `At`).

Tag helpers: `GetAllByTag`, `GetAllByEveryTag`, `GetAllBySomeTags`. UID list: `GetAllByUIDs`.

Preview/release: `WithPreviewRef` / `WithRef`, `WithRelease`. Master ref is cached; `InvalidateRef()` after publish.

## 3. Decode document data

```go
type PageData struct {
    Title   richtext.RichText `json:"title"`
    Body    richtext.RichText `json:"body"`
    Hero    field.Image       `json:"hero"`
    Related field.Link        `json:"related"`
    Slices  *slices.SliceZone `json:"slices"` // set registry first
}

data, err := prismic.Decode[PageData](doc)
// untyped: prismic.AsMap(doc)
// fetch+decode: prismic.GetAllByType[PageData](ctx, client, "page")
```

Wire slices before unmarshal:

```go
reg := slices.NewRegistry()
reg.Register("hero", "default", func() any { return &HeroPrimary{} })
zone := slices.NewZone(reg)
// put zone on struct or Unmarshal into zone; builders must return non-nil pointers
```

## 4. Render helpers

- Rich text: `rich.AsHTML(resolver)`, `AsText()`, `AsTitle()`; `richtext.IsFilled`
- Links: `field.AsLink(link, resolver)`, `AsLinkAttrs`; `prismic.AsDocumentLink`, `DocumentToLink`
- Images: `img.Src(params)`, `WidthSrcSet`
- Filled checks: `field.IsFilled*` (Number/Boolean always true once decoded; GeoPoint uses `Present`)
- i18n: `doc.AlternateLanguage("fr-fr")`, `doc.AsAlternateLink("fr-fr", resolver)`

Media/Web links use `url` only — never pass them through a document link resolver.

## 5. Errors and production

| Error | Meaning |
|-------|---------|
| `ErrNotFound` | Search OK, zero results (`GetFirst` / `GetByUID`) |
| `ErrNilDocument` | `Decode`/`AsMap` on nil `*Document` |
| `ErrRefExpired` | Via `errors.Is` on `*APIError` (410 / bad ref) |
| `*APIError` | Non-2xx; `URL` has redacted `access_token` |

- Pin `Ref` for long exports; do not set both `fetchLinks` and `graphQuery`
- Webhooks: `webhook.Verify(body, secret)` then `Parse`; do not log `Payload.Secret`
- No write/Migration/Custom Types APIs in this module
