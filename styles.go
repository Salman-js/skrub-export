package skrubexport

import (
	"sort"
	"strings"
)

// ToKebabCase converts a camelCase CSS property name to kebab-case.
func ToKebabCase(prop string) string {
	var b strings.Builder
	for i, r := range prop {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r - 'A' + 'a')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

var pseudoSelectors = map[string]string{
	"hover":         ":hover",
	"focus":         ":focus",
	"focus_visible": ":focus-visible",
	"active":        ":active",
	"disabled":      ":disabled",
}

// PseudoSelector returns the CSS pseudo-class for a component state name,
// or "" for the default state / unknown names.
func PseudoSelector(stateName string) string {
	if stateName == "default" {
		return ""
	}
	return pseudoSelectors[stateName]
}

// StyleMapToDeclarations renders a StyleMap as indented CSS declarations,
// with properties sorted alphabetically (matching the TypeScript port).
func StyleMapToDeclarations(styles StyleMap, indent string) string {
	if indent == "" {
		indent = "  "
	}
	keys := make([]string, 0, len(styles))
	for k := range styles {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, prop := range keys {
		lines = append(lines, indent+ToKebabCase(prop)+": "+styles[prop]+";")
	}
	return strings.Join(lines, "\n")
}

// EscapeCSSString escapes backslashes and double quotes for CSS string values.
func EscapeCSSString(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return value
}
