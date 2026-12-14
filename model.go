package openapibuilder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Info describes API metadata. Start with [NewInfo].
type Info struct {
	// Title is the display name of the API.
	Title string `json:"title"`
	// Version is the version of the API itself.
	Version string `json:"version"`
	// Summary is a short description of the API.
	Summary string `json:"summary,omitempty"`
	// Description is a longer Markdown description of the API.
	Description string `json:"description,omitempty"`
	// TermsOfService is the URL of the terms of service.
	TermsOfService string `json:"termsOfService,omitempty"`
	// Contact is optional contact information for the API.
	Contact *Contact `json:"contact,omitempty"`
	// License is optional license information for the API.
	License *License `json:"license,omitempty"`
}

// NewInfo returns an [Info] with the required title and API version.
func NewInfo(title, version string) Info {
	return Info{
		Title:   title,
		Version: version,
	}
}

// Contact holds contact information for an API.
type Contact struct {
	// Name is the contact name.
	Name string `json:"name,omitempty"`
	// URL is the contact URL.
	URL string `json:"url,omitempty"`
	// Email is the contact email address.
	Email string `json:"email,omitempty"`
}

// NewContact returns an empty [Contact].
func NewContact() Contact {
	return Contact{}
}

// WithName returns a copy of c with its contact name set.
func (c Contact) WithName(name string) Contact {
	c.Name = name
	return c
}

// WithURL returns a copy of c with its contact URL set.
func (c Contact) WithURL(url string) Contact {
	c.URL = url
	return c
}

// WithEmail returns a copy of c with its contact email address set.
func (c Contact) WithEmail(email string) Contact {
	c.Email = email
	return c
}

// License holds license information for an API.
type License struct {
	// Name is the license name.
	Name string `json:"name"`
	// Identifier is an SPDX license expression. Mutually exclusive with URL.
	Identifier string `json:"identifier,omitempty"`
	// URL is the URL of the license text. Mutually exclusive with Identifier.
	URL string `json:"url,omitempty"`
}

// NewLicense returns a [License] with its required name.
func NewLicense(name string) License {
	return License{Name: name}
}

// WithIdentifier returns a copy of l with an SPDX identifier set and URL cleared.
func (l License) WithIdentifier(identifier string) License {
	l.Identifier = identifier
	l.URL = ""
	return l
}

// WithURL returns a copy of l with its license URL set and Identifier cleared.
func (l License) WithURL(url string) License {
	l.URL = url
	l.Identifier = ""
	return l
}

// Server describes a server where the API is available.
type Server struct {
	// URL is the server URL.
	URL string `json:"url"`
	// Description describes the server.
	Description string `json:"description,omitempty"`
}

// NewServer returns a [Server] with its URL.
func NewServer(url string) Server {
	return Server{URL: url}
}

// WithDescription returns a copy of s with its description set.
func (s Server) WithDescription(description string) Server {
	s.Description = description
	return s
}

// Tag groups related operations.
type Tag struct {
	// Name is the tag name, also referenced in operation tags.
	Name string `json:"name"`
	// Description describes the tag.
	Description string `json:"description,omitempty"`
}

// NewTag returns a [Tag] with its name.
func NewTag(name string) Tag {
	return Tag{Name: name}
}

// WithDescription returns a copy of t with its description set.
func (t Tag) WithDescription(description string) Tag {
	t.Description = description
	return t
}

// HTTPMethod is an HTTP method supported by an OpenAPI 3.1 path item.
type HTTPMethod string

const (
	// MethodDelete is the DELETE HTTP method.
	MethodDelete HTTPMethod = "delete"
	// MethodGet is the GET HTTP method.
	MethodGet HTTPMethod = "get"
	// MethodHead is the HEAD HTTP method.
	MethodHead HTTPMethod = "head"
	// MethodOptions is the OPTIONS HTTP method.
	MethodOptions HTTPMethod = "options"
	// MethodPatch is the PATCH HTTP method.
	MethodPatch HTTPMethod = "patch"
	// MethodPost is the POST HTTP method.
	MethodPost HTTPMethod = "post"
	// MethodPut is the PUT HTTP method.
	MethodPut HTTPMethod = "put"
	// MethodTrace is the TRACE HTTP method.
	MethodTrace HTTPMethod = "trace"
)

// canonicalMethods lists every OpenAPI 3.1 operation method in alphabetical order.
var canonicalMethods = []HTTPMethod{
	MethodDelete,
	MethodGet,
	MethodHead,
	MethodOptions,
	MethodPatch,
	MethodPost,
	MethodPut,
	MethodTrace,
}

// String returns the lowercase OpenAPI operation key for m.
func (m HTTPMethod) String() string {
	return string(m)
}

// Valid reports whether m is one of the eight OpenAPI 3.1 path item methods.
func (m HTTPMethod) Valid() bool {
	switch m {
	case MethodDelete, MethodGet, MethodHead, MethodOptions, MethodPatch, MethodPost, MethodPut, MethodTrace:
		return true
	default:
		return false
	}
}

// ParseHTTPMethod parses a case-insensitive HTTP method name into an [HTTPMethod].
func ParseHTTPMethod(method string) (HTTPMethod, error) {
	switch strings.ToLower(method) {
	case "delete":
		return MethodDelete, nil
	case "get":
		return MethodGet, nil
	case "head":
		return MethodHead, nil
	case "options":
		return MethodOptions, nil
	case "patch":
		return MethodPatch, nil
	case "post":
		return MethodPost, nil
	case "put":
		return MethodPut, nil
	case "trace":
		return MethodTrace, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrUnsupportedMethod, method)
	}
}

// SchemaRef holds a JSON Schema value or a $ref to a reusable component schema.
type SchemaRef struct {
	value any
}

// RefSchema returns a [SchemaRef] referencing the named component schema.
func RefSchema(name string) SchemaRef {
	return SchemaRef{
		value: map[string]any{"$ref": componentPointer(name)},
	}
}

// InlineSchema returns a [SchemaRef] wrapping an inline JSON Schema value
// (typically a map[string]any object schema or a bool schema).
func InlineSchema(value any) SchemaRef {
	return SchemaRef{value: cloneJSONValue(value)}
}

// Value returns a defensive copy of the underlying schema value.
func (s SchemaRef) Value() any {
	return cloneJSONValue(s.value)
}

// MarshalJSON encodes the underlying JSON Schema value.
func (s SchemaRef) MarshalJSON() ([]byte, error) {
	return marshalCompact(s.value)
}

// ParameterLocation specifies where a parameter appears in an HTTP request.
type ParameterLocation string

const (
	// ParameterInPath marks a URL path template parameter.
	ParameterInPath ParameterLocation = "path"
	// ParameterInQuery marks a URL query string parameter.
	ParameterInQuery ParameterLocation = "query"
	// ParameterInHeader marks a request header parameter.
	ParameterInHeader ParameterLocation = "header"
	// ParameterInCookie marks a request cookie parameter.
	ParameterInCookie ParameterLocation = "cookie"
)

// Valid reports whether l is a valid OpenAPI 3.1 parameter location.
func (l ParameterLocation) Valid() bool {
	switch l {
	case ParameterInPath, ParameterInQuery, ParameterInHeader, ParameterInCookie:
		return true
	default:
		return false
	}
}

// Parameter describes an operation or shared path parameter.
type Parameter struct {
	// Name is the parameter name.
	Name string `json:"name"`
	// Location is where the parameter appears ("path", "query", "header", or "cookie").
	Location ParameterLocation `json:"in"`
	// Required reports whether the parameter must be provided.
	Required bool `json:"required"`
	// Description describes the parameter.
	Description string `json:"description,omitempty"`
	// Schema is the JSON Schema of the parameter value.
	Schema SchemaRef `json:"schema"`
}

// NewParameter creates a [Parameter]. Path parameters start marked as required.
func NewParameter(name string, location ParameterLocation, schema SchemaRef) Parameter {
	return Parameter{
		Name:     name,
		Location: location,
		Required: location == ParameterInPath,
		Schema:   schema,
	}
}

// PathParameter creates a required path parameter.
func PathParameter(name string, schema SchemaRef) Parameter {
	return NewParameter(name, ParameterInPath, schema)
}

// WithDescription returns a copy of p with its description set.
func (p Parameter) WithDescription(description string) Parameter {
	p.Description = description
	return p
}

// WithRequired returns a copy of p with its required flag set.
func (p Parameter) WithRequired(required bool) Parameter {
	p.Required = required
	return p
}

// MediaType holds the schema and optional example for a media type payload.
type MediaType struct {
	// Schema is the optional schema of the payload.
	Schema *SchemaRef
	// Example is an optional example payload.
	Example any
}

// NewMediaType creates a [MediaType] with a schema.
func NewMediaType(schema SchemaRef) MediaType {
	return MediaType{Schema: &schema}
}

// MediaTypeRef creates a [MediaType] referencing a reusable component schema.
func MediaTypeRef(name string) MediaType {
	return NewMediaType(RefSchema(name))
}

// WithExample returns a copy of m with an example payload attached.
func (m MediaType) WithExample(example any) MediaType {
	m.Example = cloneJSONValue(example)
	return m
}

// MarshalJSON serializes m, preserving zero-value examples such as false or 0
// whenever Example is non-nil.
func (m MediaType) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	wrote := false
	if m.Schema != nil {
		b, err := marshalCompact(m.Schema)
		if err != nil {
			return nil, err
		}
		buf.WriteString(`"schema":`)
		buf.Write(b)
		wrote = true
	}
	if m.Example != nil {
		if wrote {
			buf.WriteByte(',')
		}
		b, err := marshalCompact(m.Example)
		if err != nil {
			return nil, err
		}
		buf.WriteString(`"example":`)
		buf.Write(b)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// RequestBody describes the HTTP request body for an operation.
type RequestBody struct {
	// Description describes the request body.
	Description string `json:"description,omitempty"`
	// Required reports whether a body must be sent.
	Required bool `json:"required"`
	// Content maps media types to their schemas and examples.
	Content map[string]MediaType `json:"content"`
}

// NewRequestBody creates a [RequestBody] with one media type.
func NewRequestBody(mediaType string, media MediaType) *RequestBody {
	return &RequestBody{
		Content: map[string]MediaType{mediaType: media},
	}
}

// JSONRequestBodyRef describes an application/json request body referencing a component schema.
func JSONRequestBodyRef(name string) *RequestBody {
	return NewRequestBody("application/json", MediaTypeRef(name))
}

// WithDescription sets the description on b and returns b.
func (b *RequestBody) WithDescription(description string) *RequestBody {
	b.Description = description
	return b
}

// WithRequired sets whether b is required and returns b.
func (b *RequestBody) WithRequired(required bool) *RequestBody {
	b.Required = required
	return b
}

// WithContent adds or replaces a media type on b and returns b.
func (b *RequestBody) WithContent(mediaType string, media MediaType) *RequestBody {
	if b.Content == nil {
		b.Content = make(map[string]MediaType)
	}
	b.Content[mediaType] = media
	return b
}

func (b *RequestBody) clone() *RequestBody {
	if b == nil {
		return nil
	}
	out := &RequestBody{
		Description: b.Description,
		Required:    b.Required,
	}
	if b.Content != nil {
		out.Content = make(map[string]MediaType, len(b.Content))
		for k, v := range b.Content {
			out.Content[k] = v.clone()
		}
	}
	return out
}

func (m MediaType) clone() MediaType {
	out := MediaType{Example: cloneJSONValue(m.Example)}
	if m.Schema != nil {
		s := InlineSchema(m.Schema.value)
		out.Schema = &s
	}
	return out
}

// Header describes an HTTP response header.
type Header struct {
	// Description describes the header.
	Description string `json:"description,omitempty"`
	// Required reports whether the header is always present.
	Required bool `json:"required"`
	// Schema is the schema of the header value.
	Schema SchemaRef `json:"schema"`
}

// NewHeader describes a response header value.
func NewHeader(schema SchemaRef) Header {
	return Header{Schema: schema}
}

// WithDescription returns a copy of h with its description set.
func (h Header) WithDescription(description string) Header {
	h.Description = description
	return h
}

// WithRequired returns a copy of h with its required flag set.
func (h Header) WithRequired(required bool) Header {
	h.Required = required
	return h
}

// Response describes an HTTP response for one status code, range, or "default".
type Response struct {
	// Description describes the response.
	Description string `json:"description"`
	// Headers documents response headers by name.
	Headers map[string]Header `json:"headers,omitempty"`
	// Content maps media types to their schemas and examples.
	Content map[string]MediaType `json:"content,omitempty"`
}

// NewResponse creates a [Response] without a body.
func NewResponse(description string) *Response {
	return &Response{
		Description: description,
		Headers:     make(map[string]Header),
		Content:     make(map[string]MediaType),
	}
}

// JSONResponseRef creates an application/json [Response] referencing a component schema.
func JSONResponseRef(description, schemaName string) *Response {
	return NewResponse(description).WithContent("application/json", MediaTypeRef(schemaName))
}

// WithContent adds or replaces a response media type on r and returns r.
func (r *Response) WithContent(mediaType string, media MediaType) *Response {
	if r.Content == nil {
		r.Content = make(map[string]MediaType)
	}
	r.Content[mediaType] = media
	return r
}

// WithHeader adds or replaces a documented response header on r and returns r.
func (r *Response) WithHeader(name string, header Header) *Response {
	if r.Headers == nil {
		r.Headers = make(map[string]Header)
	}
	r.Headers[name] = header
	return r
}

func (r *Response) clone() *Response {
	if r == nil {
		return nil
	}
	out := &Response{Description: r.Description}
	if len(r.Headers) > 0 {
		out.Headers = make(map[string]Header, len(r.Headers))
		for k, v := range r.Headers {
			out.Headers[k] = Header{
				Description: v.Description,
				Required:    v.Required,
				Schema:      InlineSchema(v.Schema.value),
			}
		}
	}
	if len(r.Content) > 0 {
		out.Content = make(map[string]MediaType, len(r.Content))
		for k, v := range r.Content {
			out.Content[k] = v.clone()
		}
	}
	return out
}

// SecurityRequirement maps security scheme names to required scopes.
// All schemes in a single SecurityRequirement must be satisfied together;
// a slice of SecurityRequirement values represents alternatives.
type SecurityRequirement map[string][]string

// MarshalJSON encodes every scheme scope list as a JSON array (never null).
func (sr SecurityRequirement) MarshalJSON() ([]byte, error) {
	normalized := make(map[string][]string, len(sr))
	for k, v := range sr {
		if v == nil {
			normalized[k] = []string{}
		} else {
			normalized[k] = v
		}
	}
	return marshalCompact(normalized)
}

func cloneSecurityRequirements(in []SecurityRequirement) []SecurityRequirement {
	if in == nil {
		return nil
	}
	out := make([]SecurityRequirement, len(in))
	for i, req := range in {
		cp := make(SecurityRequirement, len(req))
		for k, scopes := range req {
			if scopes == nil {
				cp[k] = []string{}
			} else {
				cp[k] = slices.Clone(scopes)
			}
		}
		out[i] = cp
	}
	return out
}

// SecurityScheme describes an HTTP or API key security scheme.
type SecurityScheme struct {
	schemeType   string
	scheme       string
	bearerFormat string
	name         string
	location     string
	description  string
}

// BearerJWT returns an HTTP bearer authentication scheme for JWT tokens.
func BearerJWT() SecurityScheme {
	return SecurityScheme{
		schemeType:   "http",
		scheme:       "bearer",
		bearerFormat: "JWT",
	}
}

// HTTPBasic returns an HTTP Basic authentication scheme.
func HTTPBasic() SecurityScheme {
	return SecurityScheme{
		schemeType: "http",
		scheme:     "basic",
	}
}

// APIKeyHeader returns an API key security scheme sent in a request header.
func APIKeyHeader(name string) SecurityScheme {
	return SecurityScheme{
		schemeType: "apiKey",
		name:       name,
		location:   "header",
	}
}

// APIKeyQuery returns an API key security scheme sent in the URL query string.
func APIKeyQuery(name string) SecurityScheme {
	return SecurityScheme{
		schemeType: "apiKey",
		name:       name,
		location:   "query",
	}
}

// APIKeyCookie returns an API key security scheme sent in a request cookie.
func APIKeyCookie(name string) SecurityScheme {
	return SecurityScheme{
		schemeType: "apiKey",
		name:       name,
		location:   "cookie",
	}
}

// WithDescription returns a copy of s with its description set.
func (s SecurityScheme) WithDescription(description string) SecurityScheme {
	s.description = description
	return s
}

// MarshalJSON encodes s according to the OpenAPI 3.1 Security Scheme Object format.
func (s SecurityScheme) MarshalJSON() ([]byte, error) {
	switch s.schemeType {
	case "http":
		type httpWire struct {
			Type         string `json:"type"`
			Scheme       string `json:"scheme"`
			BearerFormat string `json:"bearerFormat,omitempty"`
			Description  string `json:"description,omitempty"`
		}
		return marshalCompact(httpWire{
			Type:         "http",
			Scheme:       s.scheme,
			BearerFormat: s.bearerFormat,
			Description:  s.description,
		})
	case "apiKey":
		type apiKeyWire struct {
			Type        string `json:"type"`
			Name        string `json:"name"`
			In          string `json:"in"`
			Description string `json:"description,omitempty"`
		}
		return marshalCompact(apiKeyWire{
			Type:        "apiKey",
			Name:        s.name,
			In:          s.location,
			Description: s.description,
		})
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidSecurityScheme, s.schemeType)
	}
}

// Operation describes one HTTP operation on a path.
type Operation struct {
	// Tags groups the operation.
	Tags []string
	// Summary is a short summary of the operation.
	Summary string
	// Description is a longer Markdown description of the operation.
	Description string
	// OperationID is a unique identifier for the operation within the document.
	OperationID string
	// Parameters lists parameters defined for this operation.
	Parameters []Parameter
	// RequestBody describes the optional request payload.
	RequestBody *RequestBody
	// Responses maps status codes, ranges, or "default" to response objects.
	Responses map[string]*Response
	// Security lists security alternatives. A nil slice inherits document security;
	// a non-nil empty slice disables inherited security (emits "security":[]).
	Security []SecurityRequirement
}

// NewOperation creates an empty [Operation]. Add at least one response before validation.
func NewOperation() *Operation {
	return &Operation{
		Responses: make(map[string]*Response),
	}
}

// WithTag appends a tag to op and returns op.
func (op *Operation) WithTag(tag string) *Operation {
	op.Tags = append(op.Tags, tag)
	return op
}

// WithSummary sets the summary on op and returns op.
func (op *Operation) WithSummary(summary string) *Operation {
	op.Summary = summary
	return op
}

// WithDescription sets the description on op and returns op.
func (op *Operation) WithDescription(description string) *Operation {
	op.Description = description
	return op
}

// WithOperationID sets the operationId on op and returns op.
func (op *Operation) WithOperationID(id string) *Operation {
	op.OperationID = id
	return op
}

// WithParameter appends a parameter to op and returns op.
func (op *Operation) WithParameter(parameter Parameter) *Operation {
	op.Parameters = append(op.Parameters, parameter)
	return op
}

// WithRequestBody sets the request body on op and returns op.
func (op *Operation) WithRequestBody(body *RequestBody) *Operation {
	op.RequestBody = body
	return op
}

// WithResponse adds or replaces a response for a status key on op and returns op.
func (op *Operation) WithResponse(status string, response *Response) *Operation {
	if op.Responses == nil {
		op.Responses = make(map[string]*Response)
	}
	op.Responses[status] = response
	return op
}

// WithSecurity adds an operation-level security alternative with one scheme and optional scopes.
func (op *Operation) WithSecurity(name string, scopes ...string) *Operation {
	if scopes == nil {
		scopes = []string{}
	} else {
		scopes = slices.Clone(scopes)
	}
	op.Security = append(op.Security, SecurityRequirement{name: scopes})
	return op
}

// NoSecurity sets an explicit empty security list to disable inherited document security.
func (op *Operation) NoSecurity() *Operation {
	op.Security = []SecurityRequirement{}
	return op
}

func (op *Operation) clone() *Operation {
	if op == nil {
		return nil
	}
	out := &Operation{
		Tags:        slices.Clone(op.Tags),
		Summary:     op.Summary,
		Description: op.Description,
		OperationID: op.OperationID,
		RequestBody: op.RequestBody.clone(),
		Security:    cloneSecurityRequirements(op.Security),
	}
	if len(op.Parameters) > 0 {
		out.Parameters = make([]Parameter, len(op.Parameters))
		for i, p := range op.Parameters {
			out.Parameters[i] = Parameter{
				Name:        p.Name,
				Location:    p.Location,
				Required:    p.Required,
				Description: p.Description,
				Schema:      InlineSchema(p.Schema.value),
			}
		}
	}
	if op.Responses != nil {
		out.Responses = make(map[string]*Response, len(op.Responses))
		for k, v := range op.Responses {
			out.Responses[k] = v.clone()
		}
	} else {
		out.Responses = make(map[string]*Response)
	}
	return out
}

// MarshalJSON encodes op, omitting Security when nil and emitting "security":[]
// when Security is a non-nil empty slice.
func (op Operation) MarshalJSON() ([]byte, error) {
	type opWire struct {
		Tags        []string               `json:"tags,omitempty"`
		Summary     string                 `json:"summary,omitempty"`
		Description string                 `json:"description,omitempty"`
		OperationID string                 `json:"operationId,omitempty"`
		Parameters  []Parameter            `json:"parameters,omitempty"`
		RequestBody *RequestBody           `json:"requestBody,omitempty"`
		Responses   map[string]*Response   `json:"responses"`
		Security    *[]SecurityRequirement `json:"security,omitempty"`
	}
	responses := op.Responses
	if responses == nil {
		responses = map[string]*Response{}
	}
	var security *[]SecurityRequirement
	if op.Security != nil {
		s := op.Security
		security = &s
	}
	return marshalCompact(opWire{
		Tags:        op.Tags,
		Summary:     op.Summary,
		Description: op.Description,
		OperationID: op.OperationID,
		Parameters:  op.Parameters,
		RequestBody: op.RequestBody,
		Responses:   responses,
		Security:    security,
	})
}

func cloneJSONValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, elem := range val {
			out[k] = cloneJSONValue(elem)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, elem := range val {
			out[i] = cloneJSONValue(elem)
		}
		return out
	case []string:
		return slices.Clone(val)
	default:
		return val
	}
}

func marshalCompact(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{'\n'}), nil
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := slices.Collect(maps.Keys(m))
	slices.Sort(keys)
	return keys
}
