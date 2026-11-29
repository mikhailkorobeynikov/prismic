# Prismic Go — API reference

Module: `github.com/mikhailkorobeynikov/prismic` (Go 1.23+, stdlib only).

## Client (`prismic`)

| Symbol | Notes |
|--------|-------|
| `New(repo, opts...)` | CDN endpoint `{repo}.cdn.prismic.io/api/v2` |
| `Get` | One search page |
| `GetAll` | `iter.Seq2[*Document, error]`; default `pageSize` 100 |
| `GetFirst` | Page size 1; `ErrNotFound` if empty |
| `GetByUID` / `GetByID` / `GetByIDs` | Empty IDs → no API call |
| `GetSingle` / `GetByTypeFirst` / `GetAllByType` | By custom type |
| `GetAllByTag` / `GetAllByEveryTag` / `GetAllBySomeTags` | Tags |
| `GetAllByUIDs` | Type + UID list |
| `Repository` | API root (no search page params) |
| `GetRefs` / `GetMasterRef` / `GetRefByLabel` | Refs (master updates cache) |
| `GetReleases` / `GetReleaseByID` / `GetReleaseByLabel` | Non-master refs |
| `GetTags` | Tag strings (copied) |
| `InvalidateRef` | Clear cached master ref |

**Options:** `WithToken`, `WithHTTPClient`, `WithEndpoint`, `WithUserAgent`, `WithRetry`.

## Query

`WithFilters`, `WithOrderings`, `WithLang` (`*` = all), `WithPage`, `WithPageSize` (1–100), `WithFetchLinks`, `WithGraphQuery` (exclusive with fetchLinks), `WithRoutes`, `WithBrokenRoute`, `WithRef` / `WithPreviewRef`, `WithRelease`, `WithAfter`, `WithIntegrationFieldsRef`.

## Decode / documents

| Symbol | Notes |
|--------|-------|
| `Decode[T]`, `AsMap` | Nil doc → `ErrNilDocument` |
| `GetAllByType[T]` | Package-level fetch + decode while iterating |
| `Document`, `Response`, `Typed[T]` | |
| `DocumentToLink`, `AsDocumentLink` | |
| `AlternateLanguage`, `AlternateLanguageToLink`, `AsAlternateLink` | i18n |
| `PublishedAt` | First publication time |

## Errors

`ErrNotFound`, `ErrNilDocument`, `ErrRefExpired`, `*APIError` (`StatusCode`, `Type`, `Message`, `URL`).

## `filter`

`At`, `Not`, `Any`, `In`, `FullText`, `Has`, `Missing`, `Similar`, `GeopointNear`, `NumberLessThan` / `GreaterThan` / `InRange`, full `Date*` family, `AtType`, `AtID`, `AtUID`, `AtTag`. `Value` includes `bool`.

## `field`

**Types:** `Link`, `ContentRelationship[T]`, `Image` / `ImageView`, `Group[T]`, `Embed`, `GeoPoint` (`Present`), `Date`, `Timestamp`, `KeyText`, `Select`, `Color`, `Number`, `Boolean`.

**Helpers:** `IsFilled*`, `AsLink`, `AsLinkFromRelationship`, `AsLinkAttrs`, `AsLinkAttrsFromRelationship`, `Image.Src`, `URLWithParams`, `WidthSrcSet`, `Date`/`Timestamp.AsTime`.

**Link types:** `LinkTypeDocument` / `Media` / `Web` / `Any`. Resolver only for documents.

## `richtext`

`RichText`, `Block`, `Span`, `AsHTML(resolver, serializers...)`, `AsText`, `AsTitle`, `IsFilled`, `IsFilledTitle`. UTF-16 span offsets.

## `slices`

`NewRegistry`, `WithSkipUnknown`, `Register`, `RegisterWithItems`, `NewZone`, `SetRegistry`, `Slice` (`Primary`, `Items`, `RawItems`), `Base` (`SliceType`, `SliceLabel`, `Variation`).

## `webhook`

`Verify`, `Parse`, `Payload`, `TypeTest`, `TypeUpdate`.
