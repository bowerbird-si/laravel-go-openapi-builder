# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-openapi-builder v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-openapi-builder@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-openapi-builder v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-openapi-builder v0.1.1
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-openapi-builder@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-openapi-builder v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.1] - 2026-12-16

### Added

- Runnable `Example*` functions in `example_test.go` covering `NewContact`, `NewLicense`, `NewServer`, `NewTag`, `BearerJWT`, `NewOperation`, `NewParameter`, `NewResponse`, and `Document.Handler`.

## [0.1.0] - 2026-12-15

### Added

- Framework-free OpenAPI 3.1.0 document builder (`openapibuilder`) using only the Go standard library at runtime: deterministic JSON serialization, structural validation (`Document.Validate`, `ToJSON`, `ToJSONPretty`), sentinel errors, and `net/http` `Document.Handler()`.
- Reflection-based Draft 2020-12 JSON Schema derivation (`RegisterSchema`, `RegisterSchemaNamed`, `WithSchema`) supporting Go struct types, `json` and `openapi` struct tags, custom `SchemaProvider`/`SchemaNamer` hooks, recursive types, `$defs` hoisting, embedded `$id` dialect preservation, and deterministic collision suffixes.
- Laravel for Go v0.3 integration (`laravelopenapibuilder`) with `RouteSource`, `ImportRoutes`, `ImportRouteList`, `RouteImportOptions` (`WithPrefix`, `ExcludePrefix`, `IncludeHead`, `WithDefaultTag`, `OverwriteExisting`), `OpenAPIResponse`, and `ServeOpenAPIJSON`.
- Golden tests matching `laravel-rust-openapi-builder` v0.1.0 outputs, offline OpenAPI 3.1.0 meta-schema structural validation tests, and package documentation.
