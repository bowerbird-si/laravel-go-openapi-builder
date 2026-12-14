package laravelopenapibuilder_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.laravel.com/routing"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
	"github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder"
)

func TestCookbookRecipes(t *testing.T) {
	t.Run("mountSpec", func(t *testing.T) {
		router := routing.New()
		doc := openapibuilder.NewDocument("Library", "1.0").
			AddRoute(openapibuilder.MethodGet, "/api/books/{id}", "Books", "Find a book")
		if err := laravelopenapibuilder.ServeOpenAPIJSON(router, "/openapi.json", doc); err != nil {
			t.Fatalf("ServeOpenAPIJSON: %v", err)
		}
		if len(router.Routes()) != 1 {
			t.Fatalf("routes = %d, want 1", len(router.Routes()))
		}
	})

	t.Run("authenticatedSpec", func(t *testing.T) {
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
		raw, err := doc.ToJSON()
		if err != nil {
			t.Fatalf("ToJSON: %v", err)
		}
		assertValidOAS31(t, raw)
	})

	t.Run("preserveCustom", func(t *testing.T) {
		router := routing.New()
		router.Get("/api/books", okHandler("books"))
		router.Post("/api/books", okHandler("created"))
		router.Get("/api/internal", okHandler("internal"))

		doc := openapibuilder.NewDocument("Library", "1.0").
			AddRoute(openapibuilder.MethodGet, "/api/books", "Books", "Custom list summary")

		count, err := laravelopenapibuilder.ImportRoutes(
			doc,
			router,
			laravelopenapibuilder.NewRouteImportOptions().
				WithPrefix("/api").
				ExcludePrefix("/api/internal").
				WithDefaultTag("API"),
		)
		if err != nil {
			t.Fatalf("ImportRoutes: %v", err)
		}
		if count != 1 {
			t.Fatalf("count = %d, want 1", count)
		}
		if doc.Operation(openapibuilder.MethodGet, "/api/books").Summary != "Custom list summary" {
			t.Fatalf("custom summary lost")
		}
		raw, err := doc.ToJSON()
		if err != nil {
			t.Fatalf("ToJSON: %v", err)
		}
		assertValidOAS31(t, raw)
	})

	t.Run("standaloneMux", func(t *testing.T) {
		type book struct {
			ID    uint64 `json:"id"`
			Title string `json:"title" openapi:"minLength=1"`
		}
		doc := openapibuilder.NewDocument("Library", "1.0")
		bookRef, err := openapibuilder.RegisterSchema[book](doc)
		if err != nil {
			t.Fatalf("RegisterSchema: %v", err)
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
			t.Fatalf("Handler: %v", err)
		}
		mux := http.NewServeMux()
		mux.Handle("/openapi.json", handler)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		assertValidOAS31(t, rec.Body.String())
	})
}
