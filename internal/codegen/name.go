package codegen

import "strings"

// initialisms are JSON property "words" that github.com/seanlee0923/ocpp's
// existing generated types (v16/*.go) uppercase fully instead of just
// capitalizing the first letter — reverse-engineered by comparing every
// field name in v16/*.go against its JSON source property name (e.g.
// "connectorId" -> "ConnectorID", "iccid" -> "ICCID", "imsi" -> "IMSI";
// "csChargingProfiles" -> "CsChargingProfiles" confirms "cs" is NOT one of
// these — this is a fixed, small list, not a general two-letter-prefix
// rule). "v2x" ("Vehicle-to-everything") is OCPP 2.1's own addition,
// confirmed against v21/get_composite_schedule_confirmation.go's
// V2XBaseline/V2XFreqWattCurve/V2XSignalWattCurve fields.
var initialisms = map[string]bool{
	"id":    true,
	"iccid": true,
	"imsi":  true,
	"evse":  true,
	"ev":    true,
	"ocpp":  true,
	"csms":  true,
	"v2x":   true,
}

// GoFieldName converts a JSON Schema property name (camelCase, optionally
// with underscore-separated words — OCPP 2.1 introduces properties like
// "limit_L2") to the Go exported field name
// github.com/seanlee0923/ocpp's generated types use: split into words at
// each uppercase-letter boundary and each underscore (dropped, not kept as
// a separator — confirmed against v21/*.go's "limit_L2" -> "LimitL2", not
// "Limit_L2"), then for each word, uppercase it fully if it's a known
// initialism, otherwise capitalize just its first letter.
func GoFieldName(jsonName string) string {
	var builder strings.Builder
	for _, segment := range strings.Split(jsonName, "_") {
		for _, word := range splitCamelCase(segment) {
			if initialisms[strings.ToLower(word)] {
				builder.WriteString(strings.ToUpper(word))
				continue
			}
			builder.WriteString(capitalize(word))
		}
	}
	return builder.String()
}

// splitCamelCase splits a camelCase (or PascalCase) identifier into its
// constituent words at each transition into an uppercase letter.
func splitCamelCase(name string) []string {
	if name == "" {
		return nil
	}
	var words []string
	runes := []rune(name)
	start := 0
	for i := 1; i < len(runes); i++ {
		if isUpper(runes[i]) && !isUpper(runes[i-1]) {
			words = append(words, string(runes[start:i]))
			start = i
		}
	}
	words = append(words, string(runes[start:]))
	return words
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

func capitalize(word string) string {
	if word == "" {
		return word
	}
	runes := []rune(word)
	if runes[0] >= 'a' && runes[0] <= 'z' {
		runes[0] -= 'a' - 'A'
	}
	return string(runes)
}
