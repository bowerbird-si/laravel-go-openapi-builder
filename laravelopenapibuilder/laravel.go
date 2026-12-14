package laravelopenapibuilder

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	openapibuilder "github.com/bowerbird-si/laravel-go-openapi-builder"
)

// OpenAPIJSONContentType is the media type served by [OpenAPIResponse] and
// [ServeOpenAPIJSON].
const OpenAPIJSONContentType = openapibuilder.OpenAPIJSONContentType

// ErrNilRouter is returned when [ServeOpenAPIJSON] or [ImportRoutes] receives a
// nil router or nil [RouteSource] (including a typed nil pointer).
var ErrNilRouter = errors.New("laravelopenapibuilder: router is nil")

// RouteSource provides registered Laravel for Go routes for introspection.
// Both *laravel.App and *routing.Router implement RouteSource.
type RouteSource interface {
	Routes() []web.Route
}

// RouteImportOptions configures filtering and conflict handling when importing
// Laravel for Go routes into an [openapibuilder.Document]. The zero value
// imports all non-wildcard, non-fallback routes, skips HEAD paired with GET,
// and preserves existing manual operations.
type RouteImportOptions struct {
	hasPrefix         bool
	prefix            string
	excludedPrefixes  []string
	includeHead       bool
	defaultTag        string
	overwriteExisting bool
}

// NewRouteImportOptions returns default [RouteImportOptions].
func NewRouteImportOptions() RouteImportOptions {
	return RouteImportOptions{}
}

// WithPrefix returns a copy of o that includes only paths at or below prefix
// on a path-segment boundary.
func (o RouteImportOptions) WithPrefix(prefix string) RouteImportOptions {
	o.hasPrefix = true
	o.prefix = normalizePrefix(prefix)
	return o
}

// ExcludePrefix returns a copy of o that skips paths at or below prefix on a
// path-segment boundary. Call repeatedly to exclude several prefixes.
func (o RouteImportOptions) ExcludePrefix(prefix string) RouteImportOptions {
	o.excludedPrefixes = append(slices.Clone(o.excludedPrefixes), normalizePrefix(prefix))
	return o
}

// IncludeHead returns a copy of o controlling whether HEAD is imported when
// Laravel reports it alongside GET. Standalone HEAD routes are always imported.
func (o RouteImportOptions) IncludeHead(include bool) RouteImportOptions {
	o.includeHead = include
	return o
}

// WithDefaultTag returns a copy of o that attaches tag to each imported operation.
func (o RouteImportOptions) WithDefaultTag(tag string) RouteImportOptions {
	o.defaultTag = tag
	return o
}

// OverwriteExisting returns a copy of o controlling whether imported routes
// replace existing operations on the same method and path. By default existing
// manual operations are preserved.
func (o RouteImportOptions) OverwriteExisting(overwrite bool) RouteImportOptions {
	o.overwriteExisting = overwrite
	return o
}

func (o RouteImportOptions) includes(path string) bool {
	if o.hasPrefix && !matchesPrefix(path, o.prefix) {
		return false
	}
	for _, excluded := range o.excludedPrefixes {
		if matchesPrefix(path, excluded) {
			return false
		}
	}
	return true
}

// ImportRoutes introspects routes from source (such as *laravel.App or
// *routing.Router), validates the resulting document, and returns the number of
// operations inserted or replaced. If validation fails, doc is left untouched.
func ImportRoutes(
	doc *openapibuilder.Document,
	source RouteSource,
	options RouteImportOptions,
) (int, error) {
	if doc == nil {
		return 0, openapibuilder.ErrNilDocument
	}
	if isNilRouteSource(source) {
		return 0, ErrNilRouter
	}
	return ImportRouteList(doc, source.Routes(), options)
}

func isNilRouteSource(source RouteSource) bool {
	if source == nil {
		return true
	}
	v := reflect.ValueOf(source)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map, reflect.Func, reflect.Chan:
		return v.IsNil()
	default:
		return false
	}
}

// ImportRouteList imports routes from a slice of [web.Route] values, returning
// the number of operations inserted or replaced.
//
// Trailing optional segments ({slug?}) expand into one path per accepted length.
// Catch-all wildcards ({path...}, {*path}, *path) and Laravel fallback routes
// ({fallback...}) are skipped. If validation fails, doc is left untouched.
func ImportRouteList(
	doc *openapibuilder.Document,
	routes []web.Route,
	options RouteImportOptions,
) (int, error) {
	if doc == nil {
		return 0, openapibuilder.ErrNilDocument
	}
	updated := doc.Clone()
	usedIDs := make(map[string]struct{})
	for _, item := range updated.Paths {
		if item == nil {
			continue
		}
		for _, op := range item.Operations {
			if op != nil && op.OperationID != "" {
				usedIDs[op.OperationID] = struct{}{}
			}
		}
	}

	count := 0
	for _, route := range routes {
		methods := openapiMethods(route, options.includeHead)
		for _, path := range openapiPaths(route) {
			if !options.includes(path) {
				continue
			}
			for _, method := range methods {
				existing := updated.Operation(method, path)
				if existing != nil && !options.overwriteExisting {
					continue
				}
				var id string
				if existing != nil && existing.OperationID != "" {
					id = existing.OperationID
				} else {
					id = operationID(usedIDs, method, path)
				}
				op := openapibuilder.RouteOperation(path).WithOperationID(id)
				if options.defaultTag != "" {
					op.WithTag(options.defaultTag)
				}
				updated.InsertOperation(method, path, op)
				count++
			}
		}
	}

	if err := updated.Validate(); err != nil {
		return 0, err
	}
	*doc = *updated
	return count, nil
}

// OpenAPIResponse validates doc and returns a 200 OK [*web.Response] carrying
// its compact OpenAPI 3.1.0 JSON with [OpenAPIJSONContentType] and
// Cache-Control: public, max-age=300.
func OpenAPIResponse(doc *openapibuilder.Document) (*web.Response, error) {
	raw, err := doc.ToJSON()
	if err != nil {
		return nil, err
	}
	return renderedResponse([]byte(raw)), nil
}

// ServeOpenAPIJSON validates and serializes doc once, then registers a GET
// route on router at path serving the cached OpenAPI 3.1.0 JSON bytes.
func ServeOpenAPIJSON(router *routing.Router, path string, doc *openapibuilder.Document) error {
	if router == nil {
		return ErrNilRouter
	}
	raw, err := doc.ToJSON()
	if err != nil {
		return err
	}
	payload := []byte(raw)
	router.Get(path, func(*web.Request) *web.Response {
		return renderedResponse(bytes.Clone(payload))
	})
	return nil
}

func renderedResponse(body []byte) *web.Response {
	header := http.Header{}
	header.Set("Content-Type", OpenAPIJSONContentType)
	header.Set("Cache-Control", "public, max-age=300")
	return &web.Response{
		Status: http.StatusOK,
		Header: header,
		Body:   body,
	}
}

func normalizePrefix(prefix string) string {
	trimmed := strings.Trim(prefix, "/")
	if trimmed == "" {
		return "/"
	}
	parts := strings.Split(trimmed, "/")
	for i, part := range parts {
		parts[i] = encodeStaticText(part)
	}
	return "/" + strings.Join(parts, "/")
}

func matchesPrefix(path, prefix string) bool {
	if prefix == "/" || path == prefix {
		return true
	}
	rest, ok := strings.CutPrefix(path, prefix)
	return ok && strings.HasPrefix(rest, "/")
}

func openapiMethods(route web.Route, includeHead bool) []openapibuilder.HTTPMethod {
	var methods []openapibuilder.HTTPMethod
	isAny := len(route.Methods) == 0
	if !isAny {
		for _, m := range route.Methods {
			if strings.EqualFold(m, "ANY") {
				isAny = true
				break
			}
		}
	}

	if isAny {
		// Router.Any covers these seven methods, matching laravel-rust-openapi-builder.
		methods = []openapibuilder.HTTPMethod{
			openapibuilder.MethodGet,
			openapibuilder.MethodHead,
			openapibuilder.MethodPost,
			openapibuilder.MethodPut,
			openapibuilder.MethodPatch,
			openapibuilder.MethodDelete,
			openapibuilder.MethodOptions,
		}
	} else {
		seen := make(map[openapibuilder.HTTPMethod]struct{}, len(route.Methods))
		for _, raw := range route.Methods {
			parsed, err := openapibuilder.ParseHTTPMethod(raw)
			if err != nil {
				continue
			}
			if _, dup := seen[parsed]; dup {
				continue
			}
			seen[parsed] = struct{}{}
			methods = append(methods, parsed)
		}
	}

	skipHead := !includeHead && slices.Contains(methods, openapibuilder.MethodGet)
	if !skipHead {
		return methods
	}
	filtered := make([]openapibuilder.HTTPMethod, 0, len(methods))
	for _, m := range methods {
		if m != openapibuilder.MethodHead {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

func openapiPaths(route web.Route) []string {
	uri := strings.Trim(route.URI, "/")
	if uri == "" {
		return []string{"/"}
	}

	var paths []string
	var current strings.Builder
	optionalTail := false

	for _, rawSegment := range strings.Split(uri, "/") {
		seg, optional, ok := translateSegment(rawSegment)
		if !ok {
			return nil
		}
		if optional {
			if current.Len() == 0 {
				paths = append(paths, "/")
			} else {
				paths = append(paths, current.String())
			}
			optionalTail = true
		} else if optionalTail {
			return nil
		}
		current.WriteByte('/')
		current.WriteString(seg)
	}

	if current.Len() == 0 {
		paths = append(paths, "/")
	} else {
		paths = append(paths, current.String())
	}

	valid := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, err := openapibuilder.PathParameters(p); err == nil {
			valid = append(valid, p)
		}
	}
	return valid
}

func translateSegment(segment string) (translated string, optional bool, ok bool) {
	if segment == "" {
		return "", false, false
	}
	if segment[0] == '*' || segment[0] == ':' {
		return "", false, false
	}

	var staticText strings.Builder
	for i := 0; i < len(segment); i++ {
		ch := segment[i]
		if (ch == '{' || ch == '}') && i+1 < len(segment) && segment[i+1] == ch {
			staticText.WriteByte(ch)
			i++
			continue
		}
		if ch == '{' {
			rest, hasClose := strings.CutSuffix(segment[i+1:], "}")
			if !hasClose {
				return "", false, false
			}
			// Go wildcard / catch-all / fallback: {path...}, {fallback...}
			if strings.HasSuffix(rest, "...") {
				return "", false, false
			}
			isOpt := strings.HasSuffix(rest, "?")
			name := strings.TrimSuffix(rest, "?")
			if base, _, hasColon := strings.Cut(name, ":"); hasColon {
				name = base
			}
			if name == "" || strings.ContainsAny(name, "*{}?") || (isOpt && staticText.Len() > 0) {
				return "", false, false
			}
			return encodeStaticText(staticText.String()) + "{" + name + "}", isOpt, true
		}
		if ch == '}' {
			return "", false, false
		}
		staticText.WriteByte(ch)
	}
	return encodeStaticText(staticText.String()), false, true
}

func encodeStaticText(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if ch <= ' ' || ch >= 0x7f || strings.IndexByte("\"#<>?^`{}", ch) >= 0 {
			fmt.Fprintf(&b, "%%%02X", ch)
		} else {
			b.WriteByte(ch)
		}
	}
	return b.String()
}

func operationID(used map[string]struct{}, method openapibuilder.HTTPMethod, path string) string {
	var b strings.Builder
	b.WriteString(method.String())

	inPart := false
	for i := 0; i < len(path); i++ {
		ch := path[i]
		isAlnum := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
		if isAlnum {
			if !inPart {
				b.WriteByte('_')
				inPart = true
			}
			b.WriteByte(ch)
		} else {
			inPart = false
		}
	}

	base := b.String()
	if _, exists := used[base]; !exists {
		used[base] = struct{}{}
		return base
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s_%d", base, suffix)
		if _, exists := used[candidate]; !exists {
			used[candidate] = struct{}{}
			return candidate
		}
	}
}
