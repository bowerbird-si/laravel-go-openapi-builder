package laravelopenapibuilder_test

import (
	"fmt"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
	"github.com/bowerbird-si/laravel-go-openapi-builder/laravelopenapibuilder"
)

type newBook struct {
	Title string `json:"title" openapi:"minLength=1"`
}

func (newBook) OpenAPISchemaName() string { return "NewBook" }

type book struct {
	ID    uint64 `json:"id"`
	Title string `json:"title"`
}

func (book) OpenAPISchemaName() string { return "Book" }

func ExampleImportRoutes() {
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

	inputRef, err := openapibuilder.RegisterSchema[newBook](doc)
	if err != nil {
		panic(err)
	}
	bookRef, err := openapibuilder.RegisterSchema[book](doc)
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
	// Output: OpenAPI 3.1.0 | 2 Laravel operations | 2 schemas | 886 JSON bytes
}
