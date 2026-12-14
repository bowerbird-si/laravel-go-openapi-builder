# Troubleshooting

Diagnose and fix common validation sentinel errors, `openapi` struct tag failures, route filtering surprises, and `HEAD` or fallback route behaviour.

## `ErrMissingPathParameter`, `ErrExtraPathParameter`, or `ErrOptionalPathParameter`

**Cause:** OpenAPI 3.1 requires every `{param}` segment in a path template to have a matching `Parameter` with `Location: ParameterInPath` and `Required: true` on the operation or its `PathItem`, and rejects `path` parameters that do not appear in the path template.

**Fix:**
- Use `doc.AddRoute(...)`, `openapibuilder.RouteOperation(path)`, or `laravelopenapibuilder.ImportRoutes(...)` to populate required string path parameters automatically.
- When building an `Operation` manually with `doc.AddOperation(...)`, attach `openapibuilder.PathParameter("id", ...)` for each `{id}` segment.

## `ErrDanglingSchemaRef` or `ErrMissingSecurityScheme`

**Cause:** `Document.Validate()` resolves every local `#/components/schemas/<Name>` `$ref` and `$dynamicRef` (confirming it points to a JSON Schema object or boolean) and verifies every referenced security scheme name exists in `components.securitySchemes`. External URLs and non-component local pointers are left untouched.

**Fix:**
- Register schemas with `doc.AddSchema(name, schema)` or `openapibuilder.RegisterSchema[T](doc)` and use the returned component name (which may carry a `_2` or `_3` suffix on collision).
- Register security schemes with `doc.AddSecurityScheme(name, scheme)` before referencing `name` in `AddDefaultSecurity` or `Operation.WithSecurity`.

## `ErrInvalidTag` or `ErrInvalidSchemaType` during `RegisterSchema`

**Cause:** `RegisterSchema` rejects unknown `openapi` tag directives, non-finite numbers, negative lengths/item counts, conflicting `required,optional`, or unsupported Go kinds (`chan`, `func`, complex numbers, `unsafe.Pointer`, or maps with non-string/non-integer/non-`TextMarshaler` keys).

**Fix:**
- Check the supported directives in [Schema derivation](schema-derivation.md#openapi-struct-tags).
- Escape literal commas inside Go raw struct tags as `\\,` (for example ``openapi:"description=Book title\\, required"``), not `\,`, because Go's `reflect.StructTag` unquotes raw tag strings before parsing.
- Implement `SchemaProvider` on custom types that contain non-JSON fields or need custom Draft 2020-12 constructs.

## Internal routes appearing in the generated spec

**Cause:** `RouteImportOptions` defaults to no prefix filter, matching `laravel-rust-openapi-builder`. On a full `*laravel.App`, routes such as `/_workflow/resume`, `/broadcasting/auth`, or `/openapi.json` are registered on the router alongside API endpoints.

**Fix:**
- Always scope public API specs with `NewRouteImportOptions().WithPrefix("/api")` and exclude internal subtrees with `.ExcludePrefix("/api/internal")`.

## `HEAD` operations or wildcard/fallback routes are not imported

**Cause:** Laravel for Go pairs `HEAD` with every `GET` route, and `RouteImportOptions` skips paired `HEAD` operations by default (`IncludeHead(false)`) while keeping standalone `HEAD` routes. Wildcard catch-all routes (`{path...}`) and `Router.Fallback` routes (`/{fallback...}`) have no OpenAPI 3.1 path template equivalent and are skipped.

**Fix:**
- Call `.IncludeHead(true)` on `RouteImportOptions` if you want paired `HEAD` operations included.
- Document any intentional static endpoint manually via `doc.AddOperation(...)`.
