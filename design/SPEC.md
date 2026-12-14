# `laravel-go-openapi-builder`: specification

The authority on what `laravel-go-openapi-builder` does. Change it in the same pull request as the behaviour.

## Purpose

`laravel-go-openapi-builder` builds and validates OpenAPI 3.1.0 documents in Go with reflection-based Draft 2020-12 JSON Schema derivation and Laravel for Go v0.3 route introspection and JSON serving.

## Scope for v0.1.0

1. **Framework-free OpenAPI 3.1.0 document model, validator, and `net/http` handler (`openapibuilder`)**
   - Uses only the Go standard library at runtime and builds on 32-bit `GOARCH=386`.
   - `Document` serializes deterministic OpenAPI 3.1.0 JSON (sorted map keys, canonical HTTP method order, no HTML escaping) with `Info`, `Contact`, `License`, `Server`, `Tag`, `PathItem`, `Operation`, `Parameter` (`path`, `query`, `header`, `cookie`), `RequestBody`, `MediaType`, `Response`, `Header`, `Components`, `SecurityScheme`, `SecurityRequirement`, and `SchemaRef`.
   - `Document.Validate()` checks non-nil document, non-blank `Info.Title` and `Info.Version`, valid `License` (mutually exclusive `Identifier` and `URL`), valid component names (`[A-Za-z0-9._-]+`), valid security schemes, valid OpenAPI path templates, no conflicting path template hierarchies, exact required path parameter matching, no duplicate `(name, location)` parameters, unique `operationId` values, non-empty valid response status keys (`default`, `[1-5]XX`, `[1-5][0-9][0-9]`), non-empty `RequestBody.Content`, local `#/components/schemas/...` `$ref` / `$dynamicRef` resolution to JSON Schema objects or booleans, and security requirement scheme resolution.
   - `Document.ToJSON()` and `Document.ToJSONPretty()` validate before serializing.
   - `Document.Handler()` validates and serializes the document once and returns a `net/http.Handler` serving `GET` and `HEAD` with `Content-Type: application/openapi+json; charset=utf-8` (`OpenAPIJSONContentType`) and `Cache-Control: public, max-age=300` (returning `405 Method Not Allowed` with `Allow: GET, HEAD` for other methods).

2. **Draft 2020-12 JSON Schema derivation (`openapibuilder`)**
   - `RegisterSchema[T](doc)`, `RegisterSchemaNamed[T](doc, name)`, `(*Document).RegisterSchema(v)`, `(*Document).RegisterSchemaNamed(name, v)`, and `(*Document).WithSchema(v)` derive Draft 2020-12 schemas via Go reflection and `json` / `openapi` struct tags.
   - Supports Go primitives, pointers (nullable), slices, `[]byte` (base64), fixed arrays, string/integer/`encoding.TextMarshaler` maps, `time.Time`, `time.Duration`, `json.RawMessage`, `json.Number`, `any`, embedded structs with `encoding/json` field shadowing, generic types, and self-/mutually-recursive types.
   - Supports `SchemaProvider` (`OpenAPISchema() any`) and `SchemaNamer` (`OpenAPISchemaName() string`) for custom schemas and component names.
   - Strips `$schema`, hoists nested `$defs` into `components.schemas`, preserves embedded `$id` resources and their explicit `$schema` dialect, rewrites local `#` / `#/$defs/...` references (including percent-encoded suffixes) to `#/components/schemas/...`, ignores literal `examples`, and allocates deterministic `_2`, `_3`, ... suffixes on component-name collisions.

3. **Laravel for Go v0.3 route introspection and serving (`laravelopenapibuilder`)**
   - `RouteSource` interface (`Routes() []web.Route`) satisfied by both `*laravel.App` and `*routing.Router`.
   - `ImportRoutes` and `ImportRouteList` inspect routes with `RouteImportOptions` (`WithPrefix`, `ExcludePrefix`, `IncludeHead`, `WithDefaultTag`, `OverwriteExisting`).
   - Expands trailing optional path parameters (`{year?}/{month?}`) into separate OpenAPI paths, strips `:field` model-binding suffixes (`{book:slug}`), percent-encodes non-ASCII and escaped-brace static segments, skips catch-all wildcards (`{path...}`, `{*path}`, `*rest`) and Laravel fallback routes (`/{fallback...}`), assigns unique `operationId`s, preserves existing manual operations by default, and validates atomically before mutating the document.
   - `OpenAPIResponse` and `ServeOpenAPIJSON` validate and serialize compact JSON once, serving `application/openapi+json; charset=utf-8` with `Cache-Control: public, max-age=300`.

## Behaviour at the edges

- All validation and derivation errors wrap exported sentinel errors (`ErrNilDocument`, `ErrEmptyTitle`, `ErrEmptyVersion`, `ErrInvalidLicense`, `ErrInvalidPath`, `ErrDuplicatePathTemplateParameter`, `ErrConflictingPaths`, `ErrMissingPathParameter`, `ErrExtraPathParameter`, `ErrOptionalPathParameter`, `ErrDuplicateParameter`, `ErrInvalidParameterLocation`, `ErrDuplicateOperationID`, `ErrEmptyResponses`, `ErrInvalidStatusCode`, `ErrEmptyRequestContent`, `ErrDanglingSchemaRef`, `ErrMissingSecurityScheme`, `ErrInvalidSecurityScheme`, `ErrInvalidComponentName`, `ErrUnsupportedMethod`, `ErrInvalidSchemaType`, `ErrInvalidTag`, `ErrSerialization`, and `laravelopenapibuilder.ErrNilRouter`) for matching with `errors.Is`.
- Generated documents are verified in tests against the official OpenAPI 3.1.0 JSON Schema meta-schema (`testdata/oas31/`), checking structural OpenAPI 3.1.0 document validity (including that Schema Objects are JSON objects or booleans).
- No external network calls or telemetry occur at runtime or during tests (the HTTP integration test binds a local loopback `httptest.NewServer`).

## Out of scope for v0.1.0

- Embedded Swagger UI or Redoc HTML bundles (serve `/openapi.json` to your viewer).
- YAML serialization (JSON is native OpenAPI 3.1.0 and avoids parser dependencies).
- Automatic request/response body type extraction from arbitrary `web.Handler` closures (enrich imported operations via `Document.Operation(method, path)`).
- Reading `Route.Where(...)` parameter constraints from `go.laravel.com/routing` (not exposed on `web.Route` in v0.3.0).

## Companion package

Mirrors the contract and deterministic JSON output of [`laravel-rust-openapi-builder`](https://github.com/bowerbird-si/laravel-rust-openapi-builder) v0.1.0 in idiomatic Go.
