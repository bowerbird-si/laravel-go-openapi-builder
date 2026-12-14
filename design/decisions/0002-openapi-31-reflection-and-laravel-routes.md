# 0002: OpenAPI 3.1.0, Reflection Schema Derivation, and Laravel for Go v0.3 Route Introspection

- **Status:** Accepted
- **Date:** 2026-12-14

## Context

`laravel-go-openapi-builder` is the Go twin of `laravel-rust-openapi-builder` v0.1.0. In Go, `go.laravel.com` v0.3.0 exposes registered route metadata via `(*routing.Router).Routes() []web.Route` and `(*laravel.App).Routes() []web.Route`, while Go struct types carry runtime reflection metadata and struct tags (`json`, plus an `openapi` tag) instead of Rust procedural derive macros.

In addition, `go.laravel.com@v0.3.0/pagination` overflows 32-bit `int` on `GOARCH=386`, whereas package CI runs a 32-bit `test-386` check on the core package.

## Decision

1. **Split the module into a stdlib-only root package (`openapibuilder`) and a Laravel adapter subpackage (`laravelopenapibuilder`).**
   - `openapibuilder` imports only the Go standard library at runtime, keeping standalone usage dependency-free and 32-bit `GOARCH=386` clean (`test_386_exclude = ["./laravelopenapibuilder/..."]` in `kit.toml`).
   - `openapibuilder` also provides `(*Document).Handler() (http.Handler, error)` for `net/http` users without Laravel.
2. **Derive Draft 2020-12 JSON Schema through reflection, `json` tags, `openapi` tags, and optional `SchemaProvider`/`SchemaNamer` interfaces.**
   - Reuse the Rust twin's `$defs`-hoisting, embedded-`$id`-preservation, `#/$defs/...` rewriting, and deterministic `_2`/`_3` collision suffixing pipeline so both twins produce identical OpenAPI 3.1.0 component structures.
   - Return `ErrInvalidTag` for unknown or malformed `openapi` tag directives instead of silently ignoring typos.
3. **Introspect routes through a `RouteSource` interface (`Routes() []web.Route`).**
   - Both `*laravel.App` and `*routing.Router` satisfy `RouteSource`, and `ImportRouteList` accepts `[]web.Route` directly.
   - Skip Go wildcard segments (`{path...}`, `{fallback...}`), which covers both catch-all routes and `Router.Fallback` routes without Rust's `/{fallback}` ambiguity.
4. **Validate generated documents offline against the official OpenAPI 3.1.0 meta-schema in tests.**
   - Store the Apache-2.0 OpenAPI 3.1.0 meta-schema files in `testdata/oas31/` (with `NOTICE` and `testdata/oas31/LICENSE`) and compile them in `*_test.go` using `github.com/santhosh-tekuri/jsonschema/v6` (Apache-2.0), keeping runtime imports of `openapibuilder` stdlib-only.

## Consequences

- Standalone Go applications pay zero third-party runtime dependencies when importing `github.com/bowerbird-si/laravel-go-openapi-builder`.
- Laravel for Go v0.3 applications import `laravelopenapibuilder` for route discovery and pre-rendered `/openapi.json` serving with no framework patches required.
- Every golden and integration test verifies generated specs against the official OpenAPI 3.1.0 meta-schema offline.
