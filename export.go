package skrubexport

import (
	"fmt"
	"sync"
)

// ExportFormats lists every supported format in registry order
// (identical to the TypeScript `exportFormats` array).
var ExportFormats = []ExportFormat{
	FormatTailwindV4,
	FormatTailwindV3,
	FormatCvaReact,
	FormatCSSVariables,
	FormatDTCG,
}

var (
	registryMu sync.RWMutex
	registry   = map[ExportFormat]Exporter{}
)

// RegisterExporter adds or replaces an exporter in the global registry.
// Format exporters register themselves from init functions in this package.
func RegisterExporter(e Exporter) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[e.Format()] = e
}

// LookupExporter returns the registered exporter for format, if any.
func LookupExporter(format ExportFormat) (Exporter, bool) {
	registryMu.RLock()
	defer registryMu.RUnlock()
	e, ok := registry[format]
	return e, ok
}

// ExportCapture exports design tokens (+ optional components) into the
// requested format. Pure: no filesystem I/O.
//
// This mirrors the TypeScript `exportCapture` entry point.
func ExportCapture(format ExportFormat, input ExportInput) (ExportResult, error) {
	e, ok := LookupExporter(format)
	if !ok {
		return ExportResult{}, fmt.Errorf("unsupported export format: %s", format)
	}
	files, err := e.Export(input)
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Format: format, Files: files}, nil
}

// MustExportCapture is like ExportCapture but panics on error.
// Useful in tests and examples.
func MustExportCapture(format ExportFormat, input ExportInput) ExportResult {
	res, err := ExportCapture(format, input)
	if err != nil {
		panic(err)
	}
	return res
}

func registerFunc(format ExportFormat, fn ExporterFunc) {
	RegisterExporter(namedExporter{format: format, fn: fn})
}
