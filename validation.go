package openapibuilder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PathParameters validates an OpenAPI path template and returns its template
// parameter names in order of appearance.
func PathParameters(path string) ([]string, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("%w: %q", ErrInvalidPath, path)
	}
	for _, r := range path {
		if unicode.IsSpace(r) || unicode.IsControl(r) || r == '?' || r == '#' {
			return nil, fmt.Errorf("%w: %q", ErrInvalidPath, path)
		}
	}

	var names []string
	seen := make(map[string]struct{})
	start := -1
	for i, r := range path {
		switch {
		case r == '{' && start == -1:
			start = i + 1
		case r == '}' && start != -1 && start < i:
			name := path[start:i]
			if _, dup := seen[name]; dup {
				return nil, fmt.Errorf("%w: path %q repeats %q", ErrDuplicatePathTemplateParameter, path, name)
			}
			seen[name] = struct{}{}
			names = append(names, name)
			start = -1
		case r == '{' || r == '}':
			return nil, fmt.Errorf("%w: %q", ErrInvalidPath, path)
		case r == '/' && start != -1:
			return nil, fmt.Errorf("%w: %q", ErrInvalidPath, path)
		}
	}
	if start != -1 {
		return nil, fmt.Errorf("%w: %q", ErrInvalidPath, path)
	}
	return names, nil
}

func pathShape(path string) string {
	var b strings.Builder
	b.Grow(len(path))
	inside := false
	for _, r := range path {
		switch {
		case r == '{':
			b.WriteString("{}")
			inside = true
		case r == '}':
			inside = false
		case !inside:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// validComponentName reports whether name matches the OpenAPI component key grammar
// ^[a-zA-Z0-9._-]+$.
func validComponentName(name string) bool {
	if len(name) == 0 {
		return false
	}
	for i := 0; i < len(name); i++ {
		b := name[i]
		isAlpha := (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
		isDigit := b >= '0' && b <= '9'
		if !isAlpha && !isDigit && b != '.' && b != '-' && b != '_' {
			return false
		}
	}
	return true
}

func validateDocument(doc *Document) error {
	if doc == nil {
		return ErrNilDocument
	}
	if strings.TrimSpace(doc.Info.Title) == "" {
		return ErrEmptyTitle
	}
	if strings.TrimSpace(doc.Info.Version) == "" {
		return ErrEmptyVersion
	}
	if doc.Info.License != nil {
		if strings.TrimSpace(doc.Info.License.Name) == "" {
			return fmt.Errorf("%w: license name must not be blank", ErrInvalidLicense)
		}
		if doc.Info.License.Identifier != "" && doc.Info.License.URL != "" {
			return fmt.Errorf("%w: identifier and url are mutually exclusive", ErrInvalidLicense)
		}
	}

	for _, name := range sortedMapKeys(doc.Components.Schemas) {
		if !validComponentName(name) {
			return fmt.Errorf("%w: %q", ErrInvalidComponentName, name)
		}
	}
	for _, name := range sortedMapKeys(doc.Components.SecuritySchemes) {
		if !validComponentName(name) {
			return fmt.Errorf("%w: %q", ErrInvalidComponentName, name)
		}
		if err := validateSecurityScheme(name, doc.Components.SecuritySchemes[name]); err != nil {
			return err
		}
	}
	if err := validateSecurity(doc, doc.Security); err != nil {
		return err
	}
	for _, name := range sortedMapKeys(doc.Components.Schemas) {
		if err := validateSchema(doc, doc.Components.Schemas[name]); err != nil {
			return err
		}
	}

	ids := make(map[string]struct{})
	shapes := make(map[string]string)

	for _, path := range sortedMapKeys(doc.Paths) {
		item := doc.Paths[path]
		names, err := PathParameters(path)
		if err != nil {
			return err
		}
		shape := pathShape(path)
		if first, exists := shapes[shape]; exists {
			return fmt.Errorf("%w: %q and %q", ErrConflictingPaths, first, path)
		}
		shapes[shape] = path

		if item == nil {
			return fmt.Errorf("%w: path %q has nil PathItem", ErrInvalidPath, path)
		}
		shared, err := validateParameters(doc, path, names, item.Parameters)
		if err != nil {
			return err
		}

		// Validate any unsupported HTTP method keys present in the map.
		for method := range item.Operations {
			if !method.Valid() {
				return fmt.Errorf("%w: %q on %q", ErrUnsupportedMethod, string(method), path)
			}
		}

		for _, method := range canonicalMethods {
			op, ok := item.Operations[method]
			if !ok || op == nil {
				continue
			}
			if op.OperationID != "" {
				if _, dup := ids[op.OperationID]; dup {
					return fmt.Errorf("%w: %q", ErrDuplicateOperationID, op.OperationID)
				}
				ids[op.OperationID] = struct{}{}
			}
			local, err := validateParameters(doc, path, names, op.Parameters)
			if err != nil {
				return err
			}
			for _, name := range names {
				key := paramKey{name: name, location: ParameterInPath}
				_, inLocal := local[key]
				_, inShared := shared[key]
				if !inLocal && !inShared {
					return fmt.Errorf("%w: %s %q is missing %q", ErrMissingPathParameter, method, path, name)
				}
			}
			if len(op.Responses) == 0 {
				return fmt.Errorf("%w: %s %q", ErrEmptyResponses, method, path)
			}
			if op.RequestBody != nil {
				if len(op.RequestBody.Content) == 0 {
					return fmt.Errorf("%w: %s %q", ErrEmptyRequestContent, method, path)
				}
				if err := validateContent(doc, op.RequestBody.Content); err != nil {
					return err
				}
			}
			for _, status := range sortedMapKeys(op.Responses) {
				resp := op.Responses[status]
				if !validStatus(status) {
					return fmt.Errorf("%w: %q on %s %q", ErrInvalidStatusCode, status, method, path)
				}
				if resp == nil {
					return fmt.Errorf("%w: status %q on %s %q has nil Response", ErrEmptyResponses, status, method, path)
				}
				for _, headerName := range sortedMapKeys(resp.Headers) {
					if err := validateSchema(doc, resp.Headers[headerName].Schema.value); err != nil {
						return err
					}
				}
				if err := validateContent(doc, resp.Content); err != nil {
					return err
				}
			}
			if op.Security != nil {
				if err := validateSecurity(doc, op.Security); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateSecurityScheme(name string, s SecurityScheme) error {
	switch s.schemeType {
	case "http":
		if strings.TrimSpace(s.scheme) == "" {
			return fmt.Errorf("%w: %q missing http scheme", ErrInvalidSecurityScheme, name)
		}
		return nil
	case "apiKey":
		if strings.TrimSpace(s.name) == "" {
			return fmt.Errorf("%w: %q missing apiKey name", ErrInvalidSecurityScheme, name)
		}
		if s.location != "header" && s.location != "query" && s.location != "cookie" {
			return fmt.Errorf("%w: %q invalid apiKey location %q", ErrInvalidSecurityScheme, name, s.location)
		}
		return nil
	default:
		return fmt.Errorf("%w: %q has unsupported type %q", ErrInvalidSecurityScheme, name, s.schemeType)
	}
}

type paramKey struct {
	name     string
	location ParameterLocation
}

func validateParameters(
	doc *Document,
	path string,
	templateNames []string,
	parameters []Parameter,
) (map[paramKey]struct{}, error) {
	declared := make(map[paramKey]struct{}, len(parameters))
	for _, param := range parameters {
		if !param.Location.Valid() {
			return nil, fmt.Errorf("%w: %q on %q", ErrInvalidParameterLocation, string(param.Location), path)
		}
		key := paramKey{name: param.Name, location: param.Location}
		if _, dup := declared[key]; dup {
			return nil, fmt.Errorf("%w: %q on path %q", ErrDuplicateParameter, param.Name, path)
		}
		declared[key] = struct{}{}

		if param.Location == ParameterInPath {
			if !slices.Contains(templateNames, param.Name) {
				return nil, fmt.Errorf("%w: %q on path %q", ErrExtraPathParameter, param.Name, path)
			}
			if !param.Required {
				return nil, fmt.Errorf("%w: %q on path %q", ErrOptionalPathParameter, param.Name, path)
			}
		}
		if err := validateSchema(doc, param.Schema.value); err != nil {
			return nil, err
		}
	}
	return declared, nil
}

func validStatus(status string) bool {
	if status == "default" {
		return true
	}
	if len(status) != 3 {
		return false
	}
	if status[0] < '1' || status[0] > '5' {
		return false
	}
	if status[1] == 'X' && status[2] == 'X' {
		return true
	}
	return status[1] >= '0' && status[1] <= '9' && status[2] >= '0' && status[2] <= '9'
}

func validateContent(doc *Document, content map[string]MediaType) error {
	for _, mediaType := range sortedMapKeys(content) {
		media := content[mediaType]
		if media.Schema != nil {
			if err := validateSchema(doc, media.Schema.value); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateSecurity(doc *Document, alternatives []SecurityRequirement) error {
	for _, req := range alternatives {
		for _, name := range sortedMapKeys(req) {
			if _, ok := doc.Components.SecuritySchemes[name]; !ok {
				return fmt.Errorf("%w: %q", ErrMissingSecurityScheme, name)
			}
		}
	}
	return nil
}

func validateSchema(doc *Document, schema any) error {
	normalized, err := normalizeSchemaInput(schema)
	if err != nil {
		return err
	}
	if !isSchemaValue(normalized) {
		return fmt.Errorf("%w: schema must be a JSON object or boolean, got %T", ErrInvalidSchemaType, schema)
	}
	return validateNormalizedSchema(doc, normalized)
}

func validateNormalizedSchema(doc *Document, schema any) error {
	if !isSchemaValue(schema) {
		return fmt.Errorf("%w: schema must be a JSON object or boolean, got %T", ErrInvalidSchemaType, schema)
	}
	obj, ok := schema.(map[string]any)
	if !ok {
		return nil
	}
	// Embedded resources declare their own reference base and dialect; do not
	// resolve their local fragments against the outer OpenAPI document.
	if _, hasID := obj["$id"]; hasID {
		return nil
	}
	for _, keyword := range []string{"$ref", "$dynamicRef"} {
		if ref, ok := obj[keyword].(string); ok {
			if fragment, isLocal := strings.CutPrefix(ref, "#"); isLocal {
				decoded, decodedOK := decodeFragment(fragment)
				pointer := fragment
				if decodedOK {
					pointer = decoded
				}
				if tail, isComp := strings.CutPrefix(pointer, "/components/schemas/"); isComp {
					name, suffix := splitPointer(tail)
					if !decodedOK {
						return fmt.Errorf("%w: %q", ErrDanglingSchemaRef, ref)
					}
					root, exists := doc.Components.Schemas[unescapeToken(name)]
					if !exists {
						return fmt.Errorf("%w: %q", ErrDanglingSchemaRef, ref)
					}
					normalizedRoot, err := normalizeSchemaInput(root)
					if err != nil {
						return err
					}
					target, found := resolvePointer(normalizedRoot, suffix)
					if !found || !isSchemaValue(target) {
						return fmt.Errorf("%w: %q", ErrDanglingSchemaRef, ref)
					}
				}
			}
		}
	}

	for _, key := range sortedMapKeys(obj) {
		val := obj[key]
		switch schemaChildrenKind(key) {
		case childrenOne:
			if err := validateNormalizedSchema(doc, val); err != nil {
				return err
			}
		case childrenMap:
			if entries, ok := val.(map[string]any); ok {
				for _, childKey := range sortedMapKeys(entries) {
					if err := validateNormalizedSchema(doc, entries[childKey]); err != nil {
						return err
					}
				}
			}
		case childrenArray:
			if entries, ok := val.([]any); ok {
				for _, child := range entries {
					if err := validateNormalizedSchema(doc, child); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// normalizeSchemaInput converts arbitrary Go values (including typed maps such
// as map[string]string) into standard JSON tree types while preserving exact
// numbers via json.Number.
func normalizeSchemaInput(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch v.(type) {
	case bool:
		return v, nil
	}
	b, err := marshalCompact(v)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}
	return out, nil
}

func isSchemaValue(v any) bool {
	switch v.(type) {
	case map[string]any, bool:
		return true
	default:
		return false
	}
}

type childrenKind int

const (
	childrenNone childrenKind = iota
	childrenOne
	childrenMap
	childrenArray
)

func schemaChildrenKind(keyword string) childrenKind {
	switch keyword {
	case "additionalProperties",
		"unevaluatedProperties",
		"propertyNames",
		"items",
		"unevaluatedItems",
		"contains",
		"not",
		"if",
		"then",
		"else",
		"contentSchema":
		return childrenOne
	case "properties", "patternProperties", "dependentSchemas", "$defs", "definitions":
		return childrenMap
	case "allOf", "anyOf", "oneOf", "prefixItems":
		return childrenArray
	default:
		return childrenNone
	}
}

func componentPointer(name string) string {
	return "#" + encodeFragment("/components/schemas/"+escapeToken(name))
}

func escapeToken(token string) string {
	token = strings.ReplaceAll(token, "~", "~0")
	return strings.ReplaceAll(token, "/", "~1")
}

func unescapeToken(token string) string {
	token = strings.ReplaceAll(token, "~1", "/")
	return strings.ReplaceAll(token, "~0", "~")
}

func splitPointer(pointer string) (head, suffix string) {
	if idx := strings.IndexByte(pointer, '/'); idx >= 0 {
		return pointer[:idx], pointer[idx:]
	}
	return pointer, ""
}

func resolvePointer(root any, pointer string) (any, bool) {
	if pointer == "" {
		return root, true
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, false
	}
	cur := root
	for _, rawToken := range strings.Split(pointer[1:], "/") {
		token := unescapeToken(rawToken)
		switch node := cur.(type) {
		case map[string]any:
			next, ok := node[token]
			if !ok {
				return nil, false
			}
			cur = next
		case []any:
			idx, ok := parseRFC6901ArrayIndex(token)
			if !ok || idx >= len(node) {
				return nil, false
			}
			cur = node[idx]
		default:
			return nil, false
		}
	}
	return cur, true
}

// parseRFC6901ArrayIndex parses a JSON Pointer array index: "0" or a non-zero
// unsigned decimal integer without leading zeros or sign characters.
func parseRFC6901ArrayIndex(token string) (int, bool) {
	if token == "" {
		return 0, false
	}
	if token == "0" {
		return 0, true
	}
	if token[0] < '1' || token[0] > '9' {
		return 0, false
	}
	for i := 1; i < len(token); i++ {
		if token[i] < '0' || token[i] > '9' {
			return 0, false
		}
	}
	idx, err := strconv.Atoi(token)
	if err != nil || idx < 0 {
		return 0, false
	}
	return idx, true
}

func encodeFragment(fragment string) string {
	var b strings.Builder
	b.Grow(len(fragment))
	for i := 0; i < len(fragment); i++ {
		ch := fragment[i]
		isAlpha := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
		isDigit := ch >= '0' && ch <= '9'
		if isAlpha || isDigit || ch == '/' || ch == '-' || ch == '.' || ch == '_' || ch == '~' {
			b.WriteByte(ch)
		} else {
			fmt.Fprintf(&b, "%%%02X", ch)
		}
	}
	return b.String()
}

func decodeFragment(fragment string) (string, bool) {
	out := make([]byte, 0, len(fragment))
	for i := 0; i < len(fragment); i++ {
		if fragment[i] == '%' {
			if i+2 >= len(fragment) {
				return "", false
			}
			hi := hexVal(fragment[i+1])
			lo := hexVal(fragment[i+2])
			if hi < 0 || lo < 0 {
				return "", false
			}
			out = append(out, byte(hi*16+lo))
			i += 2
		} else {
			out = append(out, fragment[i])
		}
	}
	if !utf8.Valid(out) {
		return "", false
	}
	return string(out), true
}

func hexVal(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case b >= 'a' && b <= 'f':
		return int(b-'a') + 10
	case b >= 'A' && b <= 'F':
		return int(b-'A') + 10
	default:
		return -1
	}
}
