# Getting started

Install `laravel-go-openapi-builder`, introspect routes from a Laravel for Go v0.4 router or application, derive Draft 2020-12 JSON Schemas from Go structs, and emit validated OpenAPI 3.1.0 JSON.

## Requirements

- Go **1.27** or newer
- `go.laravel.com` **v0.3.0** when using the `laravelopenapibuilder` subpackage (the root `openapibuilder` package uses only the Go standard library)

## Installation

Add the module to your project:

```shellscript
go get github.com/bowerbird-si/laravel-go-openapi-builder
```

## Introspect Laravel routes and derive schemas

Import routes from a `*routing.Router` or `*laravel.App` into an `openapibuilder.Document`, register Go struct types with `RegisterSchema`, and enrich specific operations with request bodies and responses:

```go
package main

import (
	"fmt"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
	"github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder"
)

type NewBook struct {
	Title string `json:"title" openapi:"minLength=1"`
}

type Book struct {
	ID    uint64 `json:"id"`
	Title string `json:"title"`
}

func main() {
	router := routing.New()
	router.Get("/api/books/{id}", func(*web.Request) *web.Response { return web.Text("book") })
	router.Post("/api/books", func(*web.Request) *web.Response { return web.Text("created") })

	doc := openapibuilder.NewDocument("Library", "1.0")
	count, err := laravelopenapibuilder.ImportRoutes(
		doc,
		router,
		laravelopenapibuilder.NewRouteImportOptions().
			WithPrefix("/api").
			WithDefaultTag("Books"),
	)
	if err != nil {
		panic(err)
	}

	inputRef, err := openapibuilder.RegisterSchema[NewBook](doc)
	if err != nil {
		panic(err)
	}
	bookRef, err := openapibuilder.RegisterSchema[Book](doc)
	if err != nil {
		panic(err)
	}

	if create := doc.Operation(openapibuilder.MethodPost, "/api/books"); create != nil {
		create.Summary = "Add a book"
		create.RequestBody = openapibuilder.JSONRequestBodyRef(inputRef).WithRequired(true)
		create.Responses = map[string]*openapibuilder.Response{
			"201": openapibuilder.JSONResponseRef("Created", bookRef),
		}
	}

	out, err := doc.ToJSON()
	if err != nil {
		panic(err)
	}
	fmt.Printf("OpenAPI 3.1.0 | %d Laravel operations | %d schemas | %d JSON bytes\n",
		count, len(doc.Components.Schemas), len(out))
}
```

Pass `WithPrefix("/api")` (and `ExcludePrefix(...)` for private subtrees) so internal application endpoints such as `/_workflow/resume` or `/broadcasting/auth` are not exposed in public API specs.

## Standalone usage without Laravel

If you do not use Laravel for Go, import only `github.com/bowerbird-si/laravel-go-openapi-builder`. It has zero third-party runtime dependencies and exposes `(*Document).Handler()` for serving validated OpenAPI JSON from any `net/http` server.

## Next steps

- Learn all supported Go types and `openapi` struct tags in [Schema derivation](schema-derivation.md).
- Serve `/openapi.json`, configure security schemes, and preserve manual operations in the [Cookbook](cookbook.md).
- Review differences from `laravel-rust-openapi-builder` in [Differences from the Rust package](differences-from-rust.md).
- Diagnose validation errors and route filtering behaviour in [Troubleshooting](troubleshooting.md).
