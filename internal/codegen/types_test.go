package codegen

import (
	"testing"

	"github.com/seanlee0923/ocpp-schema-gen/internal/jsonschema"
)

func collect(t *testing.T, document string) ([]NamedType, error) {
	t.Helper()
	schema, err := jsonschema.Parse([]byte(document))
	if err != nil {
		t.Fatal(err)
	}
	return CollectTypes(schema, "XRequest")
}

func TestCollectTypesRejectsTwoTypesWithOneName(t *testing.T) {
	_, err := collect(t, `{
		"definitions": {
			"A": {"javaType": "Thing", "type": "object", "properties": {"x": {"type": "string"}}},
			"B": {"javaType": "Thing", "type": "object", "properties": {"y": {"type": "integer"}}}
		},
		"type": "object",
		"properties": {"a": {"$ref": "#/definitions/A"}, "b": {"$ref": "#/definitions/B"}}
	}`)
	if err == nil {
		t.Fatal("CollectTypes() succeeded; one of the two types was dropped")
	}
}

func TestCollectTypesDeclaresASharedTypeOnce(t *testing.T) {
	types, err := collect(t, `{
		"definitions": {"A": {"javaType": "Thing", "type": "object", "properties": {"x": {"type": "string"}}}},
		"type": "object",
		"properties": {"a": {"$ref": "#/definitions/A"}, "b": {"$ref": "#/definitions/A"}}
	}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) != 2 || types[1].Name != "XRequestThing" {
		t.Fatalf("types = %+v", types)
	}
}
