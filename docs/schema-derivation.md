# Schema derivation

Derive Draft 2020-12 JSON Schemas directly from Go struct types using reflection, standard `json` tags, documented `openapi` struct tags, and optional custom `SchemaProvider` implementations.

## Registering Go types

Use the generic helpers `RegisterSchema[T](doc)` and `RegisterSchemaNamed[T](doc, name)`, or the value/type methods `doc.RegisterSchema(v)` and `doc.RegisterSchemaNamed(name, v)` to return the assigned component name in `components.schemas`. For fluent chaining when you do not need the returned name, call `doc.WithSchema(v)` (which returns `(*Document, error)`):

```go
doc := openapibuilder.NewDocument("Library", "1.0")
bookRef, err := openapibuilder.RegisterSchema[Book](doc)
if err != nil {
	return err
}
resp := openapibuilder.JSONResponseRef("Book found", bookRef)
```

When a component name is already taken (for either the root type or a hoisted nested type), `RegisterSchema` allocates deterministic numeric suffixes (`Book_2`, `Book_3`, …) and rewrites every `#/$defs/...` reference to `#/components/schemas/...`. Always pass the returned component name to `RefSchema`, `JSONRequestBodyRef`, or `JSONResponseRef`.

## Go type mapping

| Go type | Draft 2020-12 JSON Schema |
| --- | --- |
| `bool` | `{"type": "boolean"}` |
| `string` | `{"type": "string"}` |
| `int` | `{"type": "integer"}` |
| `int8` / `int16` | `{"type": "integer", "minimum": ..., "maximum": ...}` |
| `int32` / `int64` | `{"type": "integer", "format": "int32" \| "int64"}` |
| `uint` / `uint8` / `uint16` | `{"type": "integer", "minimum": 0, ...}` |
| `uint32` / `uint64` | `{"type": "integer", "format": "uint32" \| "uint64", "minimum": 0}` |
| `float32` / `float64` | `{"type": "number", "format": "float" \| "double"}` |
| `[]byte` | `{"type": "string", "contentEncoding": "base64"}` |
| `time.Time` | `{"type": "string", "format": "date-time"}` |
| `time.Duration` | `{"type": "integer", "format": "int64"}` |
| `json.RawMessage` / `any` | `{}` |
| `json.Number` | `{"type": "number"}` |
| `[]T` | `{"type": "array", "items": <T>}` |
| `[N]T` | `{"type": "array", "items": <T>, "minItems": N, "maxItems": N}` |
| `map[K]V` (`string`, integer, or `encoding.TextMarshaler` key) | `{"type": "object", "additionalProperties": <V>}` |
| `*T` (top-level registration) | Unwrapped to the underlying `T` schema (`(*Book)(nil)` registers the `Book` object schema) |
| `*T` (struct field) | `{"type": ["<t>", "null"]}` for simple primitives, or `{"anyOf": [<T>, {"type": "null"}]}` for `$ref`, `enum`, and composite schemas |
| Named `struct` (nested) | Hoisted into `components.schemas` and referenced with `{"$ref": "#/components/schemas/<Name>"}` |
| Self-recursive or mutually recursive `struct` | Rewritten to `#/components/schemas/<AssignedName>` |

Unsupported types (`chan`, `func`, `complex64`, `complex128`, `unsafe.Pointer`, or maps with unsupported keys such as `map[bool]string`) return `ErrInvalidSchemaType`.

## `json` struct tags

Field names and requiredness follow Go's `encoding/json` rules:

- `json:"name"` renames the JSON property.
- `json:"-"` excludes the field from the schema.
- `json:"-,"` uses the literal property name `"-"`.
- `json:",omitempty"` and `json:",omitzero"` omit the field from `required` unless `openapi:"required"` is set.
- `json:",string"` maps scalar boolean, integer, float, and string fields to `{"type": "string"}`.
- Embedded (anonymous) structs without an explicit `json` name flatten their exported fields with Go's standard depth and shadowing rules. Fields promoted through an embedded pointer (`*Base`) default to optional (omitted from `required`) unless `openapi:"required"` is set.
- Unexported fields are skipped.

## `openapi` struct tags

Attach comma-separated directives in an `openapi` struct tag to annotate or constrain a field. Use `\\,` inside a Go raw struct tag to include a literal comma (for example `openapi:"description=Title\\, required"`), and `|` to separate `enum` values.

| Directive | JSON Schema keyword / effect |
| --- | --- |
| `-` | Omit the field from the generated schema |
| `title=<text>` | `"title"` |
| `description=<text>` | `"description"` |
| `format=<name>` | `"format"` (for example `uuid`, `email`, `uri`, `date`, `date-time`) |
| `pattern=<regex>` | `"pattern"` (regex escapes such as `\d` are preserved) |
| `example=<val>` | `"examples": [<typed value>]` |
| `default=<val>` | `"default": <typed value>` |
| `enum=<a\|b\|c>` | `"enum": [<typed values>]` (parsed as bool, int, uint, float, or string according to the field's type) |
| `min=<n>` / `minimum=<n>` | `"minimum"` |
| `max=<n>` / `maximum=<n>` | `"maximum"` |
| `exclusiveMin=<n>` / `exclusiveMinimum=<n>` | `"exclusiveMinimum"` |
| `exclusiveMax=<n>` / `exclusiveMaximum=<n>` | `"exclusiveMaximum"` |
| `multipleOf=<n>` | `"multipleOf"` (must be greater than `0`) |
| `minLength=<n>` / `maxLength=<n>` | `"minLength"` / `"maxLength"` (non-negative integer) |
| `minItems=<n>` / `maxItems=<n>` | `"minItems"` / `"maxItems"` (non-negative integer) |
| `uniqueItems` | `"uniqueItems": true` |
| `required` | Include the field in `required` even if pointer, `omitempty`, or `omitzero` |
| `optional` | Omit the field from `required` even if non-pointer without `omitempty` |
| `nullable` | Allow `null` in addition to the field's base schema |
| `readOnly` | `"readOnly": true` |
| `writeOnly` | `"writeOnly": true` |
| `deprecated` | `"deprecated": true` |

Unknown directives, malformed numbers, negative lengths, or conflicting `required,optional` return `ErrInvalidTag` so tag mistakes fail immediately at registration time.

## Custom schemas and names

Implement `SchemaProvider` (`OpenAPISchema() any`) on any Go type to emit hand-crafted Draft 2020-12 schemas (such as `oneOf` tagged unions or custom formats). Implement `SchemaNamer` (`OpenAPISchemaName() string`) to control the default component name:

```go
type Format string

func (Format) OpenAPISchemaName() string { return "Format" }

func (Format) OpenAPISchema() any {
	return map[string]any{
		"oneOf": []any{
			map[string]any{"const": "Text"},
			map[string]any{"const": "Audio"},
		},
	}
}
```

Any `$defs` returned by a `SchemaProvider` are hoisted into `components.schemas` and local `#/$defs/...` references are rewritten automatically. Embedded schema resources that declare their own `$id` keep their `$schema` dialect, local `$defs`, and local references untouched.
