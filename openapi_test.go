package openapibuilder_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-openapi-builder"
)

func baseDoc() *openapibuilder.Document {
	return openapibuilder.NewDocument("Library", "1.0")
}

func okOp() *openapibuilder.Operation {
	return openapibuilder.NewOperation().WithResponse("200", openapibuilder.NewResponse("OK"))
}

func stringSchemaRef() openapibuilder.SchemaRef {
	return openapibuilder.InlineSchema(map[string]any{"type": "string"})
}

func mustUnmarshal(t *testing.T, raw string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("json.Unmarshal: %v\n%s", err, raw)
	}
	return out
}

func TestBuildsOpenAPI31(t *testing.T) {
	doc := baseDoc().
		WithSummary("Catalog API").
		WithDescription("A public library catalog").
		WithTermsOfService("https://example.com/terms").
		WithContact(openapibuilder.NewContact().WithName("Support").WithURL("https://example.com/help")).
		WithLicense(openapibuilder.NewLicense("MIT").WithIdentifier("MIT")).
		AddServer(openapibuilder.NewServer("https://example.com").WithDescription("Production")).
		AddTag(openapibuilder.NewTag("Books").WithDescription("The book catalog")).
		AddSchema("Book", map[string]any{"type": "object"}).
		AddSecurityScheme("bearer", openapibuilder.BearerJWT().WithDescription("An API token")).
		AddSecurityScheme("basic", openapibuilder.HTTPBasic()).
		AddSecurityScheme("headerKey", openapibuilder.APIKeyHeader("X-Key")).
		AddSecurityScheme("queryKey", openapibuilder.APIKeyQuery("key")).
		AddSecurityScheme("cookieKey", openapibuilder.APIKeyCookie("key")).
		AddDefaultSecurity("bearer").
		AddOperation(
			openapibuilder.MethodPost,
			"/books",
			openapibuilder.NewOperation().
				WithOperationID("createBook").
				WithTag("Books").
				WithSummary("Add a book").
				WithDescription("Adds a title to the catalog.").
				WithParameter(
					openapibuilder.NewParameter("dry_run", openapibuilder.ParameterInQuery, stringSchemaRef()).
						WithDescription("Preview the write").
						WithRequired(true),
				).
				WithParameter(openapibuilder.NewParameter("X-Source", openapibuilder.ParameterInHeader, stringSchemaRef())).
				WithParameter(openapibuilder.NewParameter("locale", openapibuilder.ParameterInCookie, stringSchemaRef())).
				WithRequestBody(
					openapibuilder.JSONRequestBodyRef("Book").
						WithRequired(true).
						WithDescription("New book"),
				).
				WithResponse(
					"201",
					openapibuilder.JSONResponseRef("Created", "Book").WithHeader(
						"Location",
						openapibuilder.NewHeader(stringSchemaRef()).
							WithDescription("Book URL").
							WithRequired(true),
					),
				).
				WithSecurity("headerKey"),
		).
		AddRoute(openapibuilder.MethodGet, "/books/{id}", "Books", "Find a book")

	pretty, err := doc.ToJSONPretty()
	if err != nil {
		t.Fatalf("ToJSONPretty: %v", err)
	}
	assertValidOpenAPI31(t, pretty)
	if !strings.Contains(pretty, "\n") {
		t.Fatalf("expected pretty JSON to contain newlines")
	}

	value := mustUnmarshal(t, pretty)
	if value["openapi"] != "3.1.0" {
		t.Fatalf("openapi = %v, want 3.1.0", value["openapi"])
	}

	wantInfo := map[string]any{
		"title":          "Library",
		"version":        "1.0",
		"summary":        "Catalog API",
		"description":    "A public library catalog",
		"termsOfService": "https://example.com/terms",
		"contact":        map[string]any{"name": "Support", "url": "https://example.com/help"},
		"license":        map[string]any{"name": "MIT", "identifier": "MIT"},
	}
	if !reflect.DeepEqual(value["info"], wantInfo) {
		t.Fatalf("info mismatch:\ngot:  %#v\nwant: %#v", value["info"], wantInfo)
	}

	wantServers := []any{map[string]any{"url": "https://example.com", "description": "Production"}}
	if !reflect.DeepEqual(value["servers"], wantServers) {
		t.Fatalf("servers mismatch:\ngot:  %#v\nwant: %#v", value["servers"], wantServers)
	}

	wantTags := []any{map[string]any{"name": "Books", "description": "The book catalog"}}
	if !reflect.DeepEqual(value["tags"], wantTags) {
		t.Fatalf("tags mismatch:\ngot:  %#v\nwant: %#v", value["tags"], wantTags)
	}

	wantSec := []any{map[string]any{"bearer": []any{}}}
	if !reflect.DeepEqual(value["security"], wantSec) {
		t.Fatalf("security mismatch:\ngot:  %#v\nwant: %#v", value["security"], wantSec)
	}

	comps := value["components"].(map[string]any)
	wantSchemes := map[string]any{
		"basic":     map[string]any{"type": "http", "scheme": "basic"},
		"bearer":    map[string]any{"type": "http", "scheme": "bearer", "bearerFormat": "JWT", "description": "An API token"},
		"headerKey": map[string]any{"type": "apiKey", "in": "header", "name": "X-Key"},
		"queryKey":  map[string]any{"type": "apiKey", "in": "query", "name": "key"},
		"cookieKey": map[string]any{"type": "apiKey", "in": "cookie", "name": "key"},
	}
	if !reflect.DeepEqual(comps["securitySchemes"], wantSchemes) {
		t.Fatalf("securitySchemes mismatch:\ngot:  %#v\nwant: %#v", comps["securitySchemes"], wantSchemes)
	}

	paths := value["paths"].(map[string]any)
	post := paths["/books"].(map[string]any)["post"].(map[string]any)
	if post["operationId"] != "createBook" {
		t.Fatalf("operationId = %v, want createBook", post["operationId"])
	}
	if !reflect.DeepEqual(post["security"], []any{map[string]any{"headerKey": []any{}}}) {
		t.Fatalf("post security = %#v", post["security"])
	}
	params := post["parameters"].([]any)
	if params[0].(map[string]any)["in"] != "query" ||
		params[1].(map[string]any)["in"] != "header" ||
		params[2].(map[string]any)["in"] != "cookie" {
		t.Fatalf("unexpected parameter locations: %#v", params)
	}
	reqBody := post["requestBody"].(map[string]any)
	if reqBody["required"] != true {
		t.Fatalf("requestBody.required = %v, want true", reqBody["required"])
	}
	reqSchema := reqBody["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	if reqSchema["$ref"] != "#/components/schemas/Book" {
		t.Fatalf("requestBody schema ref = %v", reqSchema["$ref"])
	}

	resp201 := post["responses"].(map[string]any)["201"].(map[string]any)
	if resp201["headers"].(map[string]any)["Location"].(map[string]any)["required"] != true {
		t.Fatalf("Location header required != true")
	}
	respSchema := resp201["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
	if respSchema["$ref"] != "#/components/schemas/Book" {
		t.Fatalf("response schema ref = %v", respSchema["$ref"])
	}

	get := paths["/books/{id}"].(map[string]any)["get"].(map[string]any)
	if get["summary"] != "Find a book" {
		t.Fatalf("get summary = %v", get["summary"])
	}
	wantGetParams := []any{map[string]any{
		"name":     "id",
		"in":       "path",
		"required": true,
		"schema":   map[string]any{"type": "string"},
	}}
	if !reflect.DeepEqual(get["parameters"], wantGetParams) {
		t.Fatalf("get parameters = %#v, want %#v", get["parameters"], wantGetParams)
	}
	if !reflect.DeepEqual(get["responses"], map[string]any{"200": map[string]any{"description": "OK"}}) {
		t.Fatalf("get responses = %#v", get["responses"])
	}
	if _, hasSec := get["security"]; hasSec {
		t.Fatalf("expected get operation to omit inherited security")
	}
}

// TestGoldenCompactJSONMatchesRust verifies exact byte-for-byte golden JSON
// parity with laravel-rust-openapi-builder v0.1.0.
func TestGoldenCompactJSONMatchesRust(t *testing.T) {
	emptyJSON, err := baseDoc().ToJSON()
	if err != nil {
		t.Fatalf("ToJSON empty: %v", err)
	}
	assertValidOpenAPI31(t, emptyJSON)
	const wantEmpty = `{"openapi":"3.1.0","info":{"title":"Library","version":"1.0"},"paths":{}}`
	if emptyJSON != wantEmpty {
		t.Fatalf("empty JSON mismatch:\ngot:  %s\nwant: %s", emptyJSON, wantEmpty)
	}

	first := baseDoc().
		AddOperation(openapibuilder.MethodGet, "/z", okOp()).
		AddOperation(openapibuilder.MethodGet, "/a", okOp()).
		AddSchema("Z", true).
		AddSchema("A", false)
	second := baseDoc().
		AddOperation(openapibuilder.MethodGet, "/a", okOp()).
		AddOperation(openapibuilder.MethodGet, "/z", okOp()).
		AddSchema("A", false).
		AddSchema("Z", true)

	firstJSON, err := first.ToJSON()
	if err != nil {
		t.Fatalf("first.ToJSON: %v", err)
	}
	secondJSON, err := second.ToJSON()
	if err != nil {
		t.Fatalf("second.ToJSON: %v", err)
	}
	if firstJSON != secondJSON {
		t.Fatalf("nondeterministic output:\nfirst:  %s\nsecond: %s", firstJSON, secondJSON)
	}
	const wantOrdered = `{"openapi":"3.1.0","info":{"title":"Library","version":"1.0"},"paths":{"/a":{"get":{"responses":{"200":{"description":"OK"}}}},"/z":{"get":{"responses":{"200":{"description":"OK"}}}}},"components":{"schemas":{"A":false,"Z":true}}}`
	if firstJSON != wantOrdered {
		t.Fatalf("ordered JSON mismatch:\ngot:  %s\nwant: %s", firstJSON, wantOrdered)
	}
	assertValidOpenAPI31(t, firstJSON)
}

func TestSharedPathParametersAndOperationOverrides(t *testing.T) {
	doc := baseDoc().AddOperation(openapibuilder.MethodGet, "/book-{id}", okOp().NoSecurity())
	doc.Paths["/book-{id}"].WithParameter(openapibuilder.PathParameter("id", stringSchemaRef()))

	prev := doc.InsertOperation(
		openapibuilder.MethodTrace,
		"/book-{id}",
		okOp().WithParameter(openapibuilder.PathParameter("id", openapibuilder.InlineSchema(true))),
	)
	if prev != nil {
		t.Fatalf("expected first Trace insert to return nil, got %v", prev)
	}
	prev = doc.InsertOperation(openapibuilder.MethodTrace, "/book-{id}", okOp())
	if prev == nil {
		t.Fatalf("expected second Trace insert to return previous operation")
	}

	raw, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, raw)

	parsed := mustUnmarshal(t, raw)
	pathObj := parsed["paths"].(map[string]any)["/book-{id}"].(map[string]any)
	if pathObj["parameters"].([]any)[0].(map[string]any)["name"] != "id" {
		t.Fatalf("missing shared path parameter")
	}
	if !reflect.DeepEqual(pathObj["get"].(map[string]any)["security"], []any{}) {
		t.Fatalf("expected explicit empty security array, got %#v", pathObj["get"].(map[string]any)["security"])
	}

	doc.Paths["/items/{id}"] = openapibuilder.NewPathItem().
		WithParameter(openapibuilder.PathParameter("id", stringSchemaRef()))
	if err := doc.Validate(); err != nil {
		t.Fatalf("Validate with path-only parameters: %v", err)
	}
	raw2, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON with path-only parameters: %v", err)
	}
	assertValidOpenAPI31(t, raw2)
}

func TestParsesSupportedHTTPMethods(t *testing.T) {
	cases := []struct {
		name   string
		method openapibuilder.HTTPMethod
	}{
		{"get", openapibuilder.MethodGet},
		{"post", openapibuilder.MethodPost},
		{"put", openapibuilder.MethodPut},
		{"patch", openapibuilder.MethodPatch},
		{"delete", openapibuilder.MethodDelete},
		{"head", openapibuilder.MethodHead},
		{"options", openapibuilder.MethodOptions},
		{"trace", openapibuilder.MethodTrace},
	}
	for _, tc := range cases {
		got, err := openapibuilder.ParseHTTPMethod(strings.ToUpper(tc.name))
		if err != nil {
			t.Fatalf("ParseHTTPMethod(%q): %v", tc.name, err)
		}
		if got != tc.method || got.String() != tc.name {
			t.Fatalf("got %q (%s), want %q", got, got.String(), tc.name)
		}
	}
	if _, err := openapibuilder.ParseHTTPMethod("CONNECT"); !errors.Is(err, openapibuilder.ErrUnsupportedMethod) {
		t.Fatalf("CONNECT err = %v, want ErrUnsupportedMethod", err)
	}
}

func TestRejectsEmptyMetadataAndGuardsSerializers(t *testing.T) {
	var nilDoc *openapibuilder.Document
	if err := nilDoc.Validate(); !errors.Is(err, openapibuilder.ErrNilDocument) {
		t.Fatalf("nil Validate = %v, want ErrNilDocument", err)
	}

	doc := openapibuilder.NewDocument(" \t", "1.0")
	if err := doc.Validate(); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("Validate = %v, want ErrEmptyTitle", err)
	}
	if _, err := doc.ToJSON(); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("ToJSON = %v, want ErrEmptyTitle", err)
	}
	if _, err := doc.ToJSONPretty(); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("ToJSONPretty = %v, want ErrEmptyTitle", err)
	}
	if err := openapibuilder.NewDocument("Books", " \n").Validate(); !errors.Is(err, openapibuilder.ErrEmptyVersion) {
		t.Fatalf("empty version err = %v, want ErrEmptyVersion", err)
	}

	badLic := baseDoc()
	badLic.Info.License = &openapibuilder.License{Name: "MIT", Identifier: "MIT", URL: "https://example.com/license"}
	if err := badLic.Validate(); !errors.Is(err, openapibuilder.ErrInvalidLicense) {
		t.Fatalf("mutually exclusive license err = %v, want ErrInvalidLicense", err)
	}

	lic := openapibuilder.NewLicense("MIT").WithIdentifier("MIT").WithURL("https://example.com/license")
	if lic.Identifier != "" || lic.URL != "https://example.com/license" {
		t.Fatalf("WithURL should clear Identifier: %+v", lic)
	}
}

func TestRejectsInvalidPathTemplates(t *testing.T) {
	invalidPaths := []string{
		"books",
		"/has space",
		"/bad\x7f",
		"/books?a=1",
		"/books#x",
		"/{",
		"/}",
		"/{}",
		"/{{id}}",
		"/{id/name}",
	}
	for _, path := range invalidPaths {
		doc := baseDoc().AddOperation(openapibuilder.MethodGet, path, okOp())
		if err := doc.Validate(); !errors.Is(err, openapibuilder.ErrInvalidPath) {
			t.Fatalf("path %q err = %v, want ErrInvalidPath", path, err)
		}
	}

	repeated := baseDoc().AddRoute(openapibuilder.MethodGet, "/{id}/books/{id}", "Books", "Find")
	if err := repeated.Validate(); !errors.Is(err, openapibuilder.ErrDuplicatePathTemplateParameter) {
		t.Fatalf("repeated param err = %v, want ErrDuplicatePathTemplateParameter", err)
	}

	equivalent := baseDoc().
		AddRoute(openapibuilder.MethodGet, "/{id}/books", "Books", "Find").
		AddRoute(openapibuilder.MethodPost, "/{slug}/books", "Books", "Add")
	if err := equivalent.Validate(); !errors.Is(err, openapibuilder.ErrConflictingPaths) {
		t.Fatalf("conflicting paths err = %v, want ErrConflictingPaths", err)
	}
}

func TestRejectsMissingExtraOptionalAndDuplicateParameters(t *testing.T) {
	query := openapibuilder.NewParameter("id", openapibuilder.ParameterInQuery, stringSchemaRef())
	pathParam := openapibuilder.PathParameter("id", stringSchemaRef())

	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/{id}", okOp().WithParameter(query)).Validate(); !errors.Is(err, openapibuilder.ErrMissingPathParameter) {
		t.Fatalf("missing path param err = %v", err)
	}
	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", okOp().WithParameter(pathParam)).Validate(); !errors.Is(err, openapibuilder.ErrExtraPathParameter) {
		t.Fatalf("extra path param err = %v", err)
	}
	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/{id}", okOp().WithParameter(pathParam.WithRequired(false))).Validate(); !errors.Is(err, openapibuilder.ErrOptionalPathParameter) {
		t.Fatalf("optional path param err = %v", err)
	}
	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/{id}", okOp().WithParameter(pathParam).WithParameter(pathParam)).Validate(); !errors.Is(err, openapibuilder.ErrDuplicateParameter) {
		t.Fatalf("duplicate param err = %v", err)
	}
	badLoc := openapibuilder.Parameter{Name: "x", Location: "body", Schema: stringSchemaRef()}
	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", okOp().WithParameter(badLoc)).Validate(); !errors.Is(err, openapibuilder.ErrInvalidParameterLocation) {
		t.Fatalf("invalid location err = %v", err)
	}
}

func TestValidatesOperationsAndResponseKeys(t *testing.T) {
	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", openapibuilder.NewOperation()).Validate(); !errors.Is(err, openapibuilder.ErrEmptyResponses) {
		t.Fatalf("empty responses err = %v", err)
	}

	for _, status := range []string{"99", "099", "+200", "20X", "600", "2xx", "6XX", "Default", "200 "} {
		bad := baseDoc().AddOperation(
			openapibuilder.MethodGet,
			"/books",
			openapibuilder.NewOperation().WithResponse(status, openapibuilder.NewResponse("Example")),
		)
		if err := bad.Validate(); !errors.Is(err, openapibuilder.ErrInvalidStatusCode) {
			t.Fatalf("status %q err = %v, want ErrInvalidStatusCode", status, err)
		}
	}

	all := okOp()
	for _, key := range []string{"100", "599", "default", "1XX", "2XX", "3XX", "4XX", "5XX"} {
		all.WithResponse(key, openapibuilder.NewResponse("Example"))
	}
	validStatusesDoc := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", all)
	raw, err := validStatusesDoc.ToJSON()
	if err != nil {
		t.Fatalf("valid statuses err: %v", err)
	}
	assertValidOpenAPI31(t, raw)

	dup := baseDoc().
		AddOperation(openapibuilder.MethodGet, "/books", okOp().WithOperationID("repeated")).
		AddOperation(openapibuilder.MethodPost, "/other", okOp().WithOperationID("repeated"))
	if err := dup.Validate(); !errors.Is(err, openapibuilder.ErrDuplicateOperationID) {
		t.Fatalf("duplicate operationId err = %v", err)
	}

	emptyBody := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", okOp().WithRequestBody(&openapibuilder.RequestBody{}))
	if err := emptyBody.Validate(); !errors.Is(err, openapibuilder.ErrEmptyRequestContent) {
		t.Fatalf("empty requestBody err = %v", err)
	}
}

func TestValidatesSchemaReferencesInEachPosition(t *testing.T) {
	missing := openapibuilder.RefSchema("Missing")
	ops := []*openapibuilder.Operation{
		okOp().WithParameter(openapibuilder.NewParameter("q", openapibuilder.ParameterInQuery, missing)),
		okOp().WithRequestBody(openapibuilder.JSONRequestBodyRef("Missing")),
		okOp().WithResponse("400", openapibuilder.JSONResponseRef("Problem", "Missing")),
		okOp().WithResponse("200", openapibuilder.NewResponse("OK").WithHeader("Location", openapibuilder.NewHeader(missing))),
	}
	for i, op := range ops {
		if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", op).Validate(); !errors.Is(err, openapibuilder.ErrDanglingSchemaRef) {
			t.Fatalf("case %d err = %v, want ErrDanglingSchemaRef", i, err)
		}
	}

	shared := baseDoc().AddOperation(openapibuilder.MethodGet, "/{id}", okOp())
	shared.Paths["/{id}"].WithParameter(openapibuilder.PathParameter("id", missing))
	if err := shared.Validate(); !errors.Is(err, openapibuilder.ErrDanglingSchemaRef) {
		t.Fatalf("shared param ref err = %v", err)
	}

	nested := func(ref string) map[string]any {
		return map[string]any{"properties": map[string]any{"items": map[string]any{"items": map[string]any{"$ref": ref}}}}
	}
	broken := baseDoc().AddSchema("Books", nested("#/components/schemas/Missing"))
	if err := broken.Validate(); !errors.Is(err, openapibuilder.ErrDanglingSchemaRef) {
		t.Fatalf("nested ref err = %v", err)
	}

	leaf := map[string]any{
		"type":                 "object",
		"properties":           map[string]any{"id": map[string]any{"type": "integer"}},
		"additionalProperties": false,
	}
	nonSchemaRef := baseDoc().
		AddSchema("Book", leaf).
		AddSchema("Bad", map[string]any{"$ref": "#/components/schemas/Book/type"})
	if err := nonSchemaRef.Validate(); !errors.Is(err, openapibuilder.ErrDanglingSchemaRef) {
		t.Fatalf("non-schema ref err = %v", err)
	}

	valid := baseDoc().
		AddSchema("Book", leaf).
		AddSchema("Books", nested("#/components/schemas/%42ook/properties/id")).
		AddSchema("BoolTarget", map[string]any{"$ref": "#/components/schemas/Book/additionalProperties"}).
		AddSchema("Example", map[string]any{"examples": []any{map[string]any{"$ref": "#/components/schemas/Literal"}}}).
		AddSchema("Remote", map[string]any{"$ref": "https://example.com/schema.json"}).
		AddOperation(
			openapibuilder.MethodGet,
			"/example",
			okOp().WithResponse(
				"200",
				openapibuilder.NewResponse("Example").WithContent(
					"application/json",
					openapibuilder.MediaTypeRef("Book").WithExample(map[string]any{"$ref": "#/components/schemas/Literal"}),
				),
			),
		)

	raw, err := valid.ToJSON()
	if err != nil {
		t.Fatalf("valid refs err: %v", err)
	}
	assertValidOpenAPI31(t, raw)
}

func TestValidatesSecurityRequirementsAndComponentNames(t *testing.T) {
	if err := baseDoc().AddDefaultSecurity("token").Validate(); !errors.Is(err, openapibuilder.ErrMissingSecurityScheme) {
		t.Fatalf("default security err = %v", err)
	}
	if err := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", okOp().WithSecurity("token")).Validate(); !errors.Is(err, openapibuilder.ErrMissingSecurityScheme) {
		t.Fatalf("operation security err = %v", err)
	}
	if err := baseDoc().AddSchema("invalid/name", true).Validate(); !errors.Is(err, openapibuilder.ErrInvalidComponentName) {
		t.Fatalf("invalid component name err = %v", err)
	}
	if err := baseDoc().AddSecurityScheme("bad", openapibuilder.SecurityScheme{}).Validate(); !errors.Is(err, openapibuilder.ErrInvalidSecurityScheme) {
		t.Fatalf("zero security scheme err = %v", err)
	}
}

func TestMediaTypeZeroValueExamplesPreserved(t *testing.T) {
	doc := baseDoc().AddOperation(
		openapibuilder.MethodGet,
		"/flag",
		openapibuilder.NewOperation().WithResponse(
			"200",
			openapibuilder.NewResponse("Flag").WithContent(
				"application/json",
				openapibuilder.NewMediaType(openapibuilder.InlineSchema(map[string]any{"type": "boolean"})).WithExample(false),
			),
		),
	)
	raw, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, raw)
	if !strings.Contains(raw, `"example":false`) {
		t.Fatalf("expected false example to be serialized: %s", raw)
	}
}

func TestCoreHTTPHandler(t *testing.T) {
	if _, err := openapibuilder.NewDocument("", "1.0").Handler(); !errors.Is(err, openapibuilder.ErrEmptyTitle) {
		t.Fatalf("invalid doc Handler err = %v", err)
	}

	doc := baseDoc().AddRoute(openapibuilder.MethodGet, "/books/{id}", "Books", "Find a book")
	h, err := doc.Handler()
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != openapibuilder.OpenAPIJSONContentType {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "public, max-age=300" {
		t.Fatalf("Cache-Control = %q", got)
	}
	assertValidOpenAPI31(t, rec.Body.String())

	headRec := httptest.NewRecorder()
	h.ServeHTTP(headRec, httptest.NewRequest(http.MethodHead, "/openapi.json", nil))
	if headRec.Code != http.StatusOK || headRec.Body.Len() != 0 {
		t.Fatalf("HEAD status=%d bodyLen=%d", headRec.Code, headRec.Body.Len())
	}

	postRec := httptest.NewRecorder()
	h.ServeHTTP(postRec, httptest.NewRequest(http.MethodPost, "/openapi.json", nil))
	if postRec.Code != http.StatusMethodNotAllowed || postRec.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("POST status=%d Allow=%q", postRec.Code, postRec.Header().Get("Allow"))
	}
}

func TestValidatorRejectsNilItemsTypedMapRefsBadArrayIndicesAndRespectsEmbeddedID(t *testing.T) {
	nilPathDoc := baseDoc()
	nilPathDoc.Paths["/books"] = nil
	if err := nilPathDoc.Validate(); !errors.Is(err, openapibuilder.ErrInvalidPath) {
		t.Fatalf("nil PathItem err = %v, want ErrInvalidPath", err)
	}

	nilRespDoc := baseDoc().AddOperation(openapibuilder.MethodGet, "/books", openapibuilder.NewOperation().WithResponse("200", nil))
	if err := nilRespDoc.Validate(); !errors.Is(err, openapibuilder.ErrEmptyResponses) {
		t.Fatalf("nil Response err = %v, want ErrEmptyResponses", err)
	}

	// Dangling $ref inside a typed Go map[string]string must be caught.
	typedMapRef := baseDoc().AddSchema("Broken", map[string]string{"$ref": "#/components/schemas/Missing"})
	if err := typedMapRef.Validate(); !errors.Is(err, openapibuilder.ErrDanglingSchemaRef) {
		t.Fatalf("typed map dangling $ref err = %v, want ErrDanglingSchemaRef", err)
	}

	// Non-object/non-bool root or nested schema must be rejected.
	nonSchema := baseDoc().AddSchema("Bad", "not-a-schema")
	if err := nonSchema.Validate(); !errors.Is(err, openapibuilder.ErrInvalidSchemaType) {
		t.Fatalf("non-schema value err = %v, want ErrInvalidSchemaType", err)
	}
	badNested := baseDoc().AddSchema("BadNested", map[string]any{
		"type":       "object",
		"properties": map[string]any{"x": 1},
	})
	if err := badNested.Validate(); !errors.Is(err, openapibuilder.ErrInvalidSchemaType) {
		t.Fatalf("bad nested schema err = %v, want ErrInvalidSchemaType", err)
	}

	// RFC 6901 array indices must reject leading zeros and sign prefixes.
	arrSchema := map[string]any{
		"type":        "array",
		"prefixItems": []any{map[string]any{"type": "string"}, map[string]any{"type": "integer"}},
	}
	for _, badIdx := range []string{"01", "+1", "-0"} {
		badArrRef := baseDoc().
			AddSchema("Tuple", arrSchema).
			AddSchema("BadIdx", map[string]any{"$ref": "#/components/schemas/Tuple/prefixItems/" + badIdx})
		if err := badArrRef.Validate(); !errors.Is(err, openapibuilder.ErrDanglingSchemaRef) {
			t.Fatalf("array index %q err = %v, want ErrDanglingSchemaRef", badIdx, err)
		}
	}
	goodArrRef := baseDoc().
		AddSchema("Tuple", arrSchema).
		AddSchema("GoodIdx", map[string]any{"$ref": "#/components/schemas/Tuple/prefixItems/0"})
	if err := goodArrRef.Validate(); err != nil {
		t.Fatalf("valid array index 0 err = %v", err)
	}

	// Embedded $id resource keeps its own fragment resolution scope.
	embeddedID := baseDoc().AddSchema("Embedded", map[string]any{
		"$id": "https://example.com/schemas/embedded.json",
		"properties": map[string]any{
			"local": map[string]any{"$ref": "#/components/schemas/LocalOnly"},
		},
	})
	raw, err := embeddedID.ToJSON()
	if err != nil {
		t.Fatalf("embedded $id ToJSON err = %v", err)
	}
	assertValidOpenAPI31(t, raw)
}
