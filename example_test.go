package openapibuilder_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-openapi-builder"
)

type bookPayload struct {
	ID    uint64 `json:"id" openapi:"description=Unique book identifier"`
	Title string `json:"title" openapi:"minLength=1,description=Book title"`
}

// The quick start: the README shows this example, and CI runs it.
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

func ExampleNewInfo() {
	info := openapibuilder.NewInfo("Books", "1.0")
	fmt.Println(info.Title, info.Version)
	// Output: Books 1.0
}

func ExampleRegisterSchema() {
	doc := openapibuilder.NewDocument("Library", "1.0")
	name, err := openapibuilder.RegisterSchema[bookPayload](doc)
	if err != nil {
		panic(err)
	}
	fmt.Println(name)
	// Output: bookPayload
}
