# Differences from the Rust package

Compare the Go API, reflection schema derivation, and Laravel for Go integration with the companion Rust package [`laravel-rust-openapi-builder`](https://oss.bowerbird.si/openapi-builder/).

Both packages produce the same deterministic OpenAPI 3.1.0 JSON structure, apply the same structural validation rules (path templates, required path parameters, unique `operationId`s, valid response status codes, local `#/components/schemas/...` `$ref` resolution, and security scheme validation), hoist `$defs` into `components.schemas` with deterministic `_2`/`_3` collision suffixes, preserve `$schema` on embedded `$id` resources, and serve pre-rendered `application/openapi+json; charset=utf-8` with `Cache-Control: public, max-age=300`. The deliberate differences below follow Go and Laravel for Go idioms.

| Area | `laravel-rust-openapi-builder` (Rust) | `laravel-go-openapi-builder` (Go) |
| --- | --- | --- |
| Package split | Single crate with default Cargo features (`schemars`, `laravel`) | Framework-free root package `openapibuilder` (Go stdlib only at runtime, 32-bit `GOARCH=386` clean) plus `laravelopenapibuilder` subpackage for `go.laravel.com` v0.3.0 |
| JSON Schema derivation | Compile-time `#[derive(JsonSchema)]` macro via `schemars` 1 | Runtime Go reflection over struct types honoring `json` tags and documented `openapi` struct tags, plus `SchemaProvider` and `SchemaNamer` interfaces for custom schemas |
| Generic registration | Methods `doc.register_schema::<T>()` and `doc.register_schema_named::<T>(name)` | Package-level generic functions `RegisterSchema[T](doc)` and `RegisterSchemaNamed[T](doc, name)` alongside value/type methods `doc.RegisterSchema(v)`, `doc.RegisterSchemaNamed(name, v)`, and `doc.WithSchema(v)` |
| Route introspection input | `import_routes(&mut doc, app.routes(), &options)` taking `&RouteTable` | `ImportRoutes(doc, source, options)` accepting any `RouteSource` (`*laravel.App` or `*routing.Router`) plus `ImportRouteList(doc, routes, options)` accepting `[]web.Route` directly |
| Fallback routes | Laravel for Rust 0.3 represents fallbacks as `GET`+`HEAD` ending in `/{fallback}`, so ordinary `/{fallback}` routes are also skipped | Laravel for Go v0.3.0 represents fallbacks as wildcard `/{fallback...}` segments; skipping `{name...}` wildcards skips fallbacks without skipping an ordinary `/{fallback}` route |
| Error representation | Non-exhaustive `OpenApiError` enum | Exported sentinel errors (`ErrEmptyTitle`, `ErrDanglingSchemaRef`, `ErrInvalidTag`, `ErrInvalidSchemaType`, `ErrNilDocument`, `laravelopenapibuilder.ErrNilRouter`, etc.) matched with `errors.Is` |
| Additional validation | Validates title, version, paths, params, responses, refs, security, component names | Also validates mutually exclusive `License.Identifier` vs `License.URL`, valid `ParameterLocation`, valid `HTTPMethod` map keys, and complete `SecurityScheme` values |
| Standalone HTTP handler | Framework serving helpers only (`openapi_response`, `serve_openapi_json`) | Root package also provides `(*Document).Handler() (http.Handler, error)` for `net/http` without importing Laravel |
| OpenAPI 3.1 meta-schema tests | Structural and golden unit tests | Golden tests matching Rust outputs plus offline structural validation of generated documents against the official OpenAPI 3.1.0 meta-schema (`testdata/oas31/`, Apache-2.0) |

## Third-party libraries and licences

- **Runtime (root `openapibuilder`):** Go standard library only (zero third-party runtime dependencies).
- **Runtime (`laravelopenapibuilder` adapter):** [`go.laravel.com`](https://go.laravel.com) v0.3.0 (MIT).
- **Tests only:** [`github.com/santhosh-tekuri/jsonschema/v6`](https://github.com/santhosh-tekuri/jsonschema) (Apache-2.0) validating generated OpenAPI 3.1.0 documents offline against the official [OpenAPI 3.1.0 meta-schema](https://github.com/OAI/OpenAPI-Specification) files in `testdata/oas31/` (Apache-2.0, recorded in [`NOTICE`](../NOTICE)).
