package codegen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/seanlee0923/ocpp-schema-gen/internal/jsonschema"
)

// FormatSchemaLiteral renders schema as a Go composite literal of type
// *validation.Schema, field order matching
// github.com/seanlee0923/ocpp/internal/validation.Schema's struct
// declaration order, omitting any field left at its Go zero value — the
// same convention github.com/seanlee0923/ocpp's existing generated files
// use, confirmed by inspecting v16/boot_notification_request.go,
// v16/reset_request.go, and v16/get_configuration_confirmation.go.
func FormatSchemaLiteral(schema *jsonschema.Schema) string {
	var fields []string
	add := func(format string, args ...any) {
		fields = append(fields, fmt.Sprintf(format, args...))
	}

	if schema.Type != "" {
		add("Type: %s", quote(schema.Type))
	}
	if schema.HasProperties {
		add("Properties: %s", formatProperties(schema))
	}
	if len(schema.Required) > 0 {
		add("Required: %s", formatStringSlice(schema.Required))
	}
	if schema.AllowAdditional {
		add("AllowAdditional: true")
	}
	if schema.AdditionalSchema != nil {
		add("AdditionalProperties: %s", FormatSchemaLiteral(schema.AdditionalSchema))
	}
	if schema.Items != nil {
		add("Items: %s", FormatSchemaLiteral(schema.Items))
	}
	if len(schema.Enum) > 0 {
		add("Enum: %s", formatStringSlice(schema.Enum))
	}
	if schema.MinLength != nil {
		add("MinLength: %d, HasMinLength: true", *schema.MinLength)
	}
	if schema.MaxLength != nil {
		add("MaxLength: %d, HasMaxLength: true", *schema.MaxLength)
	}
	if schema.Minimum != nil {
		add("Minimum: %s, HasMinimum: true", formatFloat(*schema.Minimum))
	}
	if schema.Maximum != nil {
		add("Maximum: %s, HasMaximum: true", formatFloat(*schema.Maximum))
	}
	if schema.ExclusiveMinimum {
		add("ExclusiveMinimum: true")
	}
	if schema.ExclusiveMaximum {
		add("ExclusiveMaximum: true")
	}
	if schema.MultipleOf != nil {
		add("MultipleOf: %s", formatFloat(*schema.MultipleOf))
	}
	if schema.MinItems != nil {
		add("MinItems: %d, HasMinItems: true", *schema.MinItems)
	}
	if schema.MaxItems != nil {
		add("MaxItems: %d, HasMaxItems: true", *schema.MaxItems)
	}
	if schema.Pattern != "" {
		add("Pattern: %s", quote(schema.Pattern))
	}
	if schema.Format != "" {
		add("Format: %s", quote(schema.Format))
	}
	if len(schema.AnyOf) > 0 {
		add("AnyOf: %s", formatSchemaSlice(schema.AnyOf))
	}
	if len(schema.OneOf) > 0 {
		add("OneOf: %s", formatSchemaSlice(schema.OneOf))
	}
	if len(schema.AllOf) > 0 {
		add("AllOf: %s", formatSchemaSlice(schema.AllOf))
	}

	return "&validation.Schema{" + strings.Join(fields, ", ") + "}"
}

func formatProperties(schema *jsonschema.Schema) string {
	var entries []string
	for _, name := range schema.PropertyOrder {
		entries = append(entries, fmt.Sprintf("%s: %s", quote(name), FormatSchemaLiteral(schema.Properties[name])))
	}
	return "map[string]*validation.Schema{" + strings.Join(entries, ", ") + "}"
}

func formatStringSlice(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = quote(v)
	}
	return "[]string{" + strings.Join(quoted, ", ") + "}"
}

func formatSchemaSlice(schemas []*jsonschema.Schema) string {
	rendered := make([]string, len(schemas))
	for i, s := range schemas {
		rendered[i] = FormatSchemaLiteral(s)
	}
	return "[]*validation.Schema{" + strings.Join(rendered, ", ") + "}"
}

func quote(s string) string {
	return strconv.Quote(s)
}

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'g', -1, 64)
}
