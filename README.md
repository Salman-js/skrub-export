# skrub-export

Go library and CLI that turn captured design tokens and components into ready-to-use theme files: **Tailwind CSS v4**, **Tailwind CSS v3**, **CSS custom properties**, **DTCG** design tokens, and **cva + React** components.

This is a faithful port of the TypeScript package [`skrub-exporters`](https://www.npmjs.com/package/skrub-exporters) (`0.1.0`). The TypeScript package remains the source of truth; this module mirrors its token JSON input shape and produces **byte-for-byte identical** output for every format.

It is the export half of the [skrub](https://github.com/Salman-js/skrub-extract) capture pipeline. Use it on its own with any data in the same shape.

Requires **Go 1.23+**. Standard library only.

## Install

```bash
go get github.com/Salman-js/skrub-export@latest
```

CLI:

```bash
go install github.com/Salman-js/skrub-export/cmd/skrub-export@latest
```

## Library

```go
package main

import (
	"fmt"

	skrubexport "github.com/Salman-js/skrub-export"
)

func main() {
	// `input` only needs tokens and components (a skrub-extract result works as-is).
	result, err := skrubexport.ExportCapture(skrubexport.FormatTailwindV4, skrubexport.ExportInput{
		Tokens:     capture.Tokens,
		Components: capture.Components,
		Slug:       "example-com", // optional: prefixes file names and header comments
	})
	if err != nil {
		panic(err)
	}
	for _, file := range result.Files {
		fmt.Println(file.Path)
		fmt.Println(file.Content)
	}
	fmt.Println(skrubexport.ExportFormats)
}
```

Exporters are also available through a registry (`LookupExporter` / `RegisterExporter`) if you want to plug in additional formats.

## CLI

```bash
# From a file
skrub-export -format css-variables -out ./out tokens.json

# From stdin; print first file to stdout
cat tokens.json | skrub-export -format tailwind-v4 -out - -

# List formats
skrub-export -list-formats
```

The input JSON matches the TypeScript `ExportInput` shape (`tokens`, `components`, optional `slug`).

## Formats

| Format | Output |
| --- | --- |
| `tailwind-v4` | `theme.css` with a Tailwind CSS v4 `@theme` block |
| `tailwind-v3` | `tailwind.config.js` snippet with `theme.extend` |
| `css-variables` | `tokens.css` with `:root` custom properties |
| `dtcg` | `tokens.json` in the [Design Tokens Community Group](https://www.designtokens.org/) format |
| `cva-react` | `components/*.tsx` built with [cva](https://cva.style/), a `cn` helper and a barrel file |

Tokens get readable Tailwind-style names (for example `primary`, `muted`, `background`) derived from color usage, contrast and roles — the same naming pipeline as the TypeScript package.

## Design notes (TS → Go)

| TypeScript | Go |
| --- | --- |
| `exportCapture(format, input)` | `ExportCapture(format, input)` |
| `exportFormats` array | `ExportFormats` slice + `Exporter` registry |
| Shared `naming.ts` helpers | Same package (`naming_*.go`) — no import cycle |
| `JSON.stringify` object key order | `internal/jsonorder` mirrors JS integer-index sorting |
| Pure functions, no filesystem | Same: library is pure; CLI owns I/O |

Golden-file tests under `testdata/goldens/` are generated from the TypeScript implementation on its fixtures (plus extra edge-case fixtures) so regressions stay visible.

## Relation to skrub-exporters

| | TypeScript | Go |
| --- | --- | --- |
| Package | `skrub-exporters` on npm | `github.com/Salman-js/skrub-export` |
| Runtime | Node.js ≥ 22 | Go 1.23+ |
| Dependencies | none (runtime) | standard library only |
| Source of truth | yes | port with golden parity |

## License

MIT
