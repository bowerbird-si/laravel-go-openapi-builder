# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.1] - 2026-12-16

### Added

- Runnable `Example*` functions in `example_test.go` covering `NewContact`, `NewLicense`, `NewServer`, `NewTag`, `BearerJWT`, `NewOperation`, `NewParameter`, `NewResponse`, and `Document.Handler`.

## [0.1.0] - 2026-12-15

### Added

- Framework-free OpenAPI 3.1.0 document builder (`openapibuilder`) using only the Go standard library at runtime: deterministic JSON serialization, structural validation (`Document.Validate`, `ToJSON`, `ToJSONPretty`), sentinel errors, and `net/http` `Document.Handler()`.
- Reflection-based Draft 2020-12 JSON Schema derivation (`RegisterSchema`, `RegisterSchemaNamed`, `WithSchema`) supporting Go struct types, `json` and `openapi` struct tags, custom `SchemaProvider`/`SchemaNamer` hooks, recursive types, `$defs` hoisting, embedded `$id` dialect preservation, and deterministic collision suffixes.
- Laravel for Go v0.3 integration (`laravelopenapibuilder`) with `RouteSource`, `ImportRoutes`, `ImportRouteList`, `RouteImportOptions` (`WithPrefix`, `ExcludePrefix`, `IncludeHead`, `WithDefaultTag`, `OverwriteExisting`), `OpenAPIResponse`, and `ServeOpenAPIJSON`.
- Golden tests matching `laravel-rust-openapi-builder` v0.1.0 outputs, offline OpenAPI 3.1.0 meta-schema structural validation tests, and package documentation.
