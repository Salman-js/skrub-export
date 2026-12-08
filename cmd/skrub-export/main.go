// Command skrub-export converts design-token JSON into a chosen export format.
//
// Usage:
//
//	skrub-export -format css-variables tokens.json
//	skrub-export -format tailwind-v4 - < tokens.json
//	cat tokens.json | skrub-export -format dtcg -
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	skrubexport "github.com/Salman-js/skrub-export"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("skrub-export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "", "export format: "+strings.Join(formatNames(), ", "))
	outDir := fs.String("out", ".", "directory to write exported files (use - for stdout of the first file only)")
	slug := fs.String("slug", "", "optional slug override for file names / header comments")
	list := fs.Bool("list-formats", false, "print supported formats and exit")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	if *list {
		for _, f := range skrubexport.ExportFormats {
			fmt.Fprintln(stdout, f)
		}
		return 0
	}

	if *format == "" {
		fmt.Fprintln(stderr, "error: -format is required")
		fs.Usage()
		return 2
	}

	path := "-"
	if fs.NArg() > 0 {
		path = fs.Arg(0)
	}

	raw, err := readInput(path, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "error: read input: %v\n", err)
		return 1
	}

	var input skrubexport.ExportInput
	if err := json.Unmarshal(raw, &input); err != nil {
		fmt.Fprintf(stderr, "error: parse JSON: %v\n", err)
		return 1
	}
	if *slug != "" {
		input.Slug = *slug
	}

	result, err := skrubexport.ExportCapture(skrubexport.ExportFormat(*format), input)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if *outDir == "-" {
		if len(result.Files) == 0 {
			return 0
		}
		_, err := io.WriteString(stdout, result.Files[0].Content)
		if err != nil {
			fmt.Fprintf(stderr, "error: write stdout: %v\n", err)
			return 1
		}
		return 0
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "error: create out dir: %v\n", err)
		return 1
	}
	for _, f := range result.Files {
		dest := filepath.Join(*outDir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fmt.Fprintf(stderr, "error: mkdir %s: %v\n", filepath.Dir(dest), err)
			return 1
		}
		if err := os.WriteFile(dest, []byte(f.Content), 0o644); err != nil {
			fmt.Fprintf(stderr, "error: write %s: %v\n", dest, err)
			return 1
		}
		fmt.Fprintln(stderr, dest)
	}
	return 0
}

func readInput(path string, stdin io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(path)
}

func formatNames() []string {
	out := make([]string, len(skrubexport.ExportFormats))
	for i, f := range skrubexport.ExportFormats {
		out[i] = string(f)
	}
	return out
}
