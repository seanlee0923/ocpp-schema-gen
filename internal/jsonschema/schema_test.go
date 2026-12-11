package jsonschema

import (
	"strings"
	"testing"
)

// A keyword the parser does not understand must stop generation: skipping it
// would produce code that silently accepts what the schema forbids.
func TestParseRejectsUnsupportedKeywords(t *testing.T) {
	for name, document := range map[string]string{
		"on the root":                  `{"type":"object","minProperties":1}`,
		"on a property":                `{"type":"object","properties":{"a":{"type":"string","const":"x"}}}`,
		"in a definition":              `{"definitions":{"A":{"type":"string","const":"x"}},"type":"object"}`,
		"in additionalProperties":      `{"type":"object","additionalProperties":{"type":"string","const":"x"}}`,
		"constraint next to a $ref":    `{"definitions":{"A":{"type":"string"}},"type":"object","properties":{"a":{"$ref":"#/definitions/A","maxLength":3}}}`,
		"$ref in additionalProperties": `{"definitions":{"A":{"type":"string"}},"type":"object","additionalProperties":{"$ref":"#/definitions/A","maxLength":3}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(document))
			if err == nil || !strings.Contains(err.Error(), "not supported") && !strings.Contains(err.Error(), "unsupported keyword") {
				t.Fatalf("Parse() error = %v, want an unsupported keyword error", err)
			}
		})
	}
}

func TestParseAcceptsAnnotations(t *testing.T) {
	document := `{
		"$schema": "x", "$id": "x", "id": "x", "title": "x", "comment": "x", "description": "x",
		"definitions": {"A": {"javaType": "A", "type": "string", "default": "y", "description": "x"}},
		"type": "object",
		"properties": {
			"a": {"$ref": "#/definitions/A", "description": "x"},
			"b": {"type": "array", "additionalItems": false, "items": {"type": "string"}}
		}
	}`
	schema, err := Parse([]byte(document))
	if err != nil {
		t.Fatal(err)
	}
	if got := schema.Properties["a"].Type; got != "string" {
		t.Fatalf("resolved $ref type = %q", got)
	}
}
