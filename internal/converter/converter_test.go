package converter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConvertJSONToYAML(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "config.json")
	input := `{"app":"goku","port":8000,"enabled":true}`

	if err := os.WriteFile(inputPath, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}

	_, output, err := ConvertFile(inputPath, "yaml", "")
	if err != nil {
		t.Fatalf("ConvertFile returned error: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "config.yaml")); err != nil {
		t.Fatalf("expected output file: %v", err)
	}

	if len(output) == 0 {
		t.Fatal("expected output data")
	}
}

func TestConvertYAMLToJSON(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "config.yaml")
	input := "app: goku\nport: 8000\nenabled: true\n"

	if err := os.WriteFile(inputPath, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}

	_, output, err := ConvertFile(inputPath, "json", "")
	if err != nil {
		t.Fatalf("ConvertFile returned error: %v", err)
	}

	if len(output) == 0 {
		t.Fatal("expected output data")
	}
}

func TestSameFormatReturnsError(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "config.json")

	if err := os.WriteFile(inputPath, []byte(`{"app":"goku"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, _, err := ConvertFile(inputPath, "json", "")
	if err == nil {
		t.Fatal("expected same-format conversion to fail")
	}
}

func TestConvertWithCustomOutputPath(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "config.json")
	outputPath := filepath.Join(dir, "output", "custom-name.yaml")

	if err := os.WriteFile(inputPath, []byte(`{"app":"goku"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	savedPath, _, err := ConvertFile(inputPath, "yaml", outputPath)
	if err != nil {
		t.Fatalf("ConvertFile returned error: %v", err)
	}

	if savedPath == "" {
		t.Fatal("expected saved path")
	}

	if _, err := os.Stat(outputPath); err != nil {
		t.Fatalf("expected custom output file: %v", err)
	}
}
