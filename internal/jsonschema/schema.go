// Package jsonschema parses the official OCPP JSON Schema files into an
// intermediate representation the codegen package turns into Go source. It
// preserves property declaration order (encoding/json's map decoding does
// not) so generated struct fields match the source schema's property
// order, matching github.com/seanlee0923/ocpp's existing generated files
// field-for-field. OCPP 2.0.1/2.1 schemas additionally use a top-level
// "definitions" block plus "$ref" to reuse named sub-schemas (most notably
// "CustomDataType", referenced by nearly every object) — Parse resolves
// these before returning.
package jsonschema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Schema is the parsed form of one JSON Schema object or a nested schema
// value within one. Pointers distinguish "absent from the source" from "the
// zero value was set explicitly".
type Schema struct {
	Type  string
	Title string // OCPP 1.6's schemas set "title" (e.g. "BootNotificationRequest"); unused by codegen today but kept for completeness
	// JavaType is set on schemas parsed from a top-level "definitions"
	// entry (from that entry's own "javaType" key), e.g. "CustomDataType"'s
	// JavaType is "CustomData". Every "$ref" property is resolved to the
	// exact same *Schema as its target definition (not a copy), so at a
	// $ref use site, JavaType != "" is how codegen recognizes "this
	// property's Go type should be named after the definition, not the
	// property key" and, specifically for JavaType == "CustomData", that
	// it needs the shared per-file customData handling.
	JavaType         string
	Properties       map[string]*Schema
	PropertyOrder    []string // property names in source declaration order
	HasProperties    bool     // "properties" key was present in the source, even if empty ({})
	Required         []string
	AllowAdditional  bool // additionalProperties absent or true (JSON Schema's own default)
	AdditionalSchema *Schema
	Items            *Schema
	Enum             []string
	MinLength        *int
	MaxLength        *int
	Minimum          *float64
	Maximum          *float64
	ExclusiveMinimum bool
	ExclusiveMaximum bool
	MultipleOf       *float64
	MinItems         *int
	MaxItems         *int
	Pattern          string
	Format           string
	AnyOf            []*Schema
	OneOf            []*Schema
	AllOf            []*Schema
}

// Parse reads one JSON Schema document, resolving any "$ref"s against its
// own top-level "definitions" block first.
func Parse(data []byte) (*Schema, error) {
	defs, err := parseDefinitions(data)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return parseSchemaValue(decoder, defs)
}

// parseDefinitions extracts the document's "definitions" map (name -> raw
// bytes) via a plain json.Unmarshal (key order among definitions doesn't
// matter — only property order *within* each definition does, which the
// order-preserving parse below still honors), pre-populates the result map
// with placeholder *Schema pointers so sibling/self-referencing $refs
// within definitions resolve correctly regardless of parse order, then
// parses each definition's content into its placeholder in place.
func parseDefinitions(data []byte) (map[string]*Schema, error) {
	var doc struct {
		Definitions map[string]json.RawMessage `json:"definitions"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	defs := make(map[string]*Schema, len(doc.Definitions))
	for name := range doc.Definitions {
		defs[name] = &Schema{}
	}
	for name, raw := range doc.Definitions {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		parsed, err := parseSchemaValue(decoder, defs)
		if err != nil {
			return nil, fmt.Errorf("definition %q: %w", name, err)
		}
		*defs[name] = *parsed
	}
	return defs, nil
}

// parseSchemaValue reads one JSON value that is itself schema-shaped: an
// object with keys like "type"/"properties"/"required", or a "$ref" to a
// definition (resolved against defs, which may be nil for documents with no
// definitions block, e.g. OCPP 1.6's).
func parseSchemaValue(decoder *json.Decoder, defs map[string]*Schema) (*Schema, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("expected a schema object, got %v", token)
	}
	return parseSchemaBody(decoder, defs)
}

// parseSchemaBody reads the rest of a schema object whose opening brace has
// been consumed.
func parseSchemaBody(decoder *json.Decoder, defs map[string]*Schema) (*Schema, error) {
	schema := &Schema{AllowAdditional: true}
	var ref, sibling string
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, fmt.Errorf("object key is not a string: %v", keyToken)
		}
		if key == "$ref" {
			if err := decoder.Decode(&ref); err != nil {
				return nil, err
			}
			continue
		}
		if !annotations[key] {
			sibling = key
		}
		if err := assignField(decoder, schema, key, defs); err != nil {
			return nil, fmt.Errorf("field %q: %w", key, err)
		}
	}
	if _, err := decoder.Token(); err != nil { // consume closing '}'
		return nil, err
	}
	if ref != "" {
		// The referenced definition replaces this object, so anything else
		// that constrains it would be lost.
		if sibling != "" {
			return nil, fmt.Errorf("%q next to $ref %q is not supported", sibling, ref)
		}
		name := strings.TrimPrefix(ref, "#/definitions/")
		resolved, ok := defs[name]
		if !ok {
			return nil, fmt.Errorf("unresolved $ref %q", ref)
		}
		return resolved, nil
	}
	return schema, nil
}

// annotations are the keywords that do not constrain a value, so ignoring
// them loses nothing. "additionalItems" has no effect when "items" is a single
// schema, the only form this parser accepts.
var annotations = map[string]bool{
	"$schema": true, "$id": true, "id": true, "title": true, "javaType": true,
	"comment": true, "description": true, "default": true, "additionalItems": true,
	"definitions": true,
}

func assignField(decoder *json.Decoder, schema *Schema, key string, defs map[string]*Schema) error {
	switch key {
	case "type":
		return decoder.Decode(&schema.Type)
	case "title":
		return decoder.Decode(&schema.Title)
	case "javaType":
		return decoder.Decode(&schema.JavaType)
	case "properties":
		props, order, err := parseProperties(decoder, defs)
		if err != nil {
			return err
		}
		schema.Properties, schema.PropertyOrder, schema.HasProperties = props, order, true
		return nil
	case "required":
		return decoder.Decode(&schema.Required)
	case "additionalProperties":
		return parseAdditionalProperties(decoder, schema, defs)
	case "items":
		nested, err := parseSchemaValue(decoder, defs)
		if err != nil {
			return err
		}
		schema.Items = nested
		return nil
	case "enum":
		return decoder.Decode(&schema.Enum)
	case "minLength":
		return decodeIntPtr(decoder, &schema.MinLength)
	case "maxLength":
		return decodeIntPtr(decoder, &schema.MaxLength)
	case "minimum":
		return decodeFloatPtr(decoder, &schema.Minimum)
	case "maximum":
		return decodeFloatPtr(decoder, &schema.Maximum)
	case "multipleOf":
		return decodeFloatPtr(decoder, &schema.MultipleOf)
	case "minItems":
		return decodeIntPtr(decoder, &schema.MinItems)
	case "maxItems":
		return decodeIntPtr(decoder, &schema.MaxItems)
	case "exclusiveMinimum":
		return decoder.Decode(&schema.ExclusiveMinimum)
	case "exclusiveMaximum":
		return decoder.Decode(&schema.ExclusiveMaximum)
	case "pattern":
		return decoder.Decode(&schema.Pattern)
	case "format":
		return decoder.Decode(&schema.Format)
	case "anyOf":
		list, err := parseSchemaArray(decoder, defs)
		schema.AnyOf = list
		return err
	case "oneOf":
		list, err := parseSchemaArray(decoder, defs)
		schema.OneOf = list
		return err
	case "allOf":
		list, err := parseSchemaArray(decoder, defs)
		schema.AllOf = list
		return err
	case "definitions":
		// Already extracted by parseDefinitions; skip here so we don't
		// parse it twice (and so a nested $ref inside it, already
		// resolved, isn't re-walked as ordinary schema content).
		var discard any
		return decoder.Decode(&discard)
	default:
		if !annotations[key] {
			return fmt.Errorf("unsupported keyword: generating code without it would drop a constraint")
		}
		var discard any
		return decoder.Decode(&discard)
	}
}

// parseProperties reads the "properties" object, returning both the
// name→schema map and the property names in their original declaration
// order.
func parseProperties(decoder *json.Decoder, defs map[string]*Schema) (map[string]*Schema, []string, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok || delim != '{' {
		return nil, nil, fmt.Errorf("expected an object, got %v", token)
	}
	properties := make(map[string]*Schema)
	var order []string
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, nil, err
		}
		name, ok := keyToken.(string)
		if !ok {
			return nil, nil, fmt.Errorf("property key is not a string: %v", keyToken)
		}
		nested, err := parseSchemaValue(decoder, defs)
		if err != nil {
			return nil, nil, fmt.Errorf("property %q: %w", name, err)
		}
		properties[name] = nested
		order = append(order, name)
	}
	if _, err := decoder.Token(); err != nil { // consume closing '}'
		return nil, nil, err
	}
	return properties, order, nil
}

func parseSchemaArray(decoder *json.Decoder, defs map[string]*Schema) ([]*Schema, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := token.(json.Delim)
	if !ok || delim != '[' {
		return nil, fmt.Errorf("expected an array, got %v", token)
	}
	var schemas []*Schema
	for decoder.More() {
		nested, err := parseSchemaValue(decoder, defs)
		if err != nil {
			return nil, err
		}
		schemas = append(schemas, nested)
	}
	if _, err := decoder.Token(); err != nil { // consume closing ']'
		return nil, err
	}
	return schemas, nil
}

// parseAdditionalProperties handles additionalProperties' two legal shapes:
// a bool, or a nested schema object.
func parseAdditionalProperties(decoder *json.Decoder, schema *Schema, defs map[string]*Schema) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if delim, ok := token.(json.Delim); ok {
		if delim != '{' {
			return fmt.Errorf("unexpected delimiter %q for additionalProperties", delim)
		}
		nested, err := parseSchemaBody(decoder, defs)
		if err != nil {
			return err
		}
		schema.AdditionalSchema = nested
		return nil
	}
	if b, ok := token.(bool); ok {
		schema.AllowAdditional = b
		return nil
	}
	return fmt.Errorf("additionalProperties must be a bool or object, got %v", token)
}

func decodeIntPtr(decoder *json.Decoder, target **int) error {
	var n json.Number
	if err := decoder.Decode(&n); err != nil {
		return err
	}
	i, err := n.Int64()
	if err != nil {
		return err
	}
	value := int(i)
	*target = &value
	return nil
}

func decodeFloatPtr(decoder *json.Decoder, target **float64) error {
	var n json.Number
	if err := decoder.Decode(&n); err != nil {
		return err
	}
	f, err := n.Float64()
	if err != nil {
		return err
	}
	*target = &f
	return nil
}
