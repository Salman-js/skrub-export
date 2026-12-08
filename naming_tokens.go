package skrubexport

import (
	"sort"
	"strings"
)

// NamedMotion holds named duration/easing/delay token lists.
type NamedMotion struct {
	Duration []NamedValue
	Easing   []NamedValue
	Delay    []NamedValue
}

// NamedTokenSet is the fully named token bag produced by BuildNamedTokens.
type NamedTokenSet struct {
	Colors         []NamedValue
	Spacing        []NamedValue
	Sizes          []NamedValue
	Paddings       []NamedValue
	Radii          []NamedValue
	Borders        []NamedValue
	Shadows        []NamedValue
	Fonts          []NamedValue
	FontSizes      []NamedValue
	FontWeights    []NamedValue
	LineHeights    []NamedValue
	LetterSpacings []NamedValue
	Motion         NamedMotion
	Breakpoints    []NamedValue
	Typography     []TypographyToken
}

func uniqueByValue(values []NamedValue) []NamedValue {
	seen := map[string]bool{}
	out := make([]NamedValue, 0, len(values))
	for _, item := range values {
		if seen[item.Value] {
			continue
		}
		seen[item.Value] = true
		out = append(out, item)
	}
	return out
}

// BuildNamedTokens assigns stable names to every token category.
func BuildNamedTokens(tokens DesignTokens, components []Component) NamedTokenSet {
	typography := append([]TypographyToken{}, tokens.Typography...)
	sort.SliceStable(typography, func(i, j int) bool {
		da := ParseCssLength(typography[i].FontSize)
		db := ParseCssLength(typography[j].FontSize)
		if da != db {
			return da < db
		}
		return typography[i].Count > typography[j].Count
	})

	namedTy := NameTypography(typography)
	fontSizeMapped := make([]NamedValue, len(namedTy))
	for i, n := range namedTy {
		fontSizeMapped[i] = NamedValue{Name: n.Name, Value: typography[i].FontSize}
	}
	fontSizes := uniqueByValue(fontSizeMapped)

	fontWeightMapped := make([]NamedValue, len(typography))
	for i, t := range typography {
		name := Slugify(t.FontWeight)
		if name == "" {
			name = t.FontWeight
		}
		fontWeightMapped[i] = NamedValue{Name: name, Value: t.FontWeight}
	}
	fontWeights := uniqueByValue(fontWeightMapped)

	lineHeightMapped := make([]NamedValue, len(typography))
	for i, t := range typography {
		name := "leading-" + itoa(i+1)
		if i < len(fontSizes) {
			name = fontSizes[i].Name
		}
		lineHeightMapped[i] = NamedValue{Name: name, Value: t.LineHeight}
	}
	lineHeights := uniqueByValue(lineHeightMapped)

	letterMapped := make([]NamedValue, len(typography))
	for i, t := range typography {
		name := "tracking-" + itoa(i+1)
		if i < len(fontSizes) {
			name = fontSizes[i].Name
		}
		letterMapped[i] = NamedValue{Name: name, Value: t.LetterSpacing}
	}
	letterSpacings := uniqueByValue(letterMapped)

	spacing, sizes := NameSpacingAndSizes(tokens.Spacing)

	return NamedTokenSet{
		Colors:         NameColors(tokens.Colors, components),
		Spacing:        spacing,
		Sizes:          sizes,
		Paddings:       NameComponentPaddings(components),
		Radii:          NameRadii(tokens.Radii, components),
		Borders:        NameBorderWidths(tokens.Borders),
		Shadows:        NameShadows(tokens.Shadows, components),
		Fonts:          NameFonts(tokens.Fonts, components),
		FontSizes:      fontSizes,
		FontWeights:    fontWeights,
		LineHeights:    lineHeights,
		LetterSpacings: letterSpacings,
		Motion:         NameMotion(tokens.Motion),
		Breakpoints:    NameBreakpoints(tokens.Breakpoints),
		Typography:     typography,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// CssKey makes a token key safe for CSS custom property names (no dots).
func CssKey(name string) string {
	return strings.ReplaceAll(name, ".", "_")
}

// CssVarName builds a CSS custom property name, e.g. --color-background.
func CssVarName(category, name string) string {
	safe := CssKey(name)
	if category == "" {
		return "--" + safe
	}
	if name == "DEFAULT" {
		return "--" + category
	}
	return "--" + category + "-" + safe
}

// ThemeKey returns the Tailwind theme key path segment.
func ThemeKey(name string) string {
	if name == "DEFAULT" {
		return "DEFAULT"
	}
	return name
}

// CssDecl formats an indented CSS custom property declaration.
func CssDecl(category, name, value, comment string) string {
	varName := CssVarName(category, name)
	if comment != "" {
		return "  " + varName + ": " + value + "; /* " + comment + " */"
	}
	return "  " + varName + ": " + value + ";"
}

// QuoteFontFamily quotes a multi-word font family when needed.
func QuoteFontFamily(family string) string {
	f := strings.TrimSpace(family)
	if f == "" {
		return f
	}
	if strings.Contains(f, ",") || strings.HasPrefix(f, `"`) || strings.HasPrefix(f, "'") {
		return f
	}
	for _, r := range f {
		if r == ' ' || r == '\t' {
			return `"` + strings.ReplaceAll(f, `"`, `\"`) + `"`
		}
	}
	return f
}
