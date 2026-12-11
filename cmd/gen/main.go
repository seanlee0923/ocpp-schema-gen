// Command gen reads a directory of official OCPP JSON Schema files and
// writes one Go source file per Request/Confirmation, matching
// github.com/seanlee0923/ocpp's existing generated v16/v201/v21 file shape.
//
// Usage:
//
//	go run ./cmd/gen -version 1.6 -schema-dir /path/to/schema/json -out-dir /path/to/out -package v16
//
// -schema-dir may be repeated to generate one package from several sets of
// schemas. -out-dir must be empty or not exist, so that what is in it
// afterwards is exactly what this run generated.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/seanlee0923/ocpp-schema-gen/internal/codegen"
	"github.com/seanlee0923/ocpp-schema-gen/internal/jsonschema"
)

var versionExprs = map[string]string{
	"1.6":   "protocol.OCPP16",
	"2.0.1": "protocol.OCPP201",
	"2.1":   "protocol.OCPP21",
}

func main() {
	version := flag.String("version", "1.6", "OCPP version (1.6, 2.0.1, or 2.1)")
	var schemaDirs []string
	flag.Func("schema-dir", "directory containing the official *.json schema files (repeatable)", func(dir string) error {
		schemaDirs = append(schemaDirs, dir)
		return nil
	})
	outDir := flag.String("out-dir", "", "empty or new directory to write generated .go files to")
	pkg := flag.String("package", "", "Go package name for the generated files")
	flag.Parse()

	if len(schemaDirs) == 0 || *outDir == "" || *pkg == "" {
		log.Fatal("-schema-dir, -out-dir, and -package are required")
	}
	versionExpr, ok := versionExprs[*version]
	if !ok {
		log.Fatalf("unsupported -version %q", *version)
	}
	generated, err := generate(schemaDirs, *outDir, *pkg, versionExpr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("generated %d files into %s\n", generated, *outDir)
}

// generate writes the files for every schema in schemaDirs into outDir and
// returns how many there were.
func generate(schemaDirs []string, outDir, pkg, versionExpr string) (int, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return 0, err
	}
	existing, err := os.ReadDir(outDir)
	if err != nil {
		return 0, err
	}
	if len(existing) > 0 {
		return 0, fmt.Errorf("-out-dir %s is not empty; leftover files would make a comparison meaningless", outDir)
	}

	generated := 0
	seen := map[string]string{} // schema file name -> directory it came from
	for _, schemaDir := range schemaDirs {
		entries, err := os.ReadDir(schemaDir)
		if err != nil {
			return 0, err
		}
		found := 0
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			if first, ok := seen[entry.Name()]; ok {
				return 0, fmt.Errorf("%s is in both %s and %s", entry.Name(), first, schemaDir)
			}
			seen[entry.Name()] = schemaDir
			if err := generateOne(schemaDir, outDir, pkg, versionExpr, entry.Name()); err != nil {
				return 0, fmt.Errorf("%s: %w", entry.Name(), err)
			}
			found++
		}
		if found == 0 {
			return 0, fmt.Errorf("no *.json schema files in %s", schemaDir)
		}
		generated += found
	}
	return generated, nil
}

func generateOne(schemaDir, outDir, pkg, versionExpr, fileName string) error {
	data, err := os.ReadFile(filepath.Join(schemaDir, fileName))
	if err != nil {
		return err
	}
	schema, err := jsonschema.Parse(data)
	if err != nil {
		return fmt.Errorf("parse: %w", err)
	}

	// OCPP 1.6 filenames are the bare action name (Reset.json /
	// ResetResponse.json). OCPP 2.0.1/2.1 filenames also suffix requests
	// with "Request" (ResetRequest.json / ResetResponse.json). Handle both.
	isConfirmation := strings.HasSuffix(fileName, "Response.json")
	action := strings.TrimSuffix(fileName, ".json")
	switch {
	case strings.HasSuffix(action, "Response"):
		action = strings.TrimSuffix(action, "Response")
	case strings.HasSuffix(action, "Request"):
		action = strings.TrimSuffix(action, "Request")
	}

	payload := codegen.Payload{
		ActionName:  action,
		SchemaName:  fileName,
		Package:     pkg,
		VersionExpr: versionExpr,
		Schema:      schema,
	}
	var outSuffix string
	if isConfirmation {
		payload.StructName = action + "Confirmation"
		payload.Direction = "protocol.ConfirmationPayload"
		outSuffix = "_confirmation.go"
	} else {
		payload.StructName = action + "Request"
		payload.Direction = "protocol.RequestPayload"
		outSuffix = "_request.go"
	}

	source, err := codegen.GenerateFile(payload)
	if err != nil {
		return fmt.Errorf("generate: %w", err)
	}

	outPath := filepath.Join(outDir, snakeCase(action)+outSuffix)
	return os.WriteFile(outPath, source, 0o644)
}

// snakeCase converts a PascalCase action name (e.g. "BootNotification") to
// snake_case (e.g. "boot_notification") for the output filename, matching
// github.com/seanlee0923/ocpp's existing generated file naming. A run of
// consecutive uppercase letters stays fused (no underscore inside it): only
// splits before an uppercase letter whose *preceding* rune is lowercase or
// a digit — confirmed against the real file names for actions like
// "Get15118EVCertificate" -> "get15118_evcertificate" (not
// "get15118_e_v_certificate") and "NotifyEVChargingNeeds" ->
// "notify_evcharging_needs".
func snakeCase(name string) string {
	runes := []rune(name)
	var b strings.Builder
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := runes[i-1]
				if (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9') {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
