package openapibuilder

import "errors"

var (
	// ErrNilDocument is returned when an operation is invoked on a nil *Document.
	ErrNilDocument = errors.New("openapibuilder: document is nil")
	// ErrEmptyTitle is returned when Info.Title is blank.
	ErrEmptyTitle = errors.New("openapibuilder: the API title must not be blank")
	// ErrEmptyVersion is returned when Info.Version is blank.
	ErrEmptyVersion = errors.New("openapibuilder: the API version must not be blank")
	// ErrInvalidLicense is returned when a License sets both Identifier and URL or leaves Name blank.
	ErrInvalidLicense = errors.New("openapibuilder: invalid license")
	// ErrInvalidPath is returned when a path is not a valid OpenAPI path template.
	ErrInvalidPath = errors.New("openapibuilder: invalid OpenAPI path")
	// ErrDuplicatePathTemplateParameter is returned when a path template repeats a parameter name.
	ErrDuplicatePathTemplateParameter = errors.New("openapibuilder: path repeats template parameter")
	// ErrConflictingPaths is returned when two path templates differ only in parameter names.
	ErrConflictingPaths = errors.New("openapibuilder: paths have the same template hierarchy")
	// ErrMissingPathParameter is returned when an operation lacks a declaration for a path template parameter.
	ErrMissingPathParameter = errors.New("openapibuilder: missing path parameter")
	// ErrExtraPathParameter is returned when a declared path parameter does not appear in the path template.
	ErrExtraPathParameter = errors.New("openapibuilder: path parameter does not appear in path")
	// ErrOptionalPathParameter is returned when a declared path parameter is not marked required.
	ErrOptionalPathParameter = errors.New("openapibuilder: path parameter must be required")
	// ErrDuplicateParameter is returned when a path item or operation declares the same parameter twice.
	ErrDuplicateParameter = errors.New("openapibuilder: duplicate parameter")
	// ErrInvalidParameterLocation is returned when a parameter has an unsupported "in" location.
	ErrInvalidParameterLocation = errors.New("openapibuilder: invalid parameter location")
	// ErrDuplicateOperationID is returned when more than one operation uses the same operationId.
	ErrDuplicateOperationID = errors.New("openapibuilder: duplicate operationId")
	// ErrEmptyResponses is returned when an operation declares no responses.
	ErrEmptyResponses = errors.New("openapibuilder: operation has no responses")
	// ErrInvalidStatusCode is returned when a response key is not a valid status code, range, or "default".
	ErrInvalidStatusCode = errors.New("openapibuilder: invalid OpenAPI response status")
	// ErrEmptyRequestContent is returned when a request body declares no media types.
	ErrEmptyRequestContent = errors.New("openapibuilder: request body has no media types")
	// ErrDanglingSchemaRef is returned when a local #/components/schemas reference cannot be resolved.
	ErrDanglingSchemaRef = errors.New("openapibuilder: unresolved local schema reference")
	// ErrMissingSecurityScheme is returned when a security requirement names an undefined scheme.
	ErrMissingSecurityScheme = errors.New("openapibuilder: undefined security scheme")
	// ErrInvalidSecurityScheme is returned when a security scheme is incomplete or unsupported.
	ErrInvalidSecurityScheme = errors.New("openapibuilder: invalid security scheme")
	// ErrInvalidComponentName is returned when a component name contains disallowed characters.
	ErrInvalidComponentName = errors.New("openapibuilder: invalid OpenAPI component name")
	// ErrUnsupportedMethod is returned when an HTTP method is outside the OpenAPI 3.1 operation set.
	ErrUnsupportedMethod = errors.New("openapibuilder: unsupported OpenAPI HTTP method")
	// ErrInvalidSchemaType is returned when schema derivation receives a nil or unsupported Go type.
	ErrInvalidSchemaType = errors.New("openapibuilder: unsupported type for schema derivation")
	// ErrInvalidTag is returned when an openapi struct tag directive is malformed or unsupported.
	ErrInvalidTag = errors.New("openapibuilder: invalid openapi struct tag")
	// ErrSerialization is returned when serializing a document or schema to JSON fails.
	ErrSerialization = errors.New("openapibuilder: could not serialize OpenAPI JSON")
)
