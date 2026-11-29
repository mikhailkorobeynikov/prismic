# Changelog

## Unreleased

## [0.1.0] — 2026-11-29

First public release: typed, stdlib-only Go client for the Prismic Content API v2.

### Added

- Client: `New`, `Get` / `GetAll` / `GetFirst`, UID/ID/type/tag getters, `GetAllByUIDs`
- `Repository` plus helpers: `GetRefs`, `GetMasterRef`, `GetRefByLabel`, `GetReleases`, `GetReleaseByID`, `GetReleaseByLabel`, `GetTags`
- Master ref cache, `InvalidateRef`, retry on expired ref; `Retry-After` on HTTP 429
- `GetAll` defaults `pageSize` to 100; dedicated Repository GET (no search params)
- Query: filters, orderings, lang, pagination, `fetchLinks` / `graphQuery`, routes, ref/release/preview, `after`, `integrationFieldsRef`
- Complete `filter` set (including `AtType` / `AtID` / `AtUID` / `AtTag` and `bool` literals)
- `Decode` / `AsMap` / `GetAllByType[T]`; field types and `IsFilled*`; `AsLink` / `AsLinkAttrs`; image `Src` / `WidthSrcSet`
- `richtext`: `AsHTML` / `AsText` / `AsTitle` / `IsFilled`
- Document helpers: `DocumentToLink`, `AsDocumentLink`, i18n `AlternateLanguage` / `AsAlternateLink`
- `slices` registry + zone decode (`RegisterWithItems`); `webhook` `Verify` / `Parse`
- Agent docs: `AGENTS.md`, `llms.txt`, `skills/prismic`
- README, examples, CI (`go vet`, staticcheck, `go test -race`)

### Fixed

- Redact `access_token` from `APIError.URL`
- `AsLink` document-only resolver; brokenRoute / filled parity with JS
- `IsFilledNumber(0)`, `IsFilledGeoPoint`, embed / richtext filled JS parity
- Empty ID/tag/UID list helpers skip empty `in()`; 64 MiB response body cap
- Mutual exclusion of `fetchLinks` and `graphQuery`
- Tighter `ErrRefExpired` (HTTP 410); `Decode(nil)` → `ErrNilDocument`

### Changed

- Terminology aligned with Prismic (`RichText`, `Primary`, `IsMasterRef`, `Languages`)
- Faster Image/Embed decode; WidthSrcSet and `AsHTML` alloc improvements
- `DocumentToLink` copies tags; `AsLinkAttrs` uses `noopener noreferrer` for `_blank`
