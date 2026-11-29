# AGENTS.md — Prismic Go client

Guidance for coding agents working in this repository or integrating the module into another Go project.

## Module

- Path: `github.com/mikhailkorobeynikov/prismic`
- Go **1.23+**, **stdlib only** — do not add third-party dependencies
- Human docs: [README.md](README.md) · Agent skill: [skills/prismic/SKILL.md](skills/prismic/SKILL.md) · Discovery: [llms.txt](llms.txt)

## Package map

| Package          | Role                                                                                     |
| ---------------- | ---------------------------------------------------------------------------------------- |
| `prismic` (root) | `Client`, `Query`, getters, `Document`, `Decode` / `AsMap`, document link + i18n helpers |
| `filter`         | Content API `q` predicate builders                                                       |
| `field`          | Field JSON types, `IsFilled*`, `AsLink`, images/srcset                                   |
| `richtext`       | Rich text / title fields, `AsHTML` / `AsText` / `AsTitle`                                |
| `slices`         | Instance `Registry` + `SliceZone` decode                                                 |
| `webhook`        | Payload parse + secret verify                                                            |

## Preferred patterns

```go
client, err := prismic.New(repo, prismic.WithToken(token))

doc, err := client.GetByUID(ctx, "page", "home", prismic.Query{}.WithLang("en-us"))

for d, err := range client.GetAll(ctx, prismic.Query{
    Filters: []string{filter.AtType("page")},
}) { /* ... */ }

data, err := prismic.Decode[PageData](doc)
// or: prismic.GetAllByType[PageData](ctx, client, "page")
```

- Build filters with `filter.AtType` / `AtUID` / `AtID` / `AtTag` (or full `At`/`In`/date helpers)
- Struct fields: use `field.Link`, `field.Image`, `richtext.RichText`, `field.Date` / `Timestamp`, etc.
- Slices: `Register` (non-nil pointer builders) **before** `json.Unmarshal` into `slices.NewZone(reg)`
- Links: `field.AsLink` / `prismic.AsDocumentLink`; i18n: `doc.AsAlternateLink(lang, resolver)`

## Footguns

- Long `GetAll`: pin `Query.Ref` (or a release); master ref is **cached** — call `InvalidateRef` after publish if needed
- `fetchLinks` and `graphQuery` are mutually exclusive (client rejects both)
- `ErrNotFound` = empty successful search; HTTP failures are `*APIError` (`errors.As`); ref issues → `errors.Is(..., ErrRefExpired)`
- Value-typed `field.Number` / `Boolean` cannot express JSON `null` — use pointers when absence matters
- Media/Web links: use `url` only; do **not** run the document link resolver on them
- `GetAll` defaults `pageSize` to 100; `Get` defaults to 20
- Do not invent Migration / Custom Types / Asset **write** APIs — out of scope
- Do not edit or add/remove planning docs under `docs/` unless the user asks

## Tests / CI

`go test -race ./...`, `go vet ./...`, staticcheck (see `.github/workflows/ci.yml`).
