package openapibuilder

import (
	"encoding"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SchemaProvider lets a Go type supply a custom Draft 2020-12 JSON Schema
// (typically a map[string]any or bool) instead of using reflection.
type SchemaProvider interface {
	OpenAPISchema() any
}

// SchemaNamer lets a Go type customize the default component name used by
// [RegisterSchema] and [Document.RegisterSchema].
type SchemaNamer interface {
	OpenAPISchemaName() string
}

var (
	timeType          = reflect.TypeFor[time.Time]()
	durationType      = reflect.TypeFor[time.Duration]()
	rawMessageType    = reflect.TypeFor[json.RawMessage]()
	jsonNumberType    = reflect.TypeFor[json.Number]()
	schemaProviderTyp = reflect.TypeFor[SchemaProvider]()
	schemaNamerTyp    = reflect.TypeFor[SchemaNamer]()
	textMarshalerTyp  = reflect.TypeFor[encoding.TextMarshaler]()
)

// RegisterSchema derives a Draft 2020-12 JSON Schema for type T, hoists nested
// definitions into doc.Components.Schemas, rewrites local references, and
// returns the assigned component name.
func RegisterSchema[T any](doc *Document) (string, error) {
	if doc == nil {
		return "", ErrNilDocument
	}
	t := reflect.TypeFor[T]()
	return doc.registerType(t, componentName(defaultSchemaName(t)))
}

// RegisterSchemaNamed derives a Draft 2020-12 JSON Schema for type T under a
// caller-supplied base name, allocating a deterministic numeric suffix if the
// base name is already in use.
func RegisterSchemaNamed[T any](doc *Document, name string) (string, error) {
	if doc == nil {
		return "", ErrNilDocument
	}
	return doc.registerType(reflect.TypeFor[T](), name)
}

// RegisterSchema derives and registers a Draft 2020-12 JSON Schema for v (a Go
// value, typed nil pointer, or reflect.Type), returning the assigned component name.
func (d *Document) RegisterSchema(v any) (string, error) {
	if d == nil {
		return "", ErrNilDocument
	}
	t, err := typeOfValue(v)
	if err != nil {
		return "", err
	}
	return d.registerType(t, componentName(defaultSchemaName(t)))
}

// RegisterSchemaNamed derives and registers a Draft 2020-12 JSON Schema for v
// under a caller-supplied base name, returning the assigned component name.
func (d *Document) RegisterSchemaNamed(name string, v any) (string, error) {
	if d == nil {
		return "", ErrNilDocument
	}
	t, err := typeOfValue(v)
	if err != nil {
		return "", err
	}
	return d.registerType(t, name)
}

// WithSchema registers a derived schema for v and returns d for chaining.
func (d *Document) WithSchema(v any) (*Document, error) {
	if _, err := d.RegisterSchema(v); err != nil {
		return nil, err
	}
	return d, nil
}

func typeOfValue(v any) (reflect.Type, error) {
	if v == nil {
		return nil, fmt.Errorf("%w: nil value", ErrInvalidSchemaType)
	}
	if t, ok := v.(reflect.Type); ok {
		if t == nil {
			return nil, fmt.Errorf("%w: nil reflect.Type", ErrInvalidSchemaType)
		}
		return t, nil
	}
	return reflect.TypeOf(v), nil
}

func (d *Document) registerType(t reflect.Type, baseName string) (string, error) {
	if !validComponentName(baseName) {
		return "", fmt.Errorf("%w: %q", ErrInvalidComponentName, baseName)
	}
	root, err := deriveRootSchema(t)
	if err != nil {
		return "", err
	}

	if d.Components.Schemas == nil {
		d.Components.Schemas = make(map[string]any)
	}

	used := make(map[string]struct{}, len(d.Components.Schemas))
	for existing := range d.Components.Schemas {
		used[existing] = struct{}{}
	}

	allocatedRoot := allocateName(used, baseName)
	defs := make(map[string]extractedDef)
	extractDefinitions(root, "", defs)

	locations := map[string]string{"": allocatedRoot}
	for _, pointer := range sortedMapKeys(defs) {
		def := defs[pointer]
		locations[pointer] = allocateName(used, componentName(def.baseName))
	}

	rewriteReferences(root, locations)
	for _, pointer := range sortedMapKeys(defs) {
		def := defs[pointer]
		rewriteReferences(def.schema, locations)
		if component, ok := locations[pointer]; ok {
			d.Components.Schemas[component] = def.schema
		}
	}
	d.Components.Schemas[allocatedRoot] = root
	return allocatedRoot, nil
}

type extractedDef struct {
	baseName string
	schema   any
}

func componentName(name string) string {
	if name == "" {
		return "Schema"
	}
	var b strings.Builder
	b.Grow(len(name))
	for i := 0; i < len(name); i++ {
		ch := name[i]
		isAlpha := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
		isDigit := ch >= '0' && ch <= '9'
		if isAlpha || isDigit || ch == '.' || ch == '-' || ch == '_' {
			b.WriteByte(ch)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func allocateName(used map[string]struct{}, base string) string {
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

func unwrapPointers(t reflect.Type) (reflect.Type, error) {
	seen := make(map[reflect.Type]bool)
	for t != nil && t.Kind() == reflect.Pointer {
		if seen[t] {
			return nil, fmt.Errorf("%w: cyclic pointer type %s", ErrInvalidSchemaType, t)
		}
		seen[t] = true
		t = t.Elem()
	}
	return t, nil
}

func isInterfaceOrPtrToInterface(t reflect.Type) bool {
	if t == nil {
		return false
	}
	if t.Kind() == reflect.Interface {
		return true
	}
	if t.Kind() == reflect.Pointer {
		base, err := unwrapPointers(t)
		return err != nil || (base != nil && base.Kind() == reflect.Interface)
	}
	return false
}

func hasEmbeddedInterface(t, iface reflect.Type) bool {
	return hasEmbeddedInterfaceSeen(t, iface, make(map[reflect.Type]bool))
}

func hasEmbeddedInterfaceSeen(t, iface reflect.Type, seen map[reflect.Type]bool) bool {
	if t == nil {
		return false
	}
	for t.Kind() == reflect.Pointer {
		if seen[t] {
			return false
		}
		seen[t] = true
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return false
	}
	seen[t] = true
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.Anonymous {
			continue
		}
		ft := sf.Type
		if ft.Kind() == reflect.Interface && ft.Implements(iface) {
			return true
		}
		if hasEmbeddedInterfaceSeen(ft, iface, seen) {
			return true
		}
	}
	return false
}

func safeCallSchemaNamer(namer SchemaNamer, guarded bool) (name string, ok bool) {
	if guarded {
		defer func() {
			if recover() != nil {
				name = ""
				ok = false
			}
		}()
	}
	name = namer.OpenAPISchemaName()
	return name, name != ""
}

func safeCallSchemaProvider(provider SchemaProvider, guarded bool) (raw any, ok bool) {
	if guarded {
		defer func() {
			if recover() != nil {
				raw = nil
				ok = false
			}
		}()
	}
	return provider.OpenAPISchema(), true
}

func customSchemaName(t reflect.Type) (string, bool) {
	if t == nil || isInterfaceOrPtrToInterface(t) {
		return "", false
	}
	guarded := hasEmbeddedInterface(t, schemaNamerTyp)
	if t.Implements(schemaNamerTyp) {
		var val reflect.Value
		if t.Kind() == reflect.Pointer {
			val = reflect.New(t.Elem())
		} else {
			val = reflect.Zero(t)
		}
		if name, ok := safeCallSchemaNamer(val.Interface().(SchemaNamer), guarded); ok {
			return name, true
		}
	}
	if t.Kind() != reflect.Pointer && reflect.PointerTo(t).Implements(schemaNamerTyp) {
		val := reflect.New(t)
		if name, ok := safeCallSchemaNamer(val.Interface().(SchemaNamer), guarded); ok {
			return name, true
		}
	}
	return "", false
}

func customSchemaValue(t reflect.Type) (any, bool, error) {
	if t == nil || isInterfaceOrPtrToInterface(t) {
		return nil, false, nil
	}
	guarded := hasEmbeddedInterface(t, schemaProviderTyp)
	var (
		raw any
		ok  bool
	)
	switch {
	case t.Implements(schemaProviderTyp):
		if t.Kind() == reflect.Pointer {
			raw, ok = safeCallSchemaProvider(reflect.New(t.Elem()).Interface().(SchemaProvider), guarded)
		} else {
			raw, ok = safeCallSchemaProvider(reflect.Zero(t).Interface().(SchemaProvider), guarded)
		}
	case t.Kind() != reflect.Pointer && reflect.PointerTo(t).Implements(schemaProviderTyp):
		raw, ok = safeCallSchemaProvider(reflect.New(t).Interface().(SchemaProvider), guarded)
	default:
		return nil, false, nil
	}
	if !ok {
		return nil, false, nil
	}
	normalized, err := normalizeSchemaInput(raw)
	if err != nil {
		return nil, true, err
	}
	if !isSchemaValue(normalized) {
		return nil, true, fmt.Errorf("%w: SchemaProvider %s must return a JSON Schema object or boolean", ErrInvalidSchemaType, t)
	}
	return normalized, true, nil
}

func defaultSchemaName(t reflect.Type) string {
	return defaultSchemaNameSeen(t, make(map[reflect.Type]bool))
}

func defaultSchemaNameSeen(t reflect.Type, seen map[reflect.Type]bool) string {
	if t == nil || seen[t] {
		return "Schema"
	}
	seen[t] = true
	if name, ok := customSchemaName(t); ok {
		return name
	}
	if t.Kind() == reflect.Pointer && t.Name() != "" {
		return cleanGenericTypeName(t.Name())
	}
	base, err := unwrapPointers(t)
	if err != nil || base == nil {
		if t.Name() != "" {
			return cleanGenericTypeName(t.Name())
		}
		return "Schema"
	}
	t = base
	if name, ok := customSchemaName(t); ok {
		return name
	}
	if t.Name() != "" {
		return cleanGenericTypeName(t.Name())
	}
	switch t.Kind() {
	case reflect.Slice, reflect.Array:
		if t.Elem().Kind() == reflect.Uint8 && t.Elem().Name() == "uint8" {
			return "Bytes"
		}
		return "Array_of_" + defaultSchemaNameSeen(t.Elem(), seen)
	case reflect.Map:
		return "Map_of_" + defaultSchemaNameSeen(t.Elem(), seen)
	case reflect.Struct:
		return "Object"
	case reflect.Interface:
		return "Any"
	default:
		return "Schema"
	}
}

func cleanGenericTypeName(name string) string {
	idx := strings.IndexByte(name, '[')
	if idx < 0 {
		return name
	}
	base := name[:idx]
	rest := strings.TrimSuffix(name[idx+1:], "]")
	parts := strings.Split(rest, ",")
	cleaned := make([]string, 0, len(parts)+1)
	cleaned = append(cleaned, base)
	for _, part := range parts {
		part = strings.TrimSpace(part)
		part = strings.TrimLeft(part, "*")
		if slash := strings.LastIndexByte(part, '/'); slash >= 0 {
			part = part[slash+1:]
		}
		if dot := strings.LastIndexByte(part, '.'); dot >= 0 {
			part = part[dot+1:]
		}
		if part != "" {
			cleaned = append(cleaned, cleanGenericTypeName(part))
		}
	}
	return strings.Join(cleaned, "_")
}

type schemaDeriver struct {
	rootType  reflect.Type
	defs      map[string]any
	usedDefs  map[string]struct{}
	typeToDef map[reflect.Type]string
}

func deriveRootSchema(t reflect.Type) (any, error) {
	if t == nil {
		return nil, fmt.Errorf("%w: nil type", ErrInvalidSchemaType)
	}
	if custom, ok, err := customSchemaValue(t); ok {
		return custom, err
	}
	base, err := unwrapPointers(t)
	if err != nil {
		return nil, err
	}
	if custom, ok, err := customSchemaValue(base); ok {
		return custom, err
	}

	d := &schemaDeriver{
		rootType:  base,
		defs:      make(map[string]any),
		usedDefs:  make(map[string]struct{}),
		typeToDef: make(map[reflect.Type]string),
	}
	root, err := d.deriveType(base, true)
	if err != nil {
		return nil, err
	}
	if len(d.defs) > 0 {
		if obj, ok := root.(map[string]any); ok {
			if existing, ok := obj["$defs"].(map[string]any); ok {
				for k, v := range d.defs {
					existing[k] = v
				}
			} else {
				obj["$defs"] = d.defs
			}
		}
	}
	return root, nil
}

func isRecursiveType(target reflect.Type) bool {
	return reachesType(target, target, make(map[reflect.Type]bool), true)
}

func reachesType(cur, target reflect.Type, visited map[reflect.Type]bool, start bool) bool {
	if cur == nil {
		return false
	}
	if !start && cur == target {
		return true
	}
	if visited[cur] {
		return false
	}
	visited[cur] = true
	switch cur.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		return reachesType(cur.Elem(), target, visited, false)
	case reflect.Map:
		return reachesType(cur.Elem(), target, visited, false)
	case reflect.Struct:
		for i := 0; i < cur.NumField(); i++ {
			sf := cur.Field(i)
			if sf.PkgPath != "" && !sf.Anonymous {
				continue
			}
			if reachesType(sf.Type, target, visited, false) {
				return true
			}
		}
	}
	return false
}

func (d *schemaDeriver) deriveType(t reflect.Type, isRoot bool) (any, error) {
	if !isRoot {
		if t == d.rootType {
			return map[string]any{"$ref": "#"}, nil
		}
		if defName, ok := d.typeToDef[t]; ok {
			return map[string]any{"$ref": "#/$defs/" + encodeFragment(escapeToken(defName))}, nil
		}
		if custom, ok, err := customSchemaValue(t); ok {
			if err != nil {
				return nil, err
			}
			if t.Name() != "" {
				return d.registerNamedDef(t, func(defName string) (any, error) {
					rebased := cloneJSONValue(custom)
					rebaseLocalReferences(rebased, "/$defs/"+escapeToken(defName))
					return rebased, nil
				})
			}
			return custom, nil
		}
	}

	// Well-known standard library types.
	switch t {
	case timeType:
		return map[string]any{"type": "string", "format": "date-time"}, nil
	case durationType:
		return map[string]any{"type": "integer", "format": "int64"}, nil
	case rawMessageType:
		return map[string]any{}, nil
	case jsonNumberType:
		return map[string]any{"type": "number"}, nil
	}

	switch t.Kind() {
	case reflect.Pointer:
		if _, err := unwrapPointers(t); err != nil {
			return nil, err
		}
		if !isRoot && t.Name() != "" && isRecursiveType(t) {
			return d.registerNamedDef(t, func(string) (any, error) {
				inner, err := d.deriveType(t.Elem(), false)
				if err != nil {
					return nil, err
				}
				return makeNullable(inner), nil
			})
		}
		inner, err := d.deriveType(t.Elem(), false)
		if err != nil {
			return nil, err
		}
		return makeNullable(inner), nil

	case reflect.Bool:
		return map[string]any{"type": "boolean"}, nil
	case reflect.String:
		return map[string]any{"type": "string"}, nil
	case reflect.Int:
		return map[string]any{"type": "integer"}, nil
	case reflect.Int8:
		return map[string]any{"type": "integer", "minimum": float64(math.MinInt8), "maximum": float64(math.MaxInt8)}, nil
	case reflect.Int16:
		return map[string]any{"type": "integer", "minimum": float64(math.MinInt16), "maximum": float64(math.MaxInt16)}, nil
	case reflect.Int32:
		return map[string]any{"type": "integer", "format": "int32"}, nil
	case reflect.Int64:
		return map[string]any{"type": "integer", "format": "int64"}, nil
	case reflect.Uint:
		return map[string]any{"type": "integer", "minimum": float64(0)}, nil
	case reflect.Uint8:
		return map[string]any{"type": "integer", "minimum": float64(0), "maximum": float64(math.MaxUint8)}, nil
	case reflect.Uint16:
		return map[string]any{"type": "integer", "minimum": float64(0), "maximum": float64(math.MaxUint16)}, nil
	case reflect.Uint32:
		return map[string]any{"type": "integer", "format": "uint32", "minimum": float64(0)}, nil
	case reflect.Uint64:
		return map[string]any{"type": "integer", "format": "uint64", "minimum": float64(0)}, nil
	case reflect.Uintptr:
		return map[string]any{"type": "integer", "minimum": float64(0)}, nil
	case reflect.Float32:
		return map[string]any{"type": "number", "format": "float"}, nil
	case reflect.Float64:
		return map[string]any{"type": "number", "format": "double"}, nil

	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 && t.Elem().Name() == "uint8" {
			return map[string]any{"type": "string", "contentEncoding": "base64"}, nil
		}
		if !isRoot && t.Name() != "" && isRecursiveType(t) {
			return d.registerNamedDef(t, func(string) (any, error) {
				itemSchema, err := d.deriveType(t.Elem(), false)
				if err != nil {
					return nil, err
				}
				return map[string]any{"type": "array", "items": itemSchema}, nil
			})
		}
		itemSchema, err := d.deriveType(t.Elem(), false)
		if err != nil {
			return nil, err
		}
		return map[string]any{"type": "array", "items": itemSchema}, nil

	case reflect.Array:
		if !isRoot && t.Name() != "" && isRecursiveType(t) {
			return d.registerNamedDef(t, func(string) (any, error) {
				itemSchema, err := d.deriveType(t.Elem(), false)
				if err != nil {
					return nil, err
				}
				length := float64(t.Len())
				return map[string]any{
					"type":     "array",
					"items":    itemSchema,
					"minItems": length,
					"maxItems": length,
				}, nil
			})
		}
		itemSchema, err := d.deriveType(t.Elem(), false)
		if err != nil {
			return nil, err
		}
		length := float64(t.Len())
		return map[string]any{
			"type":     "array",
			"items":    itemSchema,
			"minItems": length,
			"maxItems": length,
		}, nil

	case reflect.Map:
		if !isValidJSONMapKey(t.Key()) {
			return nil, fmt.Errorf("%w: unsupported map key type %s", ErrInvalidSchemaType, t.Key())
		}
		if !isRoot && t.Name() != "" && isRecursiveType(t) {
			return d.registerNamedDef(t, func(string) (any, error) {
				valSchema, err := d.deriveType(t.Elem(), false)
				if err != nil {
					return nil, err
				}
				return map[string]any{
					"type":                 "object",
					"additionalProperties": valSchema,
				}, nil
			})
		}
		valSchema, err := d.deriveType(t.Elem(), false)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"type":                 "object",
			"additionalProperties": valSchema,
		}, nil

	case reflect.Interface:
		return map[string]any{}, nil

	case reflect.Struct:
		if !isRoot && t.Name() != "" {
			return d.registerNamedDef(t, func(string) (any, error) {
				return d.deriveStruct(t)
			})
		}
		return d.deriveStruct(t)

	default:
		return nil, fmt.Errorf("%w: %s", ErrInvalidSchemaType, t)
	}
}

func (d *schemaDeriver) registerNamedDef(t reflect.Type, build func(defName string) (any, error)) (any, error) {
	if defName, ok := d.typeToDef[t]; ok {
		return map[string]any{"$ref": "#/$defs/" + encodeFragment(escapeToken(defName))}, nil
	}
	base := defaultSchemaName(t)
	defName := allocateName(d.usedDefs, base)
	d.typeToDef[t] = defName
	schema, err := build(defName)
	if err != nil {
		return nil, err
	}
	d.defs[defName] = schema
	return map[string]any{"$ref": "#/$defs/" + encodeFragment(escapeToken(defName))}, nil
}

// rebaseLocalReferences rewrites local JSON Pointer refs inside a nested
// SchemaProvider schema so they stay scoped to that provider's definition
// instead of pointing at the enclosing Go root type.
func rebaseLocalReferences(value any, basePointer string) {
	obj, ok := value.(map[string]any)
	if !ok {
		return
	}
	if _, hasID := obj["$id"]; hasID {
		return
	}
	for _, keyword := range []string{"$ref", "$dynamicRef"} {
		if ref, ok := obj[keyword].(string); ok {
			if fragment, isLocal := strings.CutPrefix(ref, "#"); isLocal {
				if pointer, decodedOK := decodeFragment(fragment); decodedOK {
					if pointer == "" {
						obj[keyword] = "#" + encodeFragment(basePointer)
					} else if strings.HasPrefix(pointer, "/") && !strings.HasPrefix(pointer, "/components/schemas/") {
						obj[keyword] = "#" + encodeFragment(basePointer+pointer)
					}
				}
			}
		}
	}
	visitSchemaChildren(obj, func(child any, _ string) {
		rebaseLocalReferences(child, basePointer)
	})
}

func isValidJSONMapKey(k reflect.Type) bool {
	if k.Implements(textMarshalerTyp) {
		return true
	}
	switch k.Kind() {
	case reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return true
	default:
		return false
	}
}

type structFieldSpec struct {
	name       string
	field      reflect.StructField
	omitempty  bool
	omitzero   bool
	asString   bool
	viaPointer bool
}

func collectStructFields(t reflect.Type) []structFieldSpec {
	type candidate struct {
		spec   structFieldSpec
		depth  int
		tagged bool
		order  int
	}

	var all []candidate
	order := 0

	type queueEntry struct {
		typ        reflect.Type
		depth      int
		viaPointer bool
		visited    map[reflect.Type]bool
	}
	queue := []queueEntry{{typ: t, depth: 0, visited: map[reflect.Type]bool{t: true}}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for i := 0; i < cur.typ.NumField(); i++ {
			sf := cur.typ.Field(i)
			isUnexported := sf.PkgPath != ""
			if isUnexported && !sf.Anonymous {
				continue
			}

			jsonTag := sf.Tag.Get("json")
			if jsonTag == "-" {
				continue
			}
			tagName, opts := parseJSONTag(jsonTag)
			tagged := tagName != ""

			ft := sf.Type
			if sf.Anonymous && !tagged {
				elem := ft
				embedPtr := false
				if elem.Kind() == reflect.Pointer {
					elem = elem.Elem()
					embedPtr = true
				}
				if elem.Kind() == reflect.Struct && elem != timeType {
					if !cur.visited[elem] {
						nextVisited := make(map[reflect.Type]bool, len(cur.visited)+1)
						for k, v := range cur.visited {
							nextVisited[k] = v
						}
						nextVisited[elem] = true
						queue = append(queue, queueEntry{
							typ:        elem,
							depth:      cur.depth + 1,
							viaPointer: cur.viaPointer || embedPtr,
							visited:    nextVisited,
						})
					}
					continue
				}
			}

			if isUnexported {
				continue
			}

			name := sf.Name
			if tagName != "" {
				name = tagName
			}
			all = append(all, candidate{
				spec: structFieldSpec{
					name:       name,
					field:      sf,
					omitempty:  opts.omitempty,
					omitzero:   opts.omitzero,
					asString:   opts.asString,
					viaPointer: cur.viaPointer,
				},
				depth:  cur.depth,
				tagged: tagged,
				order:  order,
			})
			order++
		}
	}

	// Resolve Go encoding/json shadowing rules: shallowest wins; at same depth,
	// explicitly json-tagged wins; ties cancel out.
	byName := make(map[string][]candidate, len(all))
	for _, c := range all {
		byName[c.spec.name] = append(byName[c.spec.name], c)
	}

	var winners []candidate
	for _, group := range byName {
		if len(group) == 1 {
			winners = append(winners, group[0])
			continue
		}
		minDepth := group[0].depth
		for _, c := range group[1:] {
			if c.depth < minDepth {
				minDepth = c.depth
			}
		}
		var shallow []candidate
		for _, c := range group {
			if c.depth == minDepth {
				shallow = append(shallow, c)
			}
		}
		if len(shallow) == 1 {
			winners = append(winners, shallow[0])
			continue
		}
		var tagged []candidate
		for _, c := range shallow {
			if c.tagged {
				tagged = append(tagged, c)
			}
		}
		if len(tagged) == 1 {
			winners = append(winners, tagged[0])
		}
	}

	slices.SortFunc(winners, func(a, b candidate) int {
		if a.order < b.order {
			return -1
		}
		if a.order > b.order {
			return 1
		}
		return 0
	})

	result := make([]structFieldSpec, len(winners))
	for i, w := range winners {
		result[i] = w.spec
	}
	return result
}

type jsonTagOptions struct {
	omitempty bool
	omitzero  bool
	asString  bool
}

func parseJSONTag(tag string) (string, jsonTagOptions) {
	if tag == "" {
		return "", jsonTagOptions{}
	}
	name, rest, _ := strings.Cut(tag, ",")
	var opts jsonTagOptions
	for rest != "" {
		var opt string
		opt, rest, _ = strings.Cut(rest, ",")
		switch opt {
		case "omitempty":
			opts.omitempty = true
		case "omitzero":
			opts.omitzero = true
		case "string":
			opts.asString = true
		}
	}
	return name, opts
}

func (d *schemaDeriver) deriveStruct(t reflect.Type) (any, error) {
	fields := collectStructFields(t)
	properties := make(map[string]any, len(fields))
	var required []string

	for _, f := range fields {
		rawOpenAPITag := f.field.Tag.Get("openapi")
		if rawOpenAPITag == "-" {
			continue
		}

		isPointer := f.field.Type.Kind() == reflect.Pointer
		baseType := f.field.Type
		if isPointer {
			baseType = baseType.Elem()
		}
		// Go encoding/json applies ",string" only to scalar types and single pointers (*T),
		// not double pointers (**T).
		asString := f.asString && isJSONStringEncodable(baseType)

		tagType := f.field.Type
		if asString {
			tagType = reflect.TypeFor[string]()
		}
		tagSpec, err := parseOpenAPITag(rawOpenAPITag, tagType)
		if err != nil {
			return nil, fmt.Errorf("%w: %s.%s: %w", ErrInvalidTag, t.Name(), f.field.Name, err)
		}
		if tagSpec.omit {
			continue
		}
		if _, err := unwrapPointers(baseType); err != nil {
			return nil, fmt.Errorf("%s.%s: %w", t.Name(), f.field.Name, err)
		}

		nullable := isPointer || tagSpec.nullable

		var fieldSchema any
		if asString {
			fieldSchema = map[string]any{"type": "string"}
		} else if isPointer && f.field.Type.Name() != "" && isRecursiveType(f.field.Type) {
			fieldSchema, err = d.deriveType(f.field.Type, false)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", t.Name(), f.field.Name, err)
			}
			// Named recursive pointer definition already encodes nullability.
			nullable = tagSpec.nullable
		} else {
			fieldSchema, err = d.deriveType(baseType, false)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", t.Name(), f.field.Name, err)
			}
		}

		fieldSchema = applyOpenAPITagConstraints(fieldSchema, tagSpec)
		if nullable {
			fieldSchema = makeNullable(fieldSchema)
		}
		fieldSchema = applyOpenAPITagMetadata(fieldSchema, tagSpec)

		properties[f.name] = fieldSchema

		isRequired := !isPointer && !f.viaPointer && !f.omitempty && !f.omitzero
		if tagSpec.required {
			isRequired = true
		}
		if tagSpec.optional {
			isRequired = false
		}
		if isRequired {
			required = append(required, f.name)
		}
	}

	out := map[string]any{
		"type":       "object",
		"properties": properties,
	}
	if len(required) > 0 {
		out["required"] = required
	}
	return out, nil
}

func isJSONStringEncodable(t reflect.Type) bool {
	if t == nil {
		return false
	}
	switch t.Kind() {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func makeNullable(schema any) any {
	obj, ok := schema.(map[string]any)
	if !ok {
		return map[string]any{
			"anyOf": []any{schema, map[string]any{"type": "null"}},
		}
	}
	// If already nullable via type array or anyOf with null, leave as-is.
	if types, ok := obj["type"].([]any); ok {
		if slices.Contains(types, any("null")) {
			return obj
		}
	}
	if branches, ok := obj["anyOf"].([]any); ok {
		for _, branch := range branches {
			if m, ok := branch.(map[string]any); ok && len(m) == 1 && m["type"] == "null" {
				return obj
			}
		}
	}

	// For $ref, enum, const, or composite keywords, wrap in anyOf matching Draft 2020-12 / schemars.
	if _, hasRef := obj["$ref"]; hasRef {
		return map[string]any{
			"anyOf": []any{obj, map[string]any{"type": "null"}},
		}
	}
	if _, hasEnum := obj["enum"]; hasEnum {
		return map[string]any{
			"anyOf": []any{obj, map[string]any{"type": "null"}},
		}
	}
	if _, hasConst := obj["const"]; hasConst {
		return map[string]any{
			"anyOf": []any{obj, map[string]any{"type": "null"}},
		}
	}
	if typeStr, ok := obj["type"].(string); ok && typeStr != "null" {
		if _, hasAny := obj["anyOf"]; !hasAny {
			if _, hasOne := obj["oneOf"]; !hasOne {
				if _, hasAll := obj["allOf"]; !hasAll {
					cloned := cloneJSONValue(obj).(map[string]any)
					cloned["type"] = []any{typeStr, "null"}
					return cloned
				}
			}
		}
	}
	return map[string]any{
		"anyOf": []any{obj, map[string]any{"type": "null"}},
	}
}

type openapiTagSpec struct {
	omit             bool
	required         bool
	optional         bool
	nullable         bool
	readOnly         bool
	writeOnly        bool
	deprecated       bool
	uniqueItems      bool
	description      string
	hasDescription   bool
	title            string
	hasTitle         bool
	format           string
	hasFormat        bool
	pattern          string
	hasPattern       bool
	example          any
	hasExample       bool
	defaultVal       any
	hasDefault       bool
	enum             []any
	minimum          *float64
	maximum          *float64
	exclusiveMinimum *float64
	exclusiveMaximum *float64
	multipleOf       *float64
	minLength        *int
	maxLength        *int
	minItems         *int
	maxItems         *int
}

// splitTagDirectives splits an openapi struct tag on unescaped commas.
// Use \, (written \\, in a Go raw struct tag) for a literal comma and \\ for a
// literal backslash; other backslash sequences such as regex \d are preserved.
func splitTagDirectives(tag string) []string {
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(tag); i++ {
		if tag[i] == '\\' && i+1 < len(tag) && (tag[i+1] == ',' || tag[i+1] == '\\') {
			cur.WriteByte(tag[i+1])
			i++
			continue
		}
		if tag[i] == ',' {
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(tag[i])
	}
	parts = append(parts, cur.String())
	return parts
}

func parseOpenAPITag(tag string, fieldType reflect.Type) (openapiTagSpec, error) {
	var spec openapiTagSpec
	if tag == "" {
		return spec, nil
	}
	if tag == "-" {
		spec.omit = true
		return spec, nil
	}

	elemType, err := unwrapPointers(fieldType)
	if err != nil {
		return spec, err
	}
	for _, rawPart := range splitTagDirectives(tag) {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			continue
		}
		key, val, hasVal := strings.Cut(part, "=")
		key = strings.TrimSpace(key)
		switch key {
		case "-":
			if hasVal {
				return spec, fmt.Errorf("omit directive '-' takes no value")
			}
			spec.omit = true
		case "required":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.required = true
		case "optional":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.optional = true
		case "nullable":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.nullable = true
		case "readOnly":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.readOnly = true
		case "writeOnly":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.writeOnly = true
		case "deprecated":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.deprecated = true
		case "uniqueItems":
			if hasVal {
				return spec, fmt.Errorf("directive %q takes no value", key)
			}
			spec.uniqueItems = true
		case "description":
			if !hasVal {
				return spec, fmt.Errorf("directive %q requires a value", key)
			}
			spec.description = val
			spec.hasDescription = true
		case "title":
			if !hasVal {
				return spec, fmt.Errorf("directive %q requires a value", key)
			}
			spec.title = val
			spec.hasTitle = true
		case "format":
			if !hasVal || strings.TrimSpace(val) == "" {
				return spec, fmt.Errorf("directive %q requires a non-empty value", key)
			}
			spec.format = val
			spec.hasFormat = true
		case "pattern":
			if !hasVal {
				return spec, fmt.Errorf("directive %q requires a value", key)
			}
			spec.pattern = val
			spec.hasPattern = true
		case "example":
			if !hasVal {
				return spec, fmt.Errorf("directive %q requires a value", key)
			}
			parsed, err := parseTypedScalar(val, elemType)
			if err != nil {
				return spec, fmt.Errorf("directive %q: %w", key, err)
			}
			spec.example = parsed
			spec.hasExample = true
		case "default":
			if !hasVal {
				return spec, fmt.Errorf("directive %q requires a value", key)
			}
			parsed, err := parseTypedScalar(val, elemType)
			if err != nil {
				return spec, fmt.Errorf("directive %q: %w", key, err)
			}
			spec.defaultVal = parsed
			spec.hasDefault = true
		case "enum":
			if !hasVal || val == "" {
				return spec, fmt.Errorf("directive %q requires at least one value", key)
			}
			rawItems := strings.Split(val, "|")
			spec.enum = make([]any, 0, len(rawItems))
			for _, item := range rawItems {
				parsed, err := parseTypedScalar(item, elemType)
				if err != nil {
					return spec, fmt.Errorf("directive %q item %q: %w", key, item, err)
				}
				spec.enum = append(spec.enum, parsed)
			}
		case "min", "minimum":
			f, err := parseFiniteFloat(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.minimum = &f
		case "max", "maximum":
			f, err := parseFiniteFloat(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.maximum = &f
		case "exclusiveMin", "exclusiveMinimum":
			f, err := parseFiniteFloat(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.exclusiveMinimum = &f
		case "exclusiveMax", "exclusiveMaximum":
			f, err := parseFiniteFloat(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.exclusiveMaximum = &f
		case "multipleOf":
			f, err := parseFiniteFloat(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			if f <= 0 {
				return spec, fmt.Errorf("directive %q must be greater than 0", key)
			}
			spec.multipleOf = &f
		case "minLength":
			n, err := parseNonNegInt(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.minLength = &n
		case "maxLength":
			n, err := parseNonNegInt(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.maxLength = &n
		case "minItems":
			n, err := parseNonNegInt(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.minItems = &n
		case "maxItems":
			n, err := parseNonNegInt(val, hasVal, key)
			if err != nil {
				return spec, err
			}
			spec.maxItems = &n
		default:
			return spec, fmt.Errorf("unknown directive %q", key)
		}
	}

	if spec.required && spec.optional {
		return spec, fmt.Errorf("required and optional cannot both be set")
	}
	return spec, nil
}

func parseFiniteFloat(val string, hasVal bool, key string) (float64, error) {
	if !hasVal {
		return 0, fmt.Errorf("directive %q requires a numeric value", key)
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("directive %q expects a finite number, got %q", key, val)
	}
	return f, nil
}

func parseNonNegInt(val string, hasVal bool, key string) (int, error) {
	if !hasVal {
		return 0, fmt.Errorf("directive %q requires an integer value", key)
	}
	n, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil || n < 0 {
		return 0, fmt.Errorf("directive %q expects a non-negative integer, got %q", key, val)
	}
	return n, nil
}

func parseTypedScalar(raw string, t reflect.Type) (any, error) {
	if t == nil {
		return raw, nil
	}
	switch t.Kind() {
	case reflect.Bool:
		b, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("expected boolean, got %q", raw)
		}
		return b, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("expected integer, got %q", raw)
		}
		return n, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n, err := strconv.ParseUint(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return nil, fmt.Errorf("expected unsigned integer, got %q", raw)
		}
		return n, nil
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, fmt.Errorf("expected finite number, got %q", raw)
		}
		return f, nil
	default:
		return raw, nil
	}
}

func applyOpenAPITagConstraints(schema any, spec openapiTagSpec) any {
	obj, ok := schema.(map[string]any)
	if !ok {
		return schema
	}
	if spec.hasFormat {
		obj["format"] = spec.format
	}
	if spec.hasPattern {
		obj["pattern"] = spec.pattern
	}
	if len(spec.enum) > 0 {
		obj["enum"] = spec.enum
	}
	if spec.minimum != nil {
		obj["minimum"] = *spec.minimum
	}
	if spec.maximum != nil {
		obj["maximum"] = *spec.maximum
	}
	if spec.exclusiveMinimum != nil {
		obj["exclusiveMinimum"] = *spec.exclusiveMinimum
	}
	if spec.exclusiveMaximum != nil {
		obj["exclusiveMaximum"] = *spec.exclusiveMaximum
	}
	if spec.multipleOf != nil {
		obj["multipleOf"] = *spec.multipleOf
	}
	if spec.minLength != nil {
		obj["minLength"] = float64(*spec.minLength)
	}
	if spec.maxLength != nil {
		obj["maxLength"] = float64(*spec.maxLength)
	}
	if spec.minItems != nil {
		obj["minItems"] = float64(*spec.minItems)
	}
	if spec.maxItems != nil {
		obj["maxItems"] = float64(*spec.maxItems)
	}
	if spec.uniqueItems {
		obj["uniqueItems"] = true
	}
	return obj
}

func applyOpenAPITagMetadata(schema any, spec openapiTagSpec) any {
	obj, ok := schema.(map[string]any)
	if !ok {
		return schema
	}
	if spec.hasTitle {
		obj["title"] = spec.title
	}
	if spec.hasDescription {
		obj["description"] = spec.description
	}
	if spec.hasExample {
		obj["examples"] = []any{spec.example}
	}
	if spec.hasDefault {
		obj["default"] = spec.defaultVal
	}
	if spec.readOnly {
		obj["readOnly"] = true
	}
	if spec.writeOnly {
		obj["writeOnly"] = true
	}
	if spec.deprecated {
		obj["deprecated"] = true
	}
	return obj
}

func extractDefinitions(value any, pointer string, definitions map[string]extractedDef) {
	obj, ok := value.(map[string]any)
	if !ok {
		return
	}
	// Embedded resources keep their own reference base, dialect, and definitions.
	if _, hasID := obj["$id"]; hasID {
		return
	}
	delete(obj, "$schema")
	if rawDefs, ok := obj["$defs"]; ok {
		delete(obj, "$defs")
		if entries, ok := rawDefs.(map[string]any); ok {
			for _, name := range sortedMapKeys(entries) {
				def := entries[name]
				location := pointer + "/$defs/" + escapeToken(name)
				extractDefinitions(def, location, definitions)
				definitions[location] = extractedDef{baseName: name, schema: def}
			}
		}
	}

	visitSchemaChildren(obj, func(child any, suffix string) {
		extractDefinitions(child, pointer+suffix, definitions)
	})
}

func rewriteReferences(value any, locations map[string]string) {
	obj, ok := value.(map[string]any)
	if !ok {
		return
	}
	if _, hasID := obj["$id"]; hasID {
		return
	}
	for _, keyword := range []string{"$ref", "$dynamicRef"} {
		if ref, ok := obj[keyword].(string); ok {
			if fragment, isLocal := strings.CutPrefix(ref, "#"); isLocal {
				if pointer, decodedOK := decodeFragment(fragment); decodedOK {
					if rewritten, ok := relocatedPointer(pointer, locations); ok {
						obj[keyword] = rewritten
					}
				}
			}
		}
	}
	visitSchemaChildren(obj, func(child any, _ string) {
		rewriteReferences(child, locations)
	})
}

func relocatedPointer(pointer string, locations map[string]string) (string, bool) {
	if (pointer != "" && !strings.HasPrefix(pointer, "/")) || strings.HasPrefix(pointer, "/components/schemas/") {
		return "", false
	}

	target := pointer
	for {
		if component, ok := locations[target]; ok {
			suffix := pointer[len(target):]
			return componentPointer(component) + encodeFragment(suffix), true
		}
		idx := strings.LastIndexByte(target, '/')
		if idx < 0 {
			return "", false
		}
		target = target[:idx]
	}
}

func visitSchemaChildren(obj map[string]any, visit func(child any, suffix string)) {
	for _, key := range sortedMapKeys(obj) {
		val := obj[key]
		switch schemaChildrenKind(key) {
		case childrenOne:
			visit(val, "/"+escapeToken(key))
		case childrenMap:
			if entries, ok := val.(map[string]any); ok {
				for _, name := range sortedMapKeys(entries) {
					visit(entries[name], "/"+escapeToken(key)+"/"+escapeToken(name))
				}
			}
		case childrenArray:
			if entries, ok := val.([]any); ok {
				for i, child := range entries {
					visit(child, fmt.Sprintf("/%s/%d", escapeToken(key), i))
				}
			}
		}
	}
}
