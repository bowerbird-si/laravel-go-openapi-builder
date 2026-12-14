package laravelopenapibuilder_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
	"github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder"
)

func okHandler(text string) web.Handler {
	return func(*web.Request) *web.Response {
		return web.Text(text)
	}
}

func assertValidOAS31(t *testing.T, raw string) {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	for _, res := range []struct {
		url  string
		file string
	}{
		{"https://spec.openapis.org/oas/3.1/meta/base", "meta-base.json"},
		{"https://spec.openapis.org/oas/3.1/dialect/base", "dialect-base.json"},
		{"https://spec.openapis.org/oas/3.1/schema/2022-10-07", "schema.json"},
	} {
		data, err := os.ReadFile(filepath.Join("..", "testdata", "oas31", res.file))
		if err != nil {
			t.Fatalf("ReadFile(%s): %v", res.file, err)
		}
		var doc any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("Unmarshal(%s): %v", res.file, err)
		}
		if err := compiler.AddResource(res.url, doc); err != nil {
			t.Fatalf("AddResource(%s): %v", res.url, err)
		}
	}
	schema, err := compiler.Compile("https://spec.openapis.org/oas/3.1/schema/2022-10-07")
	if err != nil {
		t.Fatalf("Compile meta-schema: %v", err)
	}
	var instance any
	if err := json.Unmarshal([]byte(raw), &instance); err != nil {
		t.Fatalf("Unmarshal OpenAPI JSON: %v", err)
	}
	if err := schema.Validate(instance); err != nil {
		t.Fatalf("OpenAPI 3.1.0 meta-schema validation failed: %v\n%s", err, raw)
	}
}

func buildTestRouter() *routing.Router {
	r := routing.New()
	r.Get("/api/users/{id}", okHandler("show"))
	r.Post("/api/users", okHandler("create"))
	r.Get("/api/archive/{year?}/{month?}", okHandler("archive"))
	r.Get("/api/books/{book:slug}", okHandler("book"))
	r.Get("/api/café", okHandler("cafe"))
	r.Get("/api/internal", okHandler("internal"))
	r.Get("/api/private/tools", okHandler("private"))
	r.Get("/apiary", okHandler("outside"))
	r.Get("/openapi.json", okHandler("docs"))
	r.Any("/api/any", okHandler("any"))
	r.Match([]string{http.MethodHead}, "/api/probe", okHandler("head"))
	r.Match([]string{http.MethodTrace}, "/api/trace", okHandler("trace"))
	r.Get("/api/files/{path...}", okHandler("catch-all"))
	r.Prefix("/api").Group(func(api *routing.Router) {
		api.Fallback(okHandler("api fallback"))
	})
	r.Fallback(okHandler("root fallback"))
	return r
}

func TestImportsRealRoutesWithoutOverwritingManualOperations(t *testing.T) {
	router := buildTestRouter()
	if _, err := router.Handler(); err != nil {
		t.Fatalf("router.Handler() should compile cleanly: %v", err)
	}

	doc := openapibuilder.NewDocument("Library", "1.0").
		AddRoute(openapibuilder.MethodGet, "/api/users/{id}", "Manual", "Find a user").
		AddOperation(
			openapibuilder.MethodGet,
			"/custom",
			openapibuilder.NewOperation().
				WithOperationID("post_api_users").
				WithResponse("200", openapibuilder.NewResponse("Manual")),
		)

	options := laravelopenapibuilder.NewRouteImportOptions().
		WithPrefix("api/").
		ExcludePrefix("/api/internal").
		ExcludePrefix("/api/private").
		WithDefaultTag("API")

	// Imported operations:
	// - POST /api/users (1)
	// - GET /api/archive, /api/archive/{year}, /api/archive/{year}/{month} (3)
	// - GET /api/books/{book} (1)
	// - GET /api/caf%C3%A9 (1)
	// - ANY /api/any -> 6 methods without HEAD (6)
	// - HEAD /api/probe (1)
	// - TRACE /api/trace (1)
	// Total = 14 (GET /api/users/{id} is preserved).
	count, err := laravelopenapibuilder.ImportRoutes(doc, router, options)
	if err != nil {
		t.Fatalf("ImportRoutes: %v", err)
	}
	if count != 14 {
		t.Fatalf("imported count = %d, want 14", count)
	}

	raw, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOAS31(t, raw)

	for _, skipped := range []string{
		"/apiary",
		"/api/internal",
		"/api/private/tools",
		"/openapi.json",
		"/api/{fallback...}",
		"/{fallback...}",
		"/api/files/{path...}",
	} {
		if _, exists := doc.Paths[skipped]; exists {
			t.Fatalf("expected %q to be skipped", skipped)
		}
	}

	users := doc.Paths["/api/users/{id}"].Operations
	if _, hasHead := users[openapibuilder.MethodHead]; hasHead {
		t.Fatalf("unexpected HEAD operation on /api/users/{id}")
	}
	if users[openapibuilder.MethodGet].Summary != "Find a user" {
		t.Fatalf("manual summary was overwritten: %q", users[openapibuilder.MethodGet].Summary)
	}
	if !reflect.DeepEqual(users[openapibuilder.MethodGet].Tags, []string{"Manual"}) {
		t.Fatalf("manual tags = %v", users[openapibuilder.MethodGet].Tags)
	}

	create := doc.Paths["/api/users"].Operations[openapibuilder.MethodPost]
	if create.OperationID != "post_api_users_2" {
		t.Fatalf("create operationId = %q, want post_api_users_2", create.OperationID)
	}
	if !reflect.DeepEqual(create.Tags, []string{"API"}) {
		t.Fatalf("create tags = %v", create.Tags)
	}
	if create.Responses["200"].Description != "OK" {
		t.Fatalf("create 200 description = %q", create.Responses["200"].Description)
	}

	archive := doc.Paths["/api/archive/{year}/{month}"].Operations[openapibuilder.MethodGet]
	if len(archive.Parameters) != 2 || archive.Parameters[0].Name != "year" || archive.Parameters[1].Name != "month" || !archive.Parameters[0].Required || !archive.Parameters[1].Required {
		t.Fatalf("unexpected archive params: %+v", archive.Parameters)
	}
	if _, ok := doc.Paths["/api/archive"]; !ok {
		t.Fatalf("missing /api/archive")
	}
	if _, ok := doc.Paths["/api/archive/{year}"]; !ok {
		t.Fatalf("missing /api/archive/{year}")
	}
	if doc.Paths["/api/books/{book}"].Operations[openapibuilder.MethodGet].Parameters[0].Name != "book" {
		t.Fatalf("expected stripped :slug param name 'book'")
	}
	if _, ok := doc.Paths["/api/caf%C3%A9"]; !ok {
		t.Fatalf("missing percent-encoded /api/caf%%C3%%A9")
	}
	if _, ok := doc.Paths["/api/probe"].Operations[openapibuilder.MethodHead]; !ok {
		t.Fatalf("missing standalone HEAD /api/probe")
	}
	if _, ok := doc.Paths["/api/trace"].Operations[openapibuilder.MethodTrace]; !ok {
		t.Fatalf("missing TRACE /api/trace")
	}

	anyOps := doc.Paths["/api/any"].Operations
	if len(anyOps) != 6 {
		t.Fatalf("len(/api/any) = %d, want 6", len(anyOps))
	}
	if _, ok := anyOps[openapibuilder.MethodTrace]; ok {
		t.Fatalf("Router.Any should not include TRACE")
	}
	if _, ok := anyOps[openapibuilder.MethodHead]; ok {
		t.Fatalf("Router.Any should skip HEAD by default")
	}

	// Second import with overwrite=false is a no-op.
	again, err := laravelopenapibuilder.ImportRoutes(doc, router, options)
	if err != nil {
		t.Fatalf("second ImportRoutes: %v", err)
	}
	if again != 0 {
		t.Fatalf("second import count = %d, want 0", again)
	}
}

func TestImportRouteListHandlesEscapedBracesMixedSegmentsAndCatchAll(t *testing.T) {
	doc := openapibuilder.NewDocument("Library", "1.0")
	routes := []web.Route{
		{URI: "/api/{{draft}}", Methods: []string{"GET", "HEAD"}},
		{URI: "/api/book-{book:slug}", Methods: []string{"GET"}},
		{URI: "/api/files/{*path}", Methods: []string{"GET"}},
		{URI: "/api/legacy/*rest", Methods: []string{"GET"}},
	}
	count, err := laravelopenapibuilder.ImportRouteList(
		doc,
		routes,
		laravelopenapibuilder.NewRouteImportOptions().WithPrefix("/api"),
	)
	if err != nil {
		t.Fatalf("ImportRouteList: %v", err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	if _, ok := doc.Paths["/api/%7Bdraft%7D"]; !ok {
		t.Fatalf("missing /api/%%7Bdraft%%7D")
	}
	if got := doc.Paths["/api/book-{book}"].Operations[openapibuilder.MethodGet].Parameters[0].Name; got != "book" {
		t.Fatalf("mixed segment param = %q, want book", got)
	}
	raw, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOAS31(t, raw)
}

func TestOptionallyIncludesHeadAndReplacesManualOperations(t *testing.T) {
	router := buildTestRouter()
	doc := openapibuilder.NewDocument("Library", "1.0").
		AddRoute(openapibuilder.MethodGet, "/api/users/{id}", "Manual", "Find a user")

	options := laravelopenapibuilder.NewRouteImportOptions().
		WithPrefix("/api/users").
		IncludeHead(true).
		WithDefaultTag("Imported").
		OverwriteExisting(true)

	count, err := laravelopenapibuilder.ImportRoutes(doc, router, options)
	if err != nil {
		t.Fatalf("ImportRoutes: %v", err)
	}
	if count != 3 {
		t.Fatalf("count = %d, want 3 (GET+HEAD /api/users/{id} and POST /api/users)", count)
	}
	users := doc.Paths["/api/users/{id}"].Operations
	if _, ok := users[openapibuilder.MethodHead]; !ok {
		t.Fatalf("expected HEAD operation when IncludeHead(true)")
	}
	if !reflect.DeepEqual(users[openapibuilder.MethodGet].Tags, []string{"Imported"}) {
		t.Fatalf("tags = %v, want [Imported]", users[openapibuilder.MethodGet].Tags)
	}
	param := users[openapibuilder.MethodGet].Parameters[0]
	if param.Name != "id" || !param.Required {
		t.Fatalf("unexpected param: %+v", param)
	}
	raw, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOAS31(t, raw)
}

func TestValidatesBeforeMutatingDocumentOrRegisteringRoute(t *testing.T) {
	router := buildTestRouter()
	doc := openapibuilder.NewDocument("", "1.0")
	target := routing.New()

	if _, err := laravelopenapibuilder.ImportRoutes(doc, router, laravelopenapibuilder.NewRouteImportOptions()); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("ImportRoutes err = %v, want ErrEmptyTitle", err)
	}
	if len(doc.Paths) != 0 {
		t.Fatalf("failed ImportRoutes mutated doc.Paths: %v", doc.Paths)
	}
	if _, err := laravelopenapibuilder.OpenAPIResponse(doc); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("OpenAPIResponse err = %v, want ErrEmptyTitle", err)
	}
	if err := laravelopenapibuilder.ServeOpenAPIJSON(target, "/openapi.json", doc); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("ServeOpenAPIJSON err = %v, want ErrEmptyTitle", err)
	}
	if len(target.Routes()) != 0 {
		t.Fatalf("failed ServeOpenAPIJSON registered a route")
	}

	if _, err := laravelopenapibuilder.ImportRoutes(nil, router, laravelopenapibuilder.NewRouteImportOptions()); !errors.Is(err, openapibuilder.ErrNilDocument) {
		t.Fatalf("nil doc ImportRoutes err = %v", err)
	}
	if err := laravelopenapibuilder.ServeOpenAPIJSON(nil, "/openapi.json", openapibuilder.NewDocument("Library", "1.0")); !errors.Is(err, laravelopenapibuilder.ErrNilRouter) {
		t.Fatalf("nil router ServeOpenAPIJSON err = %v", err)
	}
	var typedNilRouter *routing.Router
	if _, err := laravelopenapibuilder.ImportRoutes(openapibuilder.NewDocument("Library", "1.0"), typedNilRouter, laravelopenapibuilder.NewRouteImportOptions()); !errors.Is(err, laravelopenapibuilder.ErrNilRouter) {
		t.Fatalf("typed-nil router ImportRoutes err = %v, want ErrNilRouter", err)
	}
}

func TestExcludeAndIncludeNonASCIIPrefix(t *testing.T) {
	router := routing.New()
	router.Get("/api/café", okHandler("cafe"))
	router.Get("/api/café/menu", okHandler("menu"))
	router.Get("/api/books", okHandler("books"))

	// Exclude using unencoded UTF-8 prefix.
	doc1 := openapibuilder.NewDocument("Library", "1.0")
	count, err := laravelopenapibuilder.ImportRoutes(
		doc1,
		router,
		laravelopenapibuilder.NewRouteImportOptions().WithPrefix("/api").ExcludePrefix("/api/café"),
	)
	if err != nil {
		t.Fatalf("ImportRoutes exclude UTF-8: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
	if _, exists := doc1.Paths["/api/caf%C3%A9"]; exists {
		t.Fatalf("expected /api/café to be excluded")
	}
	if _, exists := doc1.Paths["/api/caf%C3%A9/menu"]; exists {
		t.Fatalf("expected /api/café/menu to be excluded")
	}

	// Exclude using already percent-encoded prefix.
	doc2 := openapibuilder.NewDocument("Library", "1.0")
	count2, err := laravelopenapibuilder.ImportRoutes(
		doc2,
		router,
		laravelopenapibuilder.NewRouteImportOptions().WithPrefix("/api").ExcludePrefix("/api/caf%C3%A9"),
	)
	if err != nil {
		t.Fatalf("ImportRoutes exclude percent-encoded: %v", err)
	}
	if count2 != 1 {
		t.Fatalf("count2 = %d, want 1", count2)
	}

	// Include using unencoded UTF-8 prefix.
	doc3 := openapibuilder.NewDocument("Library", "1.0")
	count3, err := laravelopenapibuilder.ImportRoutes(
		doc3,
		router,
		laravelopenapibuilder.NewRouteImportOptions().WithPrefix("/api/café"),
	)
	if err != nil {
		t.Fatalf("ImportRoutes include UTF-8: %v", err)
	}
	if count3 != 2 {
		t.Fatalf("count3 = %d, want 2", count3)
	}
}

func TestIntrospectsLaravelAppAndServesOverHTTP(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Config: config.Default(),
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/books/{id}", okHandler("book"))
				route.Post("/books", okHandler("created"))
			},
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	defer func() { _ = app.Close() }()

	doc := openapibuilder.NewDocument("Library", "1.0")
	count, err := laravelopenapibuilder.ImportRoutes(
		doc,
		app,
		laravelopenapibuilder.NewRouteImportOptions().WithPrefix("/api").WithDefaultTag("Books"),
	)
	if err != nil {
		t.Fatalf("ImportRoutes(app): %v", err)
	}
	if count != 2 {
		t.Fatalf("count = %d, want 2", count)
	}
	if _, ok := doc.Paths["/api/{fallback...}"]; ok {
		t.Fatalf("expected Laravel API fallback to be skipped")
	}

	directResp, err := laravelopenapibuilder.OpenAPIResponse(doc)
	if err != nil {
		t.Fatalf("OpenAPIResponse: %v", err)
	}
	if directResp.Header.Get("Content-Type") != laravelopenapibuilder.OpenAPIJSONContentType {
		t.Fatalf("direct Content-Type = %q", directResp.Header.Get("Content-Type"))
	}

	// Serve via laraveltest client.
	client := laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				if err := laravelopenapibuilder.ServeOpenAPIJSON(route, "/openapi.json", doc); err != nil {
					t.Fatalf("ServeOpenAPIJSON: %v", err)
				}
			},
		},
	})

	res := client.Get("/openapi.json").AssertOK()
	if got := res.Header.Get("Content-Type"); got != laravelopenapibuilder.OpenAPIJSONContentType {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := res.Header.Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}
	assertValidOAS31(t, res.Body)

	// Also verify over real TCP HTTP using httptest.NewServer.
	serveApp, err := laravel.New(laravel.Options{
		Config: config.Default(),
		Routes: laravel.Routes{
			Bare: func(route *routing.Router, _ *config.Config) {
				if err := laravelopenapibuilder.ServeOpenAPIJSON(route, "/openapi.json", doc); err != nil {
					t.Fatalf("ServeOpenAPIJSON: %v", err)
				}
			},
		},
	})
	if err != nil {
		t.Fatalf("laravel.New serveApp: %v", err)
	}
	defer func() { _ = serveApp.Close() }()

	srv := httptest.NewServer(serveApp)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/openapi.json", nil)
	if err != nil {
		t.Fatalf("http.NewRequest: %v", err)
	}
	req.Host = "localhost"
	httpResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("http.Get: %v", err)
	}
	defer func() { _ = httpResp.Body.Close() }()
	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", httpResp.StatusCode)
	}
	if got := httpResp.Header.Get("Content-Type"); got != laravelopenapibuilder.OpenAPIJSONContentType {
		t.Fatalf("HTTP Content-Type = %q", got)
	}
	if got := httpResp.Header.Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("HTTP Cache-Control = %q", got)
	}
	assertValidOAS31(t, string(body))
}
