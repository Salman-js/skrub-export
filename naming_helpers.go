package skrubexport

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var tshirtLabelsAll = []string{
	"xs", "sm", "md", "lg", "xl", "2xl", "3xl", "4xl", "5xl", "6xl", "7xl",
}

const sizeThresholdPx = 80

var cssLengthRe = regexp.MustCompile(`(?i)^(-?[\d.]+(?:e[+-]?\d+)?)(px|rem|em|%)?$`)
var cssTimeRe = regexp.MustCompile(`(?i)^(-?[\d.]+)(ms|s)$`)
var zeroWidthRe = regexp.MustCompile(`(?i)^-?0*\.?0*(px|em|rem|%)?$`)
var sciNotationRe = regexp.MustCompile(`(?i)e`)

// ParseCssLength parses CSS lengths to px for sorting. Unknown units sort last via +Inf.
func ParseCssLength(value string) float64 {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "0" {
		return 0
	}
	m := cssLengthRe.FindStringSubmatch(trimmed)
	if m == nil {
		return math.Inf(1)
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil || math.IsNaN(n) {
		return math.Inf(1)
	}
	unit := m[2]
	if unit == "" {
		unit = "px"
	}
	if unit == "rem" || unit == "em" {
		return n * 16
	}
	return n
}

// ParseCssTime parses CSS times (s / ms) to milliseconds; +Inf when unparseable.
func ParseCssTime(value string) float64 {
	m := cssTimeRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(value)))
	if m == nil {
		return math.Inf(1)
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil || math.IsNaN(n) {
		return math.Inf(1)
	}
	if m[2] == "s" {
		return n * 1000
	}
	return n
}

// Slugify lowercases and hyphenates a string for token/CSS names.
func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	var b strings.Builder
	prevHyphen := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevHyphen = false
			continue
		}
		if !prevHyphen && b.Len() > 0 {
			b.WriteByte('-')
			prevHyphen = true
		}
	}
	out := b.String()
	return strings.Trim(out, "-")
}

// PascalCase converts input to PascalCase via Slugify.
func PascalCase(input string) string {
	slug := Slugify(input)
	if slug == "" {
		return "Component"
	}
	parts := strings.Split(slug, "-")
	var b strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]))
		if len(part) > 1 {
			b.WriteString(part[1:])
		}
	}
	return b.String()
}

// CamelCase converts input to camelCase via PascalCase.
func CamelCase(input string) string {
	pascal := PascalCase(input)
	if pascal == "" {
		return pascal
	}
	return strings.ToLower(pascal[:1]) + pascal[1:]
}

func uniqueNames(baseNames []string) []string {
	counts := map[string]int{}
	out := make([]string, len(baseNames))
	for i, base := range baseNames {
		counts[base]++
		next := counts[base]
		if next == 1 {
			out[i] = base
		} else {
			out[i] = base + "-" + strconv.Itoa(next)
		}
	}
	return out
}

func clamp(n, lo, hi float64) float64 {
	return math.Min(hi, math.Max(lo, n))
}

// jsRound matches JavaScript Math.round (half away toward +Inf via floor(n+0.5)).
func jsRound(n float64) float64 {
	return math.Floor(n + 0.5)
}

func jsFinite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}

func localeCompare(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// NormalizeLength rewrites scientific-notation lengths to px when truncatable.
func NormalizeLength(value string) string {
	v := strings.TrimSpace(value)
	if sciNotationRe.MatchString(v) {
		px := ParseCssLength(v)
		if jsFinite(px) && px == math.Trunc(px) && px < 1e9 {
			return strconv.FormatInt(int64(px), 10) + "px"
		}
	}
	return v
}

// IsFullRadius reports whether a border-radius value is a "pill"/full radius.
func IsFullRadius(v string) bool {
	trimmed := strings.TrimSpace(v)
	if trimmed == "9999px" || trimmed == "50%" || strings.EqualFold(trimmed, "full") {
		return true
	}
	px := ParseCssLength(trimmed)
	return jsFinite(px) && px >= 999
}

func tshirtLabels(n int) []string {
	if n <= 0 {
		return nil
	}
	if n <= 5 {
		mid := []string{"xs", "sm", "md", "lg", "xl"}
		start := (len(mid) - n) / 2
		return append([]string{}, mid[start:start+n]...)
	}
	if n <= len(tshirtLabelsAll) {
		return append([]string{}, tshirtLabelsAll[:n]...)
	}
	out := append([]string{}, tshirtLabelsAll...)
	for i := len(tshirtLabelsAll); i < n; i++ {
		out = append(out, strconv.Itoa(i+1))
	}
	return out
}

// BoxShorthand collapses four sides into the shortest CSS shorthand.
func BoxShorthand(top, right, bottom, left string) string {
	if top == right && right == bottom && bottom == left {
		return top
	}
	if top == bottom && right == left {
		return top + " " + right
	}
	if right == left {
		return top + " " + right + " " + bottom
	}
	return top + " " + right + " " + bottom + " " + left
}

func sideValues(styles StyleMap, keys [4]string) (top, right, bottom, left string, ok bool) {
	vals := make([]string, 4)
	allEmpty := true
	for i, k := range keys {
		raw := strings.TrimSpace(styles[k])
		fields := strings.Fields(raw)
		vals[i] = strings.Join(fields, " ")
		if vals[i] != "" {
			allEmpty = false
		}
	}
	if allEmpty {
		return "", "", "", "", false
	}
	for i := range vals {
		if vals[i] == "" {
			vals[i] = "0px"
		}
	}
	return vals[0], vals[1], vals[2], vals[3], true
}

// PaddingShorthand rebuilds padding from longhands, falling back to a literal padding key.
func PaddingShorthand(styles StyleMap) string {
	if t, r, b, l, ok := sideValues(styles, [4]string{"paddingTop", "paddingRight", "paddingBottom", "paddingLeft"}); ok {
		return BoxShorthand(t, r, b, l)
	}
	return strings.Join(strings.Fields(strings.TrimSpace(styles["padding"])), " ")
}

// RadiusShorthand rebuilds border-radius from corner longhands.
func RadiusShorthand(styles StyleMap) string {
	if t, r, b, l, ok := sideValues(styles, [4]string{
		"borderTopLeftRadius",
		"borderTopRightRadius",
		"borderBottomRightRadius",
		"borderBottomLeftRadius",
	}); ok {
		return BoxShorthand(t, r, b, l)
	}
	return strings.Join(strings.Fields(strings.TrimSpace(styles["borderRadius"])), " ")
}

// DefaultStyles returns the default (or first) state styles for a component.
func DefaultStyles(component Component) StyleMap {
	for _, s := range component.States {
		if s.Name == StateDefault {
			return s.Styles
		}
	}
	if len(component.States) == 0 {
		return nil
	}
	return component.States[0].Styles
}

func commentFromSeenMap(seen map[string]int, order []string, fallback string) string {
	type pair struct {
		k string
		n int
	}
	entries := make([]pair, 0, len(seen))
	if len(order) > 0 {
		for _, k := range order {
			if n, ok := seen[k]; ok {
				entries = append(entries, pair{k, n})
			}
		}
		// Include any keys not in order (should not happen for our callers).
		inOrder := map[string]bool{}
		for _, k := range order {
			inOrder[k] = true
		}
		for k, n := range seen {
			if !inOrder[k] {
				entries = append(entries, pair{k, n})
			}
		}
	} else {
		for k, n := range seen {
			entries = append(entries, pair{k, n})
		}
	}
	if len(entries) == 0 {
		return fallback
	}
	// Sort by count desc, then key asc (matches JS Map/Object entry sort).
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[j].n > entries[i].n || (entries[j].n == entries[i].n && entries[j].k < entries[i].k) {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}
	n := len(entries)
	if n > 3 {
		n = 3
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = entries[i].k
	}
	return strings.Join(parts, ", ")
}

func commentFromSeen(seen map[string]int, fallback string) string {
	return commentFromSeenMap(seen, nil, fallback)
}

func primaryFamily(stack string) string {
	first := stack
	if i := strings.Index(stack, ","); i >= 0 {
		first = stack[:i]
	}
	first = strings.TrimSpace(first)
	first = strings.TrimPrefix(first, `"`)
	first = strings.TrimSuffix(first, `"`)
	first = strings.TrimPrefix(first, `'`)
	first = strings.TrimSuffix(first, `'`)
	return strings.TrimSpace(first)
}

var monoFamilyRe = regexp.MustCompile(`(?i)mono|menlo|consolas|courier|jetbrains|berkeley`)

func isMonoFamily(stack string) bool {
	return monoFamilyRe.MatchString(stack)
}

func fontStackFor(primary, role string) string {
	p := strings.TrimSpace(primary)
	if p == "" {
		p = "sans-serif"
	}
	quoted := `"` + strings.ReplaceAll(p, `"`, `\"`) + `"`
	if role == "mono" {
		return quoted + ", ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace"
	}
	return quoted + ", ui-sans-serif, system-ui, sans-serif"
}

func isZeroWidth(width string) bool {
	w := strings.ToLower(strings.TrimSpace(width))
	if w == "" {
		return false
	}
	if w == "none" {
		return true
	}
	return zeroWidthRe.MatchString(w)
}
