# Cookbook

End-to-end recipes for serving `/openapi.json` on Laravel for Go, configuring security schemes, preserving manually authored operations during route discovery, and running standalone with `net/http`.

## Serve `/openapi.json` on a Laravel router

**Goal:** Validate and serialize your OpenAPI 3.1.0 document once at boot and mount it at `/openapi.json`.

`laravelopenapibuilder.ServeOpenAPIJSON` validates the document, caches the compact JSON bytes, and registers a `GET` route serving `application/openapi+json; charset=utf-8` with `Cache-Control: public, max-age=300`:

```go
package main

import (
	"go.laravel.com/routing"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
	"github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder"
)

func mountSpec(router *routing.Router) error {
	doc := openapibuilder.NewDocument("Library", "1.0").
		AddRoute(openapibuilder.MethodGet, "/api/books/{id}", "Books", "Find a book")
	return laravelopenapibuilder.ServeOpenAPIJSON(router, "/openapi.json", doc)
}
```

If validation fails (for example `ErrEmptyTitle` or `ErrDanglingSchemaRef`), `ServeOpenAPIJSON` returns the error without registering any route. To return the response from your own handler, call `laravelopenapibuilder.OpenAPIResponse(doc)`.

## Configure Bearer JWT security and public overrides

**Goal:** Require Bearer JWT authentication across the API by default while marking a public health or login endpoint as unauthenticated.

Register security schemes with `AddSecurityScheme`, set document-level defaults with `AddDefaultSecurity`, and call `NoSecurity()` on operations that disable inherited security (`"security": []`):

```go
package main

import openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"

func buildAuthenticatedSpec() (string, error) {
	doc := openapibuilder.NewDocument("Library", "1.0").
		WithSummary("Authenticated catalog API").
		AddServer(openapibuilder.NewServer("https://api.example.com")).
		AddTag(openapibuilder.NewTag("Books")).
		AddSecurityScheme("bearerAuth", openapibuilder.BearerJWT()).
		AddDefaultSecurity("bearerAuth").
		AddRoute(openapibuilder.MethodGet, "/api/books/{id}", "Books", "Find a book").
		AddOperation(
			openapibuilder.MethodGet,
			"/api/status",
			openapibuilder.NewOperation().
				WithOperationID("getStatus").
				WithSummary("Service status").
				NoSecurity().
				WithResponse("200", openapibuilder.NewResponse("OK")),
		)

	return doc.ToJSON()
}
```

`Document.Validate()` checks that every scheme referenced in document-level or operation-level security exists in `components.securitySchemes`, returning `ErrMissingSecurityScheme` otherwise.

## Preserve manual operations and exclude internal routes

**Goal:** Combine automatic Laravel route discovery with detailed hand-authored operations while keeping internal endpoints out of the public specification.

`RouteImportOptions` leaves `OverwriteExisting` set to `false` by default. Define detailed operations first, then call `ImportRoutes` with `WithPrefix` and `ExcludePrefix`:

```go
package main

import (
	"go.laravel.com/routing"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
	"github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder"
)

func importPreservingCustom(router *routing.Router) (*openapibuilder.Document, error) {
	doc := openapibuilder.NewDocument("Library", "1.0").
		AddRoute(openapibuilder.MethodGet, "/api/books", "Books", "Custom list summary")

	_, err := laravelopenapibuilder.ImportRoutes(
		doc,
		router,
		laravelopenapibuilder.NewRouteImportOptions().
			WithPrefix("/api").
			ExcludePrefix("/api/internal").
			WithDefaultTag("API"),
	)
	if err != nil {
		return nil, err
	}

	return doc, nil
}
```

Prefix matching respects path-segment boundaries: `WithPrefix("/api")` matches `/api` and `/api/books`, not `/apiary`. Framework-mounted routes outside `/api` (such as `/_workflow/resume` and `/broadcasting/auth`) and catch-all fallbacks (`/{fallback...}`, `/api/{fallback...}`) are omitted.

## Standalone usage with `net/http`

**Goal:** Build, validate, and serve an OpenAPI 3.1.0 document without importing `go.laravel.com`.

Import only the root package `github.com/bowerbird-si/laravel-go-openapi-builder` and mount `doc.Handler()` on a standard `http.ServeMux`:

```go
package main

import (
	"net/http"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
)

type Book struct {
	ID    uint64 `json:"id"`
	Title string `json:"title" openapi:"minLength=1"`
}

func standaloneMux() (*http.ServeMux, error) {
	doc := openapibuilder.NewDocument("Library", "1.0")
	bookRef, err := openapibuilder.RegisterSchema[Book](doc)
	if err != nil {
		return nil, err
	}

	doc.AddOperation(
		openapibuilder.MethodGet,
		"/books",
		openapibuilder.NewOperation().
			WithTag("Books").
			WithSummary("List books").
			WithResponse("200", openapibuilder.JSONResponseRef("OK", bookRef)),
	)

	handler, err := doc.Handler()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/openapi.json", handler)
	return mux, nil
}
```

`doc.Handler()` serves `GET` and `HEAD` with `application/openapi+json; charset=utf-8` and `Cache-Control: public, max-age=300`, and answers other HTTP methods with `405 Method Not Allowed` and `Allow: GET, HEAD`.
