package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIListFormats(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-list-formats"}, bytes.NewReader(nil), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d stderr=%s", code, stderr.String())
	}
	got := stdout.String()
	for _, want := range []string{"tailwind-v4", "css-variables", "dtcg", "cva-react", "tailwind-v3"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing format %q in %q", want, got)
		}
	}
}

func TestCLIExportFile(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "tokens.json")
	fixture := filepath.Join("..", "..", "testdata", "fixtures.json")
	raw, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	// Use the "empty" fixture object extracted loosely: write a minimal valid input instead.
	minimal := []byte(`{"tokens":{"colors":[],"typography":[],"spacing":[],"radii":[],"shadows":[],"borders":[],"motion":[],"breakpoints":[],"fonts":[]},"components":[]}`)
	_ = raw
	if err := os.WriteFile(in, minimal, 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-format", "css-variables", "-out", out, in}, bytes.NewReader(nil), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d stderr=%s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(out, "tokens.css")); err != nil {
		t.Fatalf("expected tokens.css: %v", err)
	}
}

func TestCLIRequiresFormat(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{}, bytes.NewReader(nil), &stdout, &stderr)
	if code == 0 {
		t.Fatal("expected non-zero exit")
	}
}
