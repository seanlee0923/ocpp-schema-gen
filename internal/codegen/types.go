package codegen

import (
	"fmt"

	"github.com/seanlee0923/ocpp-schema-gen/internal/jsonschema"
)

// Field is one Go struct field derived from a JSON Schema property.
type Field struct {
	JSONName string
	GoName   string
	GoType   string
	Required bool
	// EmptyArray is true for an array whose schema allows no items (no
	// minItems, or minItems 0): an empty list is then a value of its own,
	// which the generated code must write rather than leave out.
	EmptyArray bool
}

// NamedType is one Go type this generator emits: a struct (from an object
// schema), an enum (a named string type + const block, from a string
// schema with an "enum" constraint), or the special "customdata" kind (see
// below).
type NamedType struct {
	Kind       string // "struct", "enum", or "customdata"
	Name       string
	Fields     []Field  // for Kind == "struct"
	EnumValues []string // for Kind == "enum", in source declaration order
}

type pendingChild struct {
	schema       *jsonschema.Schema
	name         string
	isEnum       bool
	isCustomData bool
}

// CollectTypes walks schema (an object schema) and returns every named type
// that must be declared to represent it in Go: the struct for schema
// itself (named rootName) first, then every nested struct/enum/customdata
// its fields introduce.
//
// The nested-type emission order is NOT declaration order or simple
// pre-order DFS — reverse-engineered from github.com/seanlee0923/ocpp's
// existing generated files. Each struct's fields are scanned in forward
// (source) order, and each field that introduces a new, not-yet-claimed
// nested type is resolved *immediately, recursively* (also forward order)
// before moving on to the next field — this is what makes dedup ownership
// come out right: whichever field reaches a shared type first (in forward,
// depth-first order) is the one that claims it, exactly like a normal
// top-to-bottom reading of the struct. But the *emission* order is the
// reverse of that: once a struct's own fields have all been scanned and
// its list of immediately-introduced child subtrees is known (each one
// already fully resolved, in forward field order), those child subtrees
// are emitted last-to-first — confirmed against v16/stop_transaction_request.go
// (2 fields: an enum then an array-of-object; the array's whole subtree
// emits first) and, more precisely, against v201/send_local_list_request.go
// and v201/transaction_event_confirmation.go — the latter has two sibling
// $ref'd object fields at the root (idTokenInfo, then updatedPersonalMessage)
// where the *second* field's target (MessageContentType) turns out to
// already be claimed by the *first* field's own subtree (idTokenInfo also
// reaches MessageContentType, one level down, via its own last field), so
// the root ends up with only one child subtree (idTokenInfo's) to emit —
// this file is why claim order (forward, depth-first) and emission order
// (reverse, per sibling group) had to be split apart instead of using one
// single global LIFO stack (which gets this file's order wrong).
//
// OCPP 2.0.1/2.1's "customData" property (present on nearly every object,
// via "$ref": "#/definitions/CustomDataType") shares a single Go type per
// file (rootName+"CustomData", fixed VendorID+Extra shape, see
// writeCustomData) but is NOT otherwise special-cased in this traversal —
// it's claimed and emitted by whichever field reaches it first, exactly
// like any other shared $ref'd type. It merely *looks* specially deferred
// in OCPP 2.0.1, where customData happens to be every object's first
// property: confirmed against v201/authorize_request.go, where being each
// struct's first-scanned (hence first-claimed, but — per the reverse
// emission rule above — last-emitted) field pushes CustomData to the very
// end of the file. OCPP 2.1 breaks that assumption (e.g.
// v21/reset_confirmation.go's ResetResponse has customData as its
// *last* property, and CustomData is emitted third of four types, not
// last) — proof the ordering must fall out of the same general rule, not
// a hardcoded "always last" special case.
//
// It fails if two schemas that differ would get the same type name, since only
// one of them could be declared.
func CollectTypes(schema *jsonschema.Schema, rootName string) ([]NamedType, error) {
	claimed := map[string]string{rootName: shapeOf(&pendingChild{schema: schema})}
	root, descendants, err := resolveStruct(schema, rootName, rootName, claimed)
	if err != nil {
		return nil, err
	}
	return append([]NamedType{root}, descendants...), nil
}

// shapeOf describes what a type is generated from, for telling whether two
// uses of one name mean the same type.
func shapeOf(child *pendingChild) string {
	if child.isCustomData {
		return "customData"
	}
	return FormatSchemaLiteral(child.schema)
}

// resolvedChild is one child subtree a struct's fields introduce: the
// child's own NamedType plus every type *its* fields in turn introduce, in
// final emission order (already resolved by a nested resolveStruct call,
// or empty for a leaf enum/customdata).
type resolvedChild struct {
	named       NamedType
	descendants []NamedType
}

// resolveStruct renders schema's own struct field list and recursively,
// eagerly resolves each field's nested type (forward field order, so
// dedup claims land on whichever field reaches a shared type first), then
// returns the flattened descendant list in emission order: the resolved
// child subtrees in *reverse* field order, each subtree's own types kept
// contiguous and in its own (already-correct) order.
func resolveStruct(schema *jsonschema.Schema, typeName, rootName string, claimed map[string]string) (NamedType, []NamedType, error) {
	required := make(map[string]bool, len(schema.Required))
	for _, name := range schema.Required {
		required[name] = true
	}

	var fields []Field
	var children []resolvedChild
	for _, jsonName := range schema.PropertyOrder {
		prop := schema.Properties[jsonName]
		goName := GoFieldName(jsonName)
		goType, pending := resolveFieldType(prop, typeName, rootName, goName)
		fields = append(fields, Field{
			JSONName:   jsonName,
			GoName:     goName,
			GoType:     goType,
			Required:   required[jsonName],
			EmptyArray: prop.Type == "array" && (prop.MinItems == nil || *prop.MinItems == 0),
		})
		if pending == nil {
			continue
		}
		shape := shapeOf(pending)
		if first, ok := claimed[pending.name]; ok {
			if first != shape {
				return NamedType{}, nil, fmt.Errorf("two different schemas would both be the type %s", pending.name)
			}
			continue
		}
		claimed[pending.name] = shape
		switch {
		case pending.isCustomData:
			children = append(children, resolvedChild{named: NamedType{Kind: "customdata", Name: pending.name}})
		case pending.isEnum:
			children = append(children, resolvedChild{named: NamedType{Kind: "enum", Name: pending.name, EnumValues: pending.schema.Enum}})
		default:
			named, descendants, err := resolveStruct(pending.schema, pending.name, rootName, claimed)
			if err != nil {
				return NamedType{}, nil, err
			}
			children = append(children, resolvedChild{named: named, descendants: descendants})
		}
	}

	var descendants []NamedType
	for i := len(children) - 1; i >= 0; i-- {
		descendants = append(descendants, children[i].named)
		descendants = append(descendants, children[i].descendants...)
	}

	return NamedType{Kind: "struct", Name: typeName, Fields: fields}, descendants, nil
}

// resolveFieldType returns the Go type expression for prop (a property of
// the struct named parentType, whose Go field name is goName), and, if
// prop introduces a new named type, a pendingChild describing it so the
// caller can emit that type next.
//
// When prop was reached via "$ref" (jsonschema.Parse already resolved it to
// the referenced definition, which carries that definition's "javaType"),
// the nested type's name is rootName+GoFieldName(javaType) — not
// goName-based, and critically not parentType-based either — confirmed
// against v201/authorize_request.go: a "hashAlgorithm" property nested two
// levels deep inside an "iso15118CertificateHashData" array (itself
// $ref'd, javaType "OCSPRequestData") produces
// AuthorizeRequestHashAlgorithmEnum, not
// AuthorizeRequestOCSPRequestDataHashAlgorithmEnum — so every $ref'd type
// in one file is named directly off the root, regardless of nesting depth.
// (Plain inline nesting, with no $ref/javaType — OCPP 1.6's style, and any
// 2.0.1/2.1 schema that happens not to use $ref for a given property —
// keeps using the immediate parentType chain, confirmed separately against
// v16/stop_transaction_request.go's multi-level nesting.) javaType itself
// also needs GoFieldName's initialism handling: "IdToken" -> "IDToken",
// confirmed against v201/authorize_request.go's IDToken field.
func resolveFieldType(prop *jsonschema.Schema, parentType, rootName, goName string) (string, *pendingChild) {
	nestedName := func() string {
		if prop.JavaType != "" {
			return rootName + GoFieldName(prop.JavaType)
		}
		return parentType + goName
	}

	if prop.JavaType == "CustomData" {
		name := nestedName()
		return name, &pendingChild{name: name, isCustomData: true}
	}

	switch prop.Type {
	case "object":
		name := nestedName()
		return name, &pendingChild{schema: prop, name: name}
	case "array":
		items := prop.Items
		if items == nil {
			return "[]any", nil
		}
		itemName := func() string {
			if items.JavaType != "" {
				return rootName + GoFieldName(items.JavaType)
			}
			return parentType + goName + "Item"
		}
		switch {
		case items.JavaType == "CustomData":
			name := itemName()
			return "[]" + name, &pendingChild{name: name, isCustomData: true}
		case items.Type == "object":
			name := itemName()
			return "[]" + name, &pendingChild{schema: items, name: name}
		case len(items.Enum) > 0:
			name := itemName()
			return "[]" + name, &pendingChild{schema: items, name: name, isEnum: true}
		default:
			return "[]" + primitiveGoType(items.Type), nil
		}
	default:
		if len(prop.Enum) > 0 {
			name := nestedName()
			return name, &pendingChild{schema: prop, name: name, isEnum: true}
		}
		return primitiveGoType(prop.Type), nil
	}
}

func primitiveGoType(jsonType string) string {
	switch jsonType {
	case "string":
		return "string"
	case "boolean":
		return "bool"
	case "integer":
		return "int"
	case "number":
		return "float64"
	default:
		return "any"
	}
}
