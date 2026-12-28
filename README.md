# laravel-go-openapi-builder

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-openapi-builder/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-openapi-builder/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-openapi-builder) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-openapi-builder/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

OpenAPI 3.1 document builder with Draft 2020-12 JSON Schema derivation from Go struct types and Laravel for Go v0.4 route introspection and JSON serving.

## Quick start

```shellscript
go get github.com/bowerbird-si/laravel-go-openapi-builder
```

```go
package openapibuilder_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-openapi-builder"
)

type bookPayload struct {
	ID    uint64 `json:"id" openapi:"description=Unique book identifier"`
	Title string `json:"title" openapi:"minLength=1,description=Book title"`
}

func Example() {
	doc := openapibuilder.NewDocument("Library", "1.0").
		WithSummary("Public catalog API").
		AddServer(openapibuilder.NewServer("https://api.example.com")).
		AddTag(openapibuilder.NewTag("Books").WithDescription("Library catalog"))

	bookRef, err := openapibuilder.RegisterSchema[bookPayload](doc)
	if err != nil {
		panic(err)
	}

	doc.AddOperation(
		openapibuilder.MethodGet,
		"/books/{id}",
		openapibuilder.NewOperation().
			WithOperationID("showBook").
			WithTag("Books").
			WithSummary("Find a book").
			WithParameter(openapibuilder.PathParameter("id", openapibuilder.InlineSchema(map[string]any{"type": "string"}))).
			WithResponse("200", openapibuilder.JSONResponseRef("Book found", bookRef)),
	)

	out, err := doc.ToJSON()
	if err != nil {
		panic(err)
	}
	fmt.Printf("OpenAPI 3.1.0 | %d path | %d schema | %d bytes\n",
		len(doc.Paths), len(doc.Components.Schemas), len(out))
	// Output: OpenAPI 3.1.0 | 1 path | 1 schema | 776 bytes
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it. See [`laravelopenapibuilder/example_test.go`](laravelopenapibuilder/example_test.go) for introspecting Laravel for Go v0.4 routes and enriching operations with derived schemas.

## Installation and configuration

Import `github.com/bowerbird-si/laravel-go-openapi-builder` for the framework-free OpenAPI 3.1.0 document builder, structural validator, reflection JSON Schema deriver, and `net/http` handler (Go standard library only at runtime). Import `github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder` for Laravel for Go v0.4 route introspection (`ImportRoutes`) and `/openapi.json` serving (`ServeOpenAPIJSON`, `OpenAPIResponse`).

- [Documentation index](docs/index.md)
- [Getting started](docs/getting-started.md) — installation, Laravel route introspection, and schema derivation
- [Schema derivation](docs/schema-derivation.md) — Go type mappings, `json` tags, `openapi` tags, and custom `SchemaProvider`
- [Cookbook](docs/cookbook.md) — serving `/openapi.json`, security schemes, preserving manual operations, and standalone `net/http` usage
- [Differences from the Rust package](docs/differences-from-rust.md) — Go-specific design choices compared to `laravel-rust-openapi-builder`
- [Troubleshooting](docs/troubleshooting.md) — validation errors, `HEAD` routes, fallbacks, and avoiding internal route leaks

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-openapi-builder` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
46 tests (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-openapi-builder`](https://github.com/bowerbird-si/laravel-rust-openapi-builder): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Built for Laravel for Go ([`go.laravel.com`](https://go.laravel.com)). Tests validate generated specs offline against the official [OpenAPI 3.1.0 meta-schema](https://github.com/OAI/OpenAPI-Specification) (Apache-2.0, see [NOTICE](NOTICE)) using [`github.com/santhosh-tekuri/jsonschema/v6`](https://github.com/santhosh-tekuri/jsonschema) (Apache-2.0).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
