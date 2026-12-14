package openapibuilder_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-openapi-builder"
)

type testLibrary struct {
	Books    []testBook `json:"books"`
	Featured *testBook  `json:"featured,omitempty"`
}

func (testLibrary) OpenAPISchemaName() string { return "Library" }

type testBook struct {
	Title  string     `json:"title" openapi:"minLength=1,maxLength=200,description=Book title\\, required"`
	Format testFormat `json:"format"`
}

func (testBook) OpenAPISchemaName() string { return "Book" }

type testFormat string

func (testFormat) OpenAPISchemaName() string { return "Format" }

func (testFormat) OpenAPISchema() any {
	return map[string]any{
		"oneOf": []any{
			map[string]any{"const": "Text"},
			map[string]any{
				"type": "object",
				"properties": map[string]any{
					"Audio": map[string]any{
						"type":       "object",
						"properties": map[string]any{"minutes": map[string]any{"type": "integer", "minimum": 0}},
						"required":   []any{"minutes"},
					},
				},
				"required": []any{"Audio"},
			},
		},
	}
}

type testTree struct {
	Children []testTree `json:"children"`
}

func (testTree) OpenAPISchemaName() string { return "Tree" }

func TestDerivesNestedStructsSlicesPointersAndCustomSchemas(t *testing.T) {
	doc := openapibuilder.NewDocument("Library", "1.0")
	name, err := openapibuilder.RegisterSchema[testLibrary](doc)
	if err != nil {
		t.Fatalf("RegisterSchema: %v", err)
	}
	if name != "Library" {
		t.Fatalf("name = %q, want Library", name)
	}

	schemas := doc.Components.Schemas
	lib := schemas["Library"].(map[string]any)
	props := lib["properties"].(map[string]any)
	booksItems := props["books"].(map[string]any)["items"].(map[string]any)
	if booksItems["$ref"] != "#/components/schemas/Book" {
		t.Fatalf("books items ref = %v", booksItems["$ref"])
	}
	featuredAnyOf := props["featured"].(map[string]any)["anyOf"].([]any)
	if featuredAnyOf[0].(map[string]any)["$ref"] != "#/components/schemas/Book" {
		t.Fatalf("featured anyOf[0] = %#v", featuredAnyOf[0])
	}
	if featuredAnyOf[1].(map[string]any)["type"] != "null" {
		t.Fatalf("featured anyOf[1] = %#v", featuredAnyOf[1])
	}
	if !reflect.DeepEqual(lib["required"], []string{"books"}) {
		t.Fatalf("Library required = %#v, want [books]", lib["required"])
	}

	book := schemas["Book"].(map[string]any)
	bookProps := book["properties"].(map[string]any)
	if bookProps["format"].(map[string]any)["$ref"] != "#/components/schemas/Format" {
		t.Fatalf("Book.format ref = %v", bookProps["format"])
	}
	titleProp := bookProps["title"].(map[string]any)
	if titleProp["description"] != "Book title, required" {
		t.Fatalf("escaped comma description = %q", titleProp["description"])
	}
	formatSchema := schemas["Format"].(map[string]any)
	if _, ok := formatSchema["oneOf"].([]any); !ok {
		t.Fatalf("expected Format.oneOf array, got %#v", formatSchema)
	}

	doc.AddOperation(
		openapibuilder.MethodPost,
		"/library",
		openapibuilder.NewOperation().
			WithRequestBody(openapibuilder.JSONRequestBodyRef(name)).
			WithResponse("201", openapibuilder.JSONResponseRef("Created", name)),
	)

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	if strings.Contains(out, `"$defs"`) || strings.Contains(out, `"$schema"`) {
		t.Fatalf("unexpected $defs or $schema in output: %s", out)
	}
	assertValidOpenAPI31(t, out)
}

func TestResolvesRootAndNestedCollisionsAndRecursiveRefs(t *testing.T) {
	doc := openapibuilder.NewDocument("Library", "1.0").
		AddSchema("Library", map[string]any{"type": "string"}).
		AddSchema("Book", map[string]any{"type": "integer"}).
		AddSchema("Book_2", map[string]any{"type": "boolean"})

	name, err := openapibuilder.RegisterSchemaNamed[testLibrary](doc, "Library")
	if err != nil {
		t.Fatalf("RegisterSchemaNamed Library: %v", err)
	}
	if name != "Library_2" {
		t.Fatalf("name = %q, want Library_2", name)
	}

	lib2 := doc.Components.Schemas["Library_2"].(map[string]any)
	ref := lib2["properties"].(map[string]any)["books"].(map[string]any)["items"].(map[string]any)["$ref"]
	if ref != "#/components/schemas/Book_3" {
		t.Fatalf("Book ref = %v, want #/components/schemas/Book_3", ref)
	}
	if !reflect.DeepEqual(doc.Components.Schemas["Book"], map[string]any{"type": "integer"}) {
		t.Fatalf("existing Book schema was overwritten: %#v", doc.Components.Schemas["Book"])
	}

	branch, err := openapibuilder.RegisterSchemaNamed[testTree](doc, "Branch")
	if err != nil {
		t.Fatalf("RegisterSchemaNamed Branch: %v", err)
	}
	if branch != "Branch" {
		t.Fatalf("branch = %q, want Branch", branch)
	}
	branchItemsRef := doc.Components.Schemas[branch].(map[string]any)["properties"].(map[string]any)["children"].(map[string]any)["items"].(map[string]any)["$ref"]
	if branchItemsRef != "#/components/schemas/Branch" {
		t.Fatalf("recursive ref = %v, want #/components/schemas/Branch", branchItemsRef)
	}

	if _, err := doc.WithSchema(""); err != nil {
		t.Fatalf("WithSchema string: %v", err)
	}
	if _, err := openapibuilder.RegisterSchemaNamed[testTree](doc.Clone(), "bad/name"); !errors.Is(err, openapibuilder.ErrInvalidComponentName) {
		t.Fatalf("bad/name err = %v, want ErrInvalidComponentName", err)
	}

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)
}

type nestedDefinitionsProvider struct{}

func (nestedDefinitionsProvider) OpenAPISchemaName() string { return "NestedDefinitions" }

func (nestedDefinitionsProvider) OpenAPISchema() any {
	return map[string]any{
		"properties": map[string]any{
			"data": map[string]any{"$ref": "#/$defs/Parent/properties/field%23key"},
		},
		"$defs": map[string]any{
			"Parent": map[string]any{
				"$defs": map[string]any{
					"nested/name": map[string]any{
						"type":    "string",
						"$schema": "https://json-schema.org/draft/2020-12/schema",
					},
				},
				"properties": map[string]any{
					"field#key": map[string]any{"$ref": "#/$defs/Parent/$defs/nested~1name"},
				},
			},
		},
		"examples": []any{map[string]any{"$ref": "#/$defs/a-literal-example"}},
	}
}

func TestRelocatesNestedDefinitionsAndReferenceSuffixes(t *testing.T) {
	doc := openapibuilder.NewDocument("Library", "1.0")
	name, err := openapibuilder.RegisterSchema[nestedDefinitionsProvider](doc)
	if err != nil {
		t.Fatalf("RegisterSchema: %v", err)
	}
	schemas := doc.Components.Schemas
	root := schemas[name].(map[string]any)
	if got := root["properties"].(map[string]any)["data"].(map[string]any)["$ref"]; got != "#/components/schemas/Parent/properties/field%23key" {
		t.Fatalf("data ref = %v", got)
	}
	parent := schemas["Parent"].(map[string]any)
	if got := parent["properties"].(map[string]any)["field#key"].(map[string]any)["$ref"]; got != "#/components/schemas/nested_name" {
		t.Fatalf("field#key ref = %v", got)
	}
	if !reflect.DeepEqual(schemas["nested_name"], map[string]any{"type": "string"}) {
		t.Fatalf("nested_name = %#v", schemas["nested_name"])
	}
	if got := root["examples"].([]any)[0].(map[string]any)["$ref"]; got != "#/$defs/a-literal-example" {
		t.Fatalf("literal example ref was modified: %v", got)
	}
	if _, hasDefs := parent["$defs"]; hasDefs {
		t.Fatalf("expected Parent.$defs to be hoisted")
	}

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)
}

type embeddedDialectResource struct{}

func (embeddedDialectResource) OpenAPISchemaName() string { return "EmbeddedDialectResource" }

func (embeddedDialectResource) OpenAPISchema() any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"legacy": map[string]any{"$ref": "#/$defs/LegacyTuple"},
		},
		"$defs": map[string]any{
			"LegacyTuple": map[string]any{
				"$id":     "https://example.com/schemas/legacy-tuple.json",
				"$schema": "http://json-schema.org/draft-07/schema#",
				"type":    "array",
				"items":   []any{map[string]any{"type": "string"}, map[string]any{"type": "integer"}},
			},
		},
	}
}

func TestPreservesDialectOnEmbeddedIDResources(t *testing.T) {
	doc := openapibuilder.NewDocument("Library", "1.0")
	name, err := openapibuilder.RegisterSchema[embeddedDialectResource](doc)
	if err != nil {
		t.Fatalf("RegisterSchema: %v", err)
	}
	legacy := doc.Components.Schemas["LegacyTuple"].(map[string]any)
	if legacy["$id"] != "https://example.com/schemas/legacy-tuple.json" {
		t.Fatalf("$id = %v", legacy["$id"])
	}
	if legacy["$schema"] != "http://json-schema.org/draft-07/schema#" {
		t.Fatalf("$schema = %v", legacy["$schema"])
	}
	root := doc.Components.Schemas[name].(map[string]any)
	if got := root["properties"].(map[string]any)["legacy"].(map[string]any)["$ref"]; got != "#/components/schemas/LegacyTuple" {
		t.Fatalf("legacy ref = %v", got)
	}
	if err := doc.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

type embeddedBase struct {
	ID        string    `json:"id" openapi:"format=uuid,readOnly"`
	CreatedAt time.Time `json:"created_at"`
	Shadowed  string    `json:"shadowed"`
}

type fullTaggedStruct struct {
	embeddedBase
	Shadowed     int               `json:"shadowed" openapi:"minimum=1,maximum=100,multipleOf=1"`
	Email        string            `json:"email" openapi:"format=email,example=reader@example.com"`
	Status       *string           `json:"status,omitempty" openapi:"enum=draft|published|archived,description=Lifecycle state"`
	Rating       float64           `json:"rating" openapi:"exclusiveMinimum=0,exclusiveMaximum=5,default=4.5"`
	Tags         []string          `json:"tags" openapi:"minItems=1,maxItems=10,uniqueItems"`
	Coordinates  [2]float64        `json:"coordinates"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	Payload      []byte            `json:"payload,omitempty"`
	Raw          json.RawMessage   `json:"raw,omitempty"`
	Score        json.Number       `json:"score"`
	Duration     time.Duration     `json:"duration"`
	Stringified  int64             `json:"stringified,string"`
	LiteralDash  string            `json:"-,"` //lint:ignore SA5008 exercises encoding/json literal "-" field name
	Secret       string            `json:"secret" openapi:"writeOnly,deprecated,pattern=^[a-z0-9]+$"`
	ForceReq     *string           `json:"force_req" openapi:"required,nullable"`
	ForceOpt     string            `json:"force_opt" openapi:"optional,title=Optional Title"`
	SkippedJSON  string            `json:"-"`
	SkippedTag   string            `json:"skipped_tag" openapi:"-"`
	unexportedOK string            //lint:ignore U1000 exercises skipping unexported fields
}

func TestDerivesAllGoTypesEmbeddedFieldsAndOpenAPITags(t *testing.T) {
	doc := openapibuilder.NewDocument("Catalog", "1.0")
	name, err := doc.RegisterSchemaNamed("FullRecord", fullTaggedStruct{})
	if err != nil {
		t.Fatalf("RegisterSchemaNamed: %v", err)
	}
	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)

	parsed := mustUnmarshal(t, out)
	schema := parsed["components"].(map[string]any)["schemas"].(map[string]any)[name].(map[string]any)
	props := schema["properties"].(map[string]any)

	// Embedded field promoted and outer field shadows embedded field.
	if props["id"].(map[string]any)["format"] != "uuid" || props["id"].(map[string]any)["readOnly"] != true {
		t.Fatalf("embedded id schema = %#v", props["id"])
	}
	if props["created_at"].(map[string]any)["format"] != "date-time" {
		t.Fatalf("created_at schema = %#v", props["created_at"])
	}
	if props["shadowed"].(map[string]any)["type"] != "integer" || props["shadowed"].(map[string]any)["minimum"] != float64(1) {
		t.Fatalf("shadowed field should be outer int: %#v", props["shadowed"])
	}
	// Nullable enum uses anyOf so null remains valid under Draft 2020-12.
	status := props["status"].(map[string]any)
	if status["description"] != "Lifecycle state" {
		t.Fatalf("status description = %v", status["description"])
	}
	branches := status["anyOf"].([]any)
	if !reflect.DeepEqual(branches[0].(map[string]any)["enum"], []any{"draft", "published", "archived"}) {
		t.Fatalf("status enum = %#v", branches[0])
	}
	if branches[1].(map[string]any)["type"] != "null" {
		t.Fatalf("status null branch = %#v", branches[1])
	}
	// Tags constraints, fixed array, []byte base64, json:",string", literal "-".
	if props["tags"].(map[string]any)["uniqueItems"] != true {
		t.Fatalf("tags uniqueItems = %#v", props["tags"])
	}
	if props["coordinates"].(map[string]any)["minItems"] != float64(2) {
		t.Fatalf("coordinates = %#v", props["coordinates"])
	}
	if props["payload"].(map[string]any)["contentEncoding"] != "base64" {
		t.Fatalf("payload = %#v", props["payload"])
	}
	if props["stringified"].(map[string]any)["type"] != "string" {
		t.Fatalf("stringified = %#v", props["stringified"])
	}
	if _, ok := props["-"]; !ok {
		t.Fatalf("expected literal '-' field from json:\"-,\": %#v", props)
	}
	if _, exists := props["SkippedJSON"]; exists {
		t.Fatalf("json:\"-\" field should be skipped")
	}
	if _, exists := props["skipped_tag"]; exists {
		t.Fatalf("openapi:\"-\" field should be skipped")
	}
	if _, exists := props["unexportedOK"]; exists {
		t.Fatalf("unexported field should be skipped")
	}

	reqList := schema["required"].([]any)
	reqSet := make(map[string]bool, len(reqList))
	for _, r := range reqList {
		reqSet[r.(string)] = true
	}
	if !reqSet["force_req"] {
		t.Fatalf("force_req should be required: %v", reqList)
	}
	if reqSet["force_opt"] || reqSet["status"] || reqSet["metadata"] {
		t.Fatalf("optional fields unexpectedly required: %v", reqList)
	}
}

func TestDeriveRejectsInvalidTagsAndUnsupportedTypes(t *testing.T) {
	type badUnknown struct {
		X string `openapi:"bogus=1"`
	}
	type badMinLen struct {
		X string `openapi:"minLength=-1"`
	}
	type badConflict struct {
		X string `openapi:"required,optional"`
	}
	type badChan struct {
		C chan int `json:"c"`
	}
	type badMapKey struct {
		M map[bool]string `json:"m"`
	}

	doc := openapibuilder.NewDocument("Test", "1.0")
	for _, v := range []any{badUnknown{}, badMinLen{}, badConflict{}} {
		if _, err := doc.RegisterSchema(v); !errors.Is(err, openapibuilder.ErrInvalidTag) {
			t.Fatalf("%T err = %v, want ErrInvalidTag", v, err)
		}
	}
	for _, v := range []any{nil, badChan{}, badMapKey{}} {
		if _, err := doc.RegisterSchema(v); !errors.Is(err, openapibuilder.ErrInvalidSchemaType) {
			t.Fatalf("%T err = %v, want ErrInvalidSchemaType", v, err)
		}
	}
}

type genericPage[T any] struct {
	Items []T `json:"items"`
}

func TestDerivesGenericStructName(t *testing.T) {
	doc := openapibuilder.NewDocument("Library", "1.0")
	name, err := openapibuilder.RegisterSchema[genericPage[testBook]](doc)
	if err != nil {
		t.Fatalf("RegisterSchema genericPage: %v", err)
	}
	if name == "" || strings.ContainsAny(name, "[]/*") {
		t.Fatalf("invalid sanitized generic schema name: %q", name)
	}
	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)
}

type recursiveList []recursiveList
type recursiveMap map[string]recursiveMap
type cyclicPointer *cyclicPointer

type outerRecursive struct {
	List recursiveList `json:"list"`
	Dict recursiveMap  `json:"dict"`
}

func TestRecursiveSliceMapPointerAndInterfaceRegistration(t *testing.T) {
	doc := openapibuilder.NewDocument("Recursive", "1.0")
	listName, err := openapibuilder.RegisterSchema[recursiveList](doc)
	if err != nil {
		t.Fatalf("RegisterSchema[recursiveList]: %v", err)
	}
	listSchema := doc.Components.Schemas[listName].(map[string]any)
	if got := listSchema["items"].(map[string]any)["$ref"]; got != "#/components/schemas/"+listName {
		t.Fatalf("recursiveList items $ref = %v", got)
	}

	if _, err := openapibuilder.RegisterSchema[outerRecursive](doc); err != nil {
		t.Fatalf("RegisterSchema[outerRecursive]: %v", err)
	}
	if _, err := openapibuilder.RegisterSchema[cyclicPointer](doc); !errors.Is(err, openapibuilder.ErrInvalidSchemaType) {
		t.Fatalf("cyclicPointer err = %v, want ErrInvalidSchemaType", err)
	}
	if _, err := openapibuilder.RegisterSchema[openapibuilder.SchemaNamer](doc); err != nil {
		t.Fatalf("RegisterSchema[SchemaNamer]: %v", err)
	}
	if _, err := openapibuilder.RegisterSchema[openapibuilder.SchemaProvider](doc); err != nil {
		t.Fatalf("RegisterSchema[SchemaProvider]: %v", err)
	}

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)
}

type scopedNestedProvider struct{}

func (scopedNestedProvider) OpenAPISchemaName() string { return "ScopedNode" }

func (scopedNestedProvider) OpenAPISchema() any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"self":  map[string]any{"$ref": "#"},
			"item":  map[string]any{"$ref": "#/$defs/Item"},
			"exact": map[string]any{"const": int64(9007199254740993)},
		},
		"$defs": map[string]any{
			"Item": map[string]any{"type": "string"},
		},
	}
}

type invalidStringProvider struct{}

func (invalidStringProvider) OpenAPISchema() any { return "not-a-schema" }

type outerWithScopedProvider struct {
	Node scopedNestedProvider `json:"node"`
}

func TestNestedSchemaProviderScopeExactNumbersAndValidation(t *testing.T) {
	doc := openapibuilder.NewDocument("Scoped", "1.0")
	outerName, err := openapibuilder.RegisterSchema[outerWithScopedProvider](doc)
	if err != nil {
		t.Fatalf("RegisterSchema[outerWithScopedProvider]: %v", err)
	}
	node := doc.Components.Schemas["ScopedNode"].(map[string]any)
	props := node["properties"].(map[string]any)
	if got := props["self"].(map[string]any)["$ref"]; got != "#/components/schemas/ScopedNode" {
		t.Fatalf("self $ref = %v, want #/components/schemas/ScopedNode (not %s)", got, outerName)
	}
	if got := props["item"].(map[string]any)["$ref"]; got != "#/components/schemas/Item" {
		t.Fatalf("item $ref = %v, want #/components/schemas/Item", got)
	}
	if _, exists := doc.Components.Schemas["Item"]; !exists {
		t.Fatalf("expected Item to be hoisted into components.schemas")
	}

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	if !strings.Contains(out, "9007199254740993") {
		t.Fatalf("expected exact 64-bit integer 9007199254740993 to be preserved: %s", out)
	}
	assertValidOpenAPI31(t, out)

	if _, err := openapibuilder.RegisterSchema[invalidStringProvider](doc); !errors.Is(err, openapibuilder.ErrInvalidSchemaType) {
		t.Fatalf("invalidStringProvider err = %v, want ErrInvalidSchemaType", err)
	}
}

type valueTextKey struct{}

func (valueTextKey) MarshalText() ([]byte, error) { return []byte("k"), nil }

type ptrTextKey struct{}

func (*ptrTextKey) MarshalText() ([]byte, error) { return []byte("k"), nil }

type embeddedOptional struct {
	Code string `json:"code"`
}

type jsonFidelityStruct struct {
	*embeddedOptional
	Count int                  `json:"count,string" openapi:"enum=1|2,default=1,example=2"`
	Good  map[valueTextKey]int `json:"good,omitempty"`
}

func TestReflectionMatchesEncodingJSONFidelity(t *testing.T) {
	// Confirm encoding/json marshals nil embedded pointer as {} and ,string as "1".
	marshaled, err := json.Marshal(jsonFidelityStruct{Count: 1})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if string(marshaled) != `{"count":"1"}` {
		t.Fatalf("unexpected json.Marshal output: %s", marshaled)
	}

	doc := openapibuilder.NewDocument("Fidelity", "1.0")
	name, err := openapibuilder.RegisterSchema[jsonFidelityStruct](doc)
	if err != nil {
		t.Fatalf("RegisterSchema: %v", err)
	}
	schema := doc.Components.Schemas[name].(map[string]any)
	// "code" is promoted through *embeddedOptional so it must not be required.
	if !reflect.DeepEqual(schema["required"], []string{"count"}) {
		t.Fatalf("required = %#v, want [count]", schema["required"])
	}
	countProp := schema["properties"].(map[string]any)["count"].(map[string]any)
	if countProp["type"] != "string" {
		t.Fatalf("count type = %v, want string", countProp["type"])
	}
	if !reflect.DeepEqual(countProp["enum"], []any{"1", "2"}) {
		t.Fatalf("count enum = %#v, want [\"1\" \"2\"]", countProp["enum"])
	}
	if countProp["default"] != "1" {
		t.Fatalf("count default = %#v, want \"1\"", countProp["default"])
	}
	if !reflect.DeepEqual(countProp["examples"], []any{"2"}) {
		t.Fatalf("count examples = %#v, want [\"2\"]", countProp["examples"])
	}

	// Pointer-receiver-only TextMarshaler map key fails encoding/json and must fail derivation.
	//lint:ignore SA1026 verifies encoding/json rejects pointer-only TextMarshaler map keys
	if _, err := json.Marshal(map[ptrTextKey]int{{}: 1}); err == nil {
		t.Fatalf("expected encoding/json to reject pointer-only TextMarshaler map key")
	}
	type badPtrKeyMap struct {
		Bad map[ptrTextKey]int `json:"bad"`
	}
	if _, err := openapibuilder.RegisterSchema[badPtrKeyMap](doc); !errors.Is(err, openapibuilder.ErrInvalidSchemaType) {
		t.Fatalf("badPtrKeyMap err = %v, want ErrInvalidSchemaType", err)
	}

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)
}

type mixedRecursive *[]mixedRecursive

type holderWithMixed struct {
	Value mixedRecursive `json:"value"`
}

type embeddedProviderStruct struct {
	openapibuilder.SchemaProvider
	Title string `json:"title"`
}

type embeddedNamerStruct struct {
	openapibuilder.SchemaNamer
	Title string `json:"title"`
}

type doublePtrStringStruct struct {
	Count **int `json:"count,string"` //lint:ignore SA5008 exercises encoding/json ignoring ,string on double pointers
}

type omittedCyclicFieldStruct struct {
	Ignored cyclicPointer `json:"ignored" openapi:"-"`
	Title   string        `json:"title"`
}

func TestRecheckEdgeCases(t *testing.T) {
	doc := openapibuilder.NewDocument("Recheck", "1.0")

	// 1. Named recursive pointer through unnamed slice (type Mixed *[]Mixed).
	if _, err := openapibuilder.RegisterSchema[mixedRecursive](doc); err != nil {
		t.Fatalf("RegisterSchema[mixedRecursive]: %v", err)
	}
	if _, err := openapibuilder.RegisterSchema[holderWithMixed](doc); err != nil {
		t.Fatalf("RegisterSchema[holderWithMixed]: %v", err)
	}

	// 2. Embedded SchemaProvider / SchemaNamer interfaces must not panic.
	if _, err := openapibuilder.RegisterSchema[embeddedProviderStruct](doc); err != nil {
		t.Fatalf("RegisterSchema[embeddedProviderStruct]: %v", err)
	}
	if _, err := openapibuilder.RegisterSchema[embeddedNamerStruct](doc); err != nil {
		t.Fatalf("RegisterSchema[embeddedNamerStruct]: %v", err)
	}

	// 3. Double pointer with ",string" marshals as a number in encoding/json, not a string.
	v := 1
	pv := &v
	rawJSON, err := json.Marshal(doublePtrStringStruct{Count: &pv})
	if err != nil {
		t.Fatalf("json.Marshal doublePtr: %v", err)
	}
	if string(rawJSON) != `{"count":1}` {
		t.Fatalf("unexpected doublePtr json.Marshal: %s", rawJSON)
	}
	dpName, err := openapibuilder.RegisterSchema[doublePtrStringStruct](doc)
	if err != nil {
		t.Fatalf("RegisterSchema[doublePtrStringStruct]: %v", err)
	}
	countSchema := doc.Components.Schemas[dpName].(map[string]any)["properties"].(map[string]any)["count"].(map[string]any)
	if !reflect.DeepEqual(countSchema["type"], []any{"integer", "null"}) {
		t.Fatalf("double pointer ,string type = %#v, want [integer null]", countSchema["type"])
	}

	// 4. Cyclic pointer field omitted with openapi:"-" should succeed cleanly.
	omitName, err := openapibuilder.RegisterSchema[omittedCyclicFieldStruct](doc)
	if err != nil {
		t.Fatalf("RegisterSchema[omittedCyclicFieldStruct]: %v", err)
	}
	omitProps := doc.Components.Schemas[omitName].(map[string]any)["properties"].(map[string]any)
	if _, exists := omitProps["ignored"]; exists {
		t.Fatalf("omitted cyclic field should not appear in properties")
	}

	out, err := doc.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
	}
	assertValidOpenAPI31(t, out)
}
