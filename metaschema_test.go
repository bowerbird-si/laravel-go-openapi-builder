package openapibuilder_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

var (
	oas31Once   sync.Once
	oas31Schema *jsonschema.Schema
	oas31Err    error
)

func loadOAS31MetaSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	oas31Once.Do(func() {
		compiler := jsonschema.NewCompiler()
		compiler.DefaultDraft(jsonschema.Draft2020)

		resources := []struct {
			url  string
			file string
		}{
			{"https://spec.openapis.org/oas/3.1/meta/base", "meta-base.json"},
			{"https://spec.openapis.org/oas/3.1/dialect/base", "dialect-base.json"},
			{"https://spec.openapis.org/oas/3.1/schema/2022-10-07", "schema.json"},
		}
		for _, res := range resources {
			raw, err := os.ReadFile(filepath.Join("testdata", "oas31", res.file))
			if err != nil {
				oas31Err = err
				return
			}
			var doc any
			if err := json.Unmarshal(raw, &doc); err != nil {
				oas31Err = err
				return
			}
			if err := compiler.AddResource(res.url, doc); err != nil {
				oas31Err = err
				return
			}
		}

		oas31Schema, oas31Err = compiler.Compile("https://spec.openapis.org/oas/3.1/schema/2022-10-07")
	})
	if oas31Err != nil {
		t.Fatalf("compile OpenAPI 3.1 meta-schema: %v", oas31Err)
	}
	return oas31Schema
}

func assertValidOpenAPI31(t *testing.T, rawJSON string) {
	t.Helper()
	var instance any
	if err := json.Unmarshal([]byte(rawJSON), &instance); err != nil {
		t.Fatalf("unmarshal generated OpenAPI JSON: %v\n%s", err, rawJSON)
	}
	schema := loadOAS31MetaSchema(t)
	if err := schema.Validate(instance); err != nil {
		t.Fatalf("generated document failed OpenAPI 3.1.0 meta-schema validation: %v\n%s", err, rawJSON)
	}
}
