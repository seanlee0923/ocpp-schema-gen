package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func schemaDir(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(`{"type":"object"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func run(dirs []string, out string) (int, error) {
	return generate(dirs, out, "v16", "protocol.OCPP16")
}

func TestGenerateFromSeveralDirectories(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	count, err := run([]string{schemaDir(t, "Reset.json", "ResetResponse.json"), schemaDir(t, "GetLog.json")}, out)
	if err != nil || count != 3 {
		t.Fatalf("generate() = %d, %v", count, err)
	}
	for _, name := range []string{"reset_request.go", "reset_confirmation.go", "get_log_request.go"} {
		if _, err := os.Stat(filepath.Join(out, name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGenerateRefuses(t *testing.T) {
	leftover := t.TempDir()
	if err := os.WriteFile(filepath.Join(leftover, "old.go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		dirs []string
		out  string
	}{
		"a non-empty output directory":     {[]string{schemaDir(t, "Reset.json")}, leftover},
		"a directory without schemas":      {[]string{schemaDir(t)}, t.TempDir()},
		"one of the directories empty":     {[]string{schemaDir(t, "Reset.json"), schemaDir(t)}, t.TempDir()},
		"the same schema from two sources": {[]string{schemaDir(t, "Reset.json"), schemaDir(t, "Reset.json")}, t.TempDir()},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := run(test.dirs, test.out); err == nil {
				t.Fatal("generate() succeeded")
			}
		})
	}
}

// An optional array that may be empty (no minItems) gets omitzero, so an
// explicit [] is written; one that may not (minItems 1) and a required one
// keep their tags.
func TestOptionalArrayTags(t *testing.T) {
	dir := t.TempDir()
	schema := `{"type": "object", "properties": {
		"mayBeEmpty": {"type": "array", "items": {"type": "string"}},
		"zeroMinimum": {"type": "array", "minItems": 0, "items": {"type": "string"}},
		"notEmpty": {"type": "array", "minItems": 1, "items": {"type": "string"}},
		"required": {"type": "array", "items": {"type": "string"}}
	}, "required": ["required"]}`
	if err := os.WriteFile(filepath.Join(dir, "GetLog.json"), []byte(schema), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out")
	if _, err := run([]string{dir}, out); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(out, "get_log_request.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range []string{
		"`json:\"mayBeEmpty,omitzero\"`",
		"`json:\"zeroMinimum,omitzero\"`",
		"`json:\"notEmpty,omitempty\"`",
		"`json:\"required\"`",
	} {
		if !strings.Contains(string(source), tag) {
			t.Errorf("generated source has no %s:\n%s", tag, source)
		}
	}
}
