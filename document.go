package openapibuilder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
)

// Document represents an OpenAPI 3.1.0 document. Start with [NewDocument].
type Document struct {
	// Info holds the API metadata.
	Info Info
	// Servers lists servers where the API is available.
	Servers []Server
	// Tags describes groups of operations.
	Tags []Tag
	// Paths maps OpenAPI path templates to their path items.
	Paths map[string]*PathItem
	// Components holds reusable schemas and security schemes.
	Components Components
	// Security lists document-level security alternatives inherited by operations.
	Security []SecurityRequirement
}

// NewDocument starts an OpenAPI 3.1.0 [Document] with its API title and version.
func NewDocument(title, version string) *Document {
	return &Document{
		Info:  NewInfo(title, version),
		Paths: make(map[string]*PathItem),
		Components: Components{
			Schemas:         make(map[string]any),
			SecuritySchemes: make(map[string]SecurityScheme),
		},
	}
}

// WithSummary sets a short description of the API on d and returns d.
func (d *Document) WithSummary(summary string) *Document {
	d.Info.Summary = summary
	return d
}

// WithDescription sets the API's Markdown description on d and returns d.
func (d *Document) WithDescription(description string) *Document {
	d.Info.Description = description
	return d
}

// WithTermsOfService sets the terms-of-service URL on d and returns d.
func (d *Document) WithTermsOfService(url string) *Document {
	d.Info.TermsOfService = url
	return d
}

// WithContact sets the API contact on d and returns d.
func (d *Document) WithContact(contact Contact) *Document {
	c := contact
	d.Info.Contact = &c
	return d
}

// WithLicense sets the API license on d and returns d.
func (d *Document) WithLicense(license License) *Document {
	l := license
	d.Info.License = &l
	return d
}

// AddServer appends a server where the API is available and returns d.
func (d *Document) AddServer(server Server) *Document {
	d.Servers = append(d.Servers, server)
	return d
}

// AddTag appends a tag describing a group of operations and returns d.
func (d *Document) AddTag(tag Tag) *Document {
	d.Tags = append(d.Tags, tag)
	return d
}

// AddSecurityScheme adds or replaces a named security scheme and returns d.
func (d *Document) AddSecurityScheme(name string, scheme SecurityScheme) *Document {
	if d.Components.SecuritySchemes == nil {
		d.Components.SecuritySchemes = make(map[string]SecurityScheme)
	}
	d.Components.SecuritySchemes[name] = scheme
	return d
}

// AddDefaultSecurity appends a default security alternative with one named scheme
// and optional scopes, and returns d.
func (d *Document) AddDefaultSecurity(name string, scopes ...string) *Document {
	if scopes == nil {
		scopes = []string{}
	} else {
		scopes = slices.Clone(scopes)
	}
	d.Security = append(d.Security, SecurityRequirement{name: scopes})
	return d
}

// AddSchema adds or replaces a named JSON Schema component and returns d.
func (d *Document) AddSchema(name string, schema any) *Document {
	if d.Components.Schemas == nil {
		d.Components.Schemas = make(map[string]any)
	}
	d.Components.Schemas[name] = cloneJSONValue(schema)
	return d
}

// AddOperation adds or replaces an operation on a path and returns d.
func (d *Document) AddOperation(method HTTPMethod, path string, operation *Operation) *Document {
	d.InsertOperation(method, path, operation)
	return d
}

// InsertOperation inserts an operation on path for method and returns the
// previous operation if one existed.
func (d *Document) InsertOperation(method HTTPMethod, path string, operation *Operation) *Operation {
	if d.Paths == nil {
		d.Paths = make(map[string]*PathItem)
	}
	item, ok := d.Paths[path]
	if !ok || item == nil {
		item = NewPathItem()
		d.Paths[path] = item
	}
	if item.Operations == nil {
		item.Operations = make(map[HTTPMethod]*Operation)
	}
	prev := item.Operations[method]
	item.Operations[method] = operation.clone()
	return prev
}

// Operation returns the stored [*Operation] for method and path for in-place editing,
// or nil if no such operation exists.
func (d *Document) Operation(method HTTPMethod, path string) *Operation {
	if d == nil || d.Paths == nil {
		return nil
	}
	item := d.Paths[path]
	if item == nil || item.Operations == nil {
		return nil
	}
	return item.Operations[method]
}

// AddRoute adds or replaces an operation with a tag, summary, required string
// path parameters for every {param} segment in path, and a 200 OK response.
func (d *Document) AddRoute(method HTTPMethod, path, tag, summary string) *Document {
	op := RouteOperation(path)
	if tag != "" {
		op.WithTag(tag)
	}
	if summary != "" {
		op.WithSummary(summary)
	}
	return d.AddOperation(method, path, op)
}

// RouteOperation constructs a baseline [Operation] with a 200 OK response and
// required string path parameters for each template parameter in path.
func RouteOperation(path string) *Operation {
	op := NewOperation().WithResponse("200", NewResponse("OK"))
	if names, err := PathParameters(path); err == nil {
		for _, name := range names {
			op.WithParameter(PathParameter(name, InlineSchema(map[string]any{"type": "string"})))
		}
	}
	return op
}

// Clone returns a deep copy of d.
func (d *Document) Clone() *Document {
	if d == nil {
		return nil
	}
	out := &Document{
		Info:     d.Info,
		Servers:  slices.Clone(d.Servers),
		Tags:     slices.Clone(d.Tags),
		Paths:    make(map[string]*PathItem, len(d.Paths)),
		Security: cloneSecurityRequirements(d.Security),
		Components: Components{
			Schemas:         make(map[string]any, len(d.Components.Schemas)),
			SecuritySchemes: make(map[string]SecurityScheme, len(d.Components.SecuritySchemes)),
		},
	}
	if d.Info.Contact != nil {
		c := *d.Info.Contact
		out.Info.Contact = &c
	}
	if d.Info.License != nil {
		l := *d.Info.License
		out.Info.License = &l
	}
	for path, item := range d.Paths {
		out.Paths[path] = item.clone()
	}
	for name, schema := range d.Components.Schemas {
		out.Components.Schemas[name] = cloneJSONValue(schema)
	}
	for name, scheme := range d.Components.SecuritySchemes {
		out.Components.SecuritySchemes[name] = scheme
	}
	return out
}

// Validate checks document structure, path templates, parameters, operation IDs,
// local schema references, and security scheme references.
func (d *Document) Validate() error {
	return validateDocument(d)
}

// MarshalJSON encodes d as deterministic OpenAPI 3.1.0 JSON.
// Note that MarshalJSON does not call [Document.Validate]; prefer [Document.ToJSON]
// or [Document.ToJSONPretty] when validation before serialization is required.
func (d Document) MarshalJSON() ([]byte, error) {
	type docWire struct {
		OpenAPI    string                `json:"openapi"`
		Info       Info                  `json:"info"`
		Servers    []Server              `json:"servers,omitempty"`
		Tags       []Tag                 `json:"tags,omitempty"`
		Paths      map[string]*PathItem  `json:"paths"`
		Components *Components           `json:"components,omitempty"`
		Security   []SecurityRequirement `json:"security,omitempty"`
	}
	paths := d.Paths
	if paths == nil {
		paths = map[string]*PathItem{}
	}
	var components *Components
	if !d.Components.IsEmpty() {
		c := d.Components
		components = &c
	}
	return marshalCompact(docWire{
		OpenAPI:    "3.1.0",
		Info:       d.Info,
		Servers:    d.Servers,
		Tags:       d.Tags,
		Paths:      paths,
		Components: components,
		Security:   d.Security,
	})
}

// ToJSON validates d and serializes it as compact, deterministic OpenAPI 3.1.0 JSON.
func (d *Document) ToJSON() (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}
	b, err := marshalCompact(*d)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrSerialization, err)
	}
	return string(b), nil
}

// ToJSONPretty validates d and serializes it as indented, deterministic OpenAPI 3.1.0 JSON.
func (d *Document) ToJSONPretty() (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}
	compact, err := marshalCompact(*d)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrSerialization, err)
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, compact, "", "  "); err != nil {
		return "", fmt.Errorf("%w: %w", ErrSerialization, err)
	}
	return buf.String(), nil
}

// Handler validates and pre-renders d once, returning a net/http handler that
// serves GET and HEAD requests with [OpenAPIJSONContentType] and
// Cache-Control: public, max-age=300.
func (d *Document) Handler() (http.Handler, error) {
	rendered, err := d.ToJSON()
	if err != nil {
		return nil, err
	}
	payload := []byte(rendered)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", OpenAPIJSONContentType)
		w.Header().Set("Cache-Control", "public, max-age=300")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(payload)
		}
	}), nil
}

// PathItem holds shared parameters and HTTP operations for one path template.
type PathItem struct {
	// Parameters apply to every operation on this path unless overridden.
	Parameters []Parameter
	// Operations maps HTTP methods to their operations.
	Operations map[HTTPMethod]*Operation
}

// NewPathItem creates an empty [PathItem].
func NewPathItem() *PathItem {
	return &PathItem{
		Operations: make(map[HTTPMethod]*Operation),
	}
}

// WithParameter appends a shared parameter to p and returns p.
func (p *PathItem) WithParameter(parameter Parameter) *PathItem {
	p.Parameters = append(p.Parameters, parameter)
	return p
}

func (p *PathItem) clone() *PathItem {
	if p == nil {
		return nil
	}
	out := &PathItem{
		Operations: make(map[HTTPMethod]*Operation, len(p.Operations)),
	}
	if len(p.Parameters) > 0 {
		out.Parameters = make([]Parameter, len(p.Parameters))
		for i, param := range p.Parameters {
			out.Parameters[i] = Parameter{
				Name:        param.Name,
				Location:    param.Location,
				Required:    param.Required,
				Description: param.Description,
				Schema:      InlineSchema(param.Schema.value),
			}
		}
	}
	for method, op := range p.Operations {
		out.Operations[method] = op.clone()
	}
	return out
}

// MarshalJSON flattens operations alongside optional shared parameters in
// deterministic OpenAPI 3.1 order.
func (p PathItem) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	wrote := false
	if len(p.Parameters) > 0 {
		b, err := marshalCompact(p.Parameters)
		if err != nil {
			return nil, err
		}
		buf.WriteString(`"parameters":`)
		buf.Write(b)
		wrote = true
	}
	for _, method := range canonicalMethods {
		op, ok := p.Operations[method]
		if !ok || op == nil {
			continue
		}
		if wrote {
			buf.WriteByte(',')
		}
		key, err := marshalCompact(string(method))
		if err != nil {
			return nil, err
		}
		val, err := marshalCompact(*op)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(val)
		wrote = true
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// Components holds reusable JSON Schemas and security schemes shared across operations.
type Components struct {
	// Schemas maps component names to JSON Schema objects or booleans.
	Schemas map[string]any `json:"schemas,omitempty"`
	// SecuritySchemes maps scheme names to their definitions.
	SecuritySchemes map[string]SecurityScheme `json:"securitySchemes,omitempty"`
}

// IsEmpty reports whether c defines neither schemas nor security schemes.
func (c Components) IsEmpty() bool {
	return len(c.Schemas) == 0 && len(c.SecuritySchemes) == 0
}
