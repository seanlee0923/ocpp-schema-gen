// Package codegen turns a parsed jsonschema.Schema into a Go source file
// matching github.com/seanlee0923/ocpp's existing generated
// v16/v201/v21 file shape: a protocol.Payload implementation backed by a
// validation.Schema literal.
package codegen

import (
	"fmt"
	"go/format"
	"strings"

	"github.com/seanlee0923/ocpp-schema-gen/internal/jsonschema"
)

// Payload describes one Request or Confirmation to generate.
type Payload struct {
	StructName  string // e.g. "BootNotificationRequest"
	ActionName  string // e.g. "BootNotification"
	SchemaName  string // e.g. "BootNotification.json" or "BootNotificationResponse.json"
	Package     string // e.g. "v16"
	VersionExpr string // e.g. "protocol.OCPP16"
	Direction   string // "protocol.RequestPayload" or "protocol.ConfirmationPayload"
	Schema      *jsonschema.Schema
}

// GenerateFile renders p as a complete, gofmt-formatted Go source file.
func GenerateFile(p Payload) ([]byte, error) {
	types, err := CollectTypes(p.Schema, p.StructName)
	if err != nil {
		return nil, err
	}
	schemaVarName := "schema" + p.StructName

	needsCustomData := false
	for _, t := range types {
		if t.Kind == "customdata" {
			needsCustomData = true
		}
	}

	var b strings.Builder
	b.WriteString("// Code generated from the official OCPP JSON Schema. DO NOT EDIT.\n\n")
	fmt.Fprintf(&b, "package %s\n\n", p.Package)
	b.WriteString("import (\n")
	if needsCustomData {
		b.WriteString("\t\"encoding/json\"\n\n")
		b.WriteString("\t\"github.com/seanlee0923/ocpp/internal/customdata\"\n")
	}
	b.WriteString("\t\"github.com/seanlee0923/ocpp/internal/validation\"\n")
	b.WriteString("\t\"github.com/seanlee0923/ocpp/protocol\"\n")
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "var _ protocol.Payload = %s{}\n\n", p.StructName)
	fmt.Fprintf(&b, "var %s = %s\n\n", schemaVarName, FormatSchemaLiteral(p.Schema))

	for _, t := range types {
		switch t.Kind {
		case "struct":
			writeStruct(&b, t)
		case "enum":
			writeEnum(&b, t)
		case "customdata":
			writeCustomData(&b, t)
		}
	}

	fmt.Fprintf(&b, "func (%s) ActionName() string { return %q }\n\n", p.StructName, p.ActionName)
	fmt.Fprintf(&b, "func (%s) Version() protocol.Version { return %s }\n\n", p.StructName, p.VersionExpr)
	fmt.Fprintf(&b, "func (%s) Direction() protocol.PayloadDirection { return %s }\n\n", p.StructName, p.Direction)
	fmt.Fprintf(&b, "func (%s) SchemaName() string { return %q }\n\n", p.StructName, p.SchemaName)
	fmt.Fprintf(&b, "func (message %s) Validate() error {\n\treturn validation.Validate(%q, %s, message)\n}\n\n",
		p.StructName, p.SchemaName, schemaVarName)
	fmt.Fprintf(&b, "func (%s) ValidateJSON(data []byte) error {\n\treturn validation.ValidateJSON(%q, %s, data)\n}\n",
		p.StructName, p.SchemaName, schemaVarName)

	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return []byte(b.String()), fmt.Errorf("format generated source: %w", err)
	}
	return formatted, nil
}

func writeStruct(b *strings.Builder, t NamedType) {
	fmt.Fprintf(b, "type %s struct {\n", t.Name)
	for _, field := range t.Fields {
		goType := field.GoType
		omitempty := ""
		if !field.Required {
			omitempty = ",omitempty"
			// Slices and "any" (an untyped/no-constraint JSON Schema
			// property, e.g. DataTransfer's "data") are never
			// pointer-wrapped even when optional — nil already means
			// "absent" for both, so a pointer would be redundant.
			// Confirmed against v201/data_transfer_request.go's
			// `Data any `json:"data,omitempty"`` (not `*any`).
			if !strings.HasPrefix(goType, "[]") && goType != "any" {
				goType = "*" + goType
			}
			// omitempty would also leave out an empty slice. Where the
			// schema allows an empty array (OCPP 1.6's optional arrays
			// have no minItems), omitzero leaves out only a nil slice,
			// so an explicit [] is written and a decoded [] is kept.
			if field.EmptyArray {
				omitempty = ",omitzero"
			}
		}
		fmt.Fprintf(b, "\t%s %s `json:\"%s%s\"`\n", field.GoName, goType, field.JSONName, omitempty)
	}
	b.WriteString("}\n\n")
}

func writeEnum(b *strings.Builder, t NamedType) {
	fmt.Fprintf(b, "type %s string\n\n", t.Name)
	b.WriteString("const (\n")
	for _, value := range t.EnumValues {
		// The const identifier drops characters that aren't valid in a Go
		// identifier; "." "-" "_" and spaces are treated as word
		// separators (OCPP enum values like "Interruption.Begin", "L1-N",
		// and "AC_single_phase" all use one as a word boundary) — the
		// letter right after one is force-capitalized before the whole
		// thing runs through GoFieldName's usual camelCase-word +
		// initialism handling (e.g. "kWh" -> "KWh",
		// "UnknownMessageId" -> "...MessageID",
		// "AC_single_phase" -> "ACSinglePhase"); the const's string value
		// keeps the original value unchanged. Matches
		// v16/meter_values_request.go's
		// ...ContextInterruptionBegin = "Interruption.Begin",
		// v16/data_transfer_confirmation.go's
		// ...StatusUnknownMessageID = "UnknownMessageId", and
		// v201/notify_evcharging_needs_request.go's
		// ...EnergyTransferModeEnumACSinglePhase = "AC_single_phase".
		fmt.Fprintf(b, "\t%s%s %s = %q\n", t.Name, GoFieldName(enumIdentifierBase(value)), t.Name, value)
	}
	b.WriteString(")\n\n")
}

// writeCustomData emits the fixed shape OCPP 2.0.1/2.1's shared
// customData type always uses: a VendorID field plus an Extra bag that
// preserves unknown vendor-defined properties across marshal/unmarshal via
// internal/customdata, instead of silently dropping them (see
// internal/customdata's package doc). Matches
// v201/heartbeat_request.go's HeartbeatRequestCustomData exactly.
func writeCustomData(b *strings.Builder, t NamedType) {
	fmt.Fprintf(b, "type %s struct {\n", t.Name)
	b.WriteString("\tVendorID string `json:\"vendorId\"`\n")
	b.WriteString("\tExtra map[string]json.RawMessage `json:\"-\"`\n")
	b.WriteString("}\n\n")
	fmt.Fprintf(b, "func (value %s) MarshalJSON() ([]byte, error) {\n\treturn customdata.Marshal(value.VendorID, value.Extra)\n}\n\n", t.Name)
	fmt.Fprintf(b, "func (value *%s) UnmarshalJSON(data []byte) error {\n\treturn customdata.Unmarshal(data, &value.VendorID, &value.Extra)\n}\n\n", t.Name)
}

func enumIdentifierBase(value string) string {
	var b strings.Builder
	capNext := false
	for _, r := range value {
		switch {
		case r == '.' || r == '-' || r == '_' || r == ' ':
			capNext = true
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			if capNext && r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			b.WriteRune(r)
			capNext = false
		}
	}
	return b.String()
}
