package openapibuilder_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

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

func ExampleNewContact() {
	contact := openapibuilder.NewContact().
		WithName("API Support").
		WithURL("https://api.example.com/support")
	fmt.Println(contact.Name, contact.URL)
	// Output: API Support https://api.example.com/support
}

func ExampleNewLicense() {
	license := openapibuilder.NewLicense("MIT").WithIdentifier("MIT")
	fmt.Println(license.Name, license.Identifier)
	// Output: MIT MIT
}

func ExampleNewServer() {
	server := openapibuilder.NewServer("https://api.example.com").
		WithDescription("Production")
	fmt.Println(server.URL, server.Description)
	// Output: https://api.example.com Production
}

func ExampleNewTag() {
	tag := openapibuilder.NewTag("Books").WithDescription("Catalog endpoints")
	fmt.Println(tag.Name, tag.Description)
	// Output: Books Catalog endpoints
}

func ExampleBearerJWT() {
	out, err := json.Marshal(openapibuilder.BearerJWT())
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
	// Output: {"type":"http","scheme":"bearer","bearerFormat":"JWT"}
}

func ExampleNewOperation() {
	op := openapibuilder.NewOperation().
		WithOperationID("listBooks").
		WithSummary("List books").
		WithResponse("200", openapibuilder.NewResponse("OK"))
	fmt.Println(op.OperationID, op.Summary, len(op.Responses))
	// Output: listBooks List books 1
}

func ExampleNewParameter() {
	param := openapibuilder.NewParameter(
		"page",
		openapibuilder.ParameterInQuery,
		openapibuilder.InlineSchema(map[string]any{"type": "integer"}),
	)
	fmt.Println(param.Name, param.Location)
	// Output: page query
}

func ExampleNewResponse() {
	resp := openapibuilder.NewResponse("No Content")
	fmt.Println(resp.Description)
	// Output: No Content
}

func ExampleDocument_Handler() {
	doc := openapibuilder.NewDocument("Library", "1.0")
	handler, err := doc.Handler()
	if err != nil {
		panic(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	handler.ServeHTTP(rec, req)
	fmt.Println(rec.Code, rec.Header().Get("Content-Type"))
	// Output: 200 application/openapi+json; charset=utf-8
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
