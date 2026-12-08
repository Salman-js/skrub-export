package skrubexport_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	skrubexport "github.com/Salman-js/skrub-export"
)

func loadFixtures(t *testing.T) map[string]skrubexport.ExportInput {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "fixtures.json"))
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var fixtures map[string]skrubexport.ExportInput
	if err := json.Unmarshal(raw, &fixtures); err != nil {
		t.Fatalf("parse fixtures: %v", err)
	}
	return fixtures
}

func TestExportFormats(t *testing.T) {
	want := []skrubexport.ExportFormat{
		skrubexport.FormatTailwindV4,
		skrubexport.FormatTailwindV3,
		skrubexport.FormatCvaReact,
		skrubexport.FormatCSSVariables,
		skrubexport.FormatDTCG,
	}
	if len(skrubexport.ExportFormats) != len(want) {
		t.Fatalf("ExportFormats length: got %d want %d", len(skrubexport.ExportFormats), len(want))
	}
	for i, f := range want {
		if skrubexport.ExportFormats[i] != f {
			t.Fatalf("ExportFormats[%d]=%q want %q", i, skrubexport.ExportFormats[i], f)
		}
	}
}

func TestExportCaptureUnsupported(t *testing.T) {
	_, err := skrubexport.ExportCapture("nope", skrubexport.ExportInput{})
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
}

func TestGoldenParity(t *testing.T) {
	fixtures := loadFixtures(t)
	names := []string{"fixture", "fixture_slug", "fixes", "dark", "empty", "colors_extra"}
	for _, name := range names {
		input, ok := fixtures[name]
		if !ok {
			t.Fatalf("missing fixture %q", name)
		}
		for _, format := range skrubexport.ExportFormats {
			t.Run(name+"/"+string(format), func(t *testing.T) {
				result, err := skrubexport.ExportCapture(format, input)
				if err != nil {
					t.Fatalf("ExportCapture: %v", err)
				}
				if result.Format != format {
					t.Fatalf("result.Format=%q want %q", result.Format, format)
				}
				if len(result.Files) == 0 {
					t.Fatal("expected at least one file")
				}
				for _, file := range result.Files {
					goldenPath := filepath.Join("testdata", "goldens", name, string(format), filepath.FromSlash(file.Path))
					want, err := os.ReadFile(goldenPath)
					if err != nil {
						t.Fatalf("read golden %s: %v", goldenPath, err)
					}
					if string(want) != file.Content {
						t.Fatalf("content mismatch for %s\nwant %d bytes, got %d bytes", goldenPath, len(want), len(file.Content))
					}
				}
			})
		}
	}
}
