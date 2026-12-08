package skrubexport

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

func scaleEntries(tokens []ScaleToken) []ScaleToken {
	seen := map[string]ScaleToken{}
	var order []string
	for _, t := range tokens {
		if t.Value == "" {
			continue
		}
		prev, ok := seen[t.Value]
		if !ok || t.Count > prev.Count {
			if !ok {
				order = append(order, t.Value)
			}
			seen[t.Value] = t
		}
	}
	out := make([]ScaleToken, 0, len(order))
	for _, k := range order {
		out = append(out, seen[k])
	}
	sort.SliceStable(out, func(i, j int) bool {
		da := ParseCssLength(out[i].Value)
		db := ParseCssLength(out[j].Value)
		if da != db {
			return da < db
		}
		return out[i].Value < out[j].Value
	})
	return out
}

const minOddSpacingCount = 8

func isStandardSpacingPx(px float64) bool {
	if math.Trunc(px) != px {
		return false
	}
	if px == 0 || px == 1 {
		return true
	}
	if math.Mod(px, 4) == 0 {
		return true
	}
	return px <= 14 && math.Mod(px, 2) == 0
}

func pruneSpacingOutliers(entries []ScaleToken) []ScaleToken {
	var standard []ScaleToken
	for _, e := range entries {
		if isStandardSpacingPx(ParseCssLength(e.Value)) {
			standard = append(standard, e)
		}
	}
	out := make([]ScaleToken, 0, len(entries))
	for _, e := range entries {
		px := ParseCssLength(e.Value)
		if isStandardSpacingPx(px) {
			out = append(out, e)
			continue
		}
		if e.Count < minOddSpacingCount {
			continue
		}
		near := false
		for _, s := range standard {
			if math.Abs(ParseCssLength(s.Value)-px) <= 1 && s.Count >= e.Count {
				near = true
				break
			}
		}
		if !near {
			out = append(out, e)
		}
	}
	return out
}

func formatTwUnits(units float64) string {
	if math.Abs(units-jsRound(units)) < 1e-9 {
		return strconv.FormatInt(int64(jsRound(units)), 10)
	}
	// Number(units.toFixed(2)) — trim trailing zeros like JS Number
	s := strconv.FormatFloat(units, 'f', 2, 64)
	f, _ := strconv.ParseFloat(s, 64)
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func twSpacingCandidates(px float64) []string {
	if px == 0 {
		return []string{"0"}
	}
	if px == 1 {
		return []string{"px", "0.25"}
	}
	units := px / 4
	exact := formatTwUnits(units)
	half := jsRound(units*2) / 2
	if math.Abs(units-half) <= 0.06 && math.Abs(units-half) > 1e-9 {
		snapped := formatTwUnits(half)
		if snapped != exact {
			return []string{snapped, exact}
		}
	}
	return []string{exact}
}

func twSpacingName(px float64, used map[string]bool) string {
	candidates := twSpacingCandidates(px)
	for _, cand := range candidates {
		if !used[cand] {
			return cand
		}
	}
	base := candidates[0]
	n := 2
	for {
		cand := base + "-" + strconv.Itoa(n)
		n++
		if !used[cand] {
			return cand
		}
	}
}

// NameSpacingAndSizes splits spacing tokens into spacing scale and large layout sizes.
func NameSpacingAndSizes(tokens []ScaleToken) (spacing, sizes []NamedValue) {
	entries := scaleEntries(tokens)
	var scale []ScaleToken
	var large []ScaleToken

	for _, e := range entries {
		v := strings.TrimSpace(e.Value)
		if strings.Contains(v, " ") {
			continue
		}
		px := ParseCssLength(v)
		if !jsFinite(px) {
			continue
		}
		if px < 0 {
			continue
		}
		if px >= sizeThresholdPx && e.Count < 6 {
			large = append(large, e)
			continue
		}
		if px >= sizeThresholdPx*2 {
			large = append(large, e)
			continue
		}
		scale = append(scale, e)
	}

	scale = pruneSpacingOutliers(scale)

	used := map[string]bool{}
	spacing = make([]NamedValue, 0, len(scale))
	for _, e := range scale {
		name := twSpacingName(ParseCssLength(e.Value), used)
		used[name] = true
		spacing = append(spacing, NamedValue{
			Name:    name,
			Value:   NormalizeLength(e.Value),
			Comment: "spacing scale (" + strconv.Itoa(e.Count) + " uses)",
		})
	}
	sizes = make([]NamedValue, 0, len(large))
	for _, e := range large {
		name := twSpacingName(ParseCssLength(e.Value), used)
		used[name] = true
		sizes = append(sizes, NamedValue{
			Name:    name,
			Value:   NormalizeLength(e.Value),
			Comment: "layout size (" + strconv.Itoa(e.Count) + " uses)",
		})
	}
	return spacing, sizes
}

func filterBorderWidthArtifacts(tokens []ScaleToken) []ScaleToken {
	entries := scaleEntries(tokens)
	hasOther := false
	for _, e := range entries {
		if strings.Contains(strings.TrimSpace(e.Value), " ") {
			continue
		}
		px := ParseCssLength(e.Value)
		if !jsFinite(px) || px <= 0 {
			continue
		}
		if px != 3 {
			hasOther = true
			break
		}
	}
	out := make([]ScaleToken, 0, len(entries))
	for _, e := range entries {
		if strings.Contains(strings.TrimSpace(e.Value), " ") {
			continue
		}
		px := ParseCssLength(e.Value)
		if !jsFinite(px) || px <= 0 {
			continue
		}
		if px == 3 && hasOther {
			continue
		}
		out = append(out, e)
	}
	return out
}

// NameBorderWidths names border-width tokens with t-shirt sizes.
func NameBorderWidths(tokens []ScaleToken) []NamedValue {
	cleaned := filterBorderWidthArtifacts(tokens)
	labels := tshirtLabels(len(cleaned))
	out := make([]NamedValue, len(cleaned))
	for i, e := range cleaned {
		out[i] = NamedValue{
			Name:    labels[i],
			Value:   NormalizeLength(e.Value),
			Comment: "border width (" + strconv.Itoa(e.Count) + " uses)",
		}
	}
	return out
}

// NameComponentPaddings extracts multi-value padding shorthands from components.
func NameComponentPaddings(components []Component) []NamedValue {
	type padHit struct {
		value string
		kinds map[string]int
		count int
	}
	byVal := map[string]*padHit{}
	var order []string

	for _, component := range components {
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		p := PaddingShorthand(styles)
		if p == "" || !strings.Contains(p, " ") {
			continue
		}
		hit := byVal[p]
		if hit == nil {
			hit = &padHit{value: p, kinds: map[string]int{}}
			byVal[p] = hit
			order = append(order, p)
		}
		hit.kinds[string(component.Kind)]++
		hit.count++
	}

	if len(byVal) == 0 {
		return nil
	}

	items := make([]*padHit, 0, len(order))
	for _, k := range order {
		items = append(items, byVal[k])
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].value < items[j].value
	})

	used := map[string]bool{}
	out := make([]NamedValue, 0, len(items))
	for _, h := range items {
		topKind := ""
		topN := 0
		for k, n := range h.kinds {
			if n > topN || (n == topN && k < topKind) {
				topKind = k
				topN = n
			}
		}
		base := "padding"
		switch topKind {
		case "button":
			base = "button-padding"
		case "badge":
			base = "badge-padding"
		case "input", "textarea", "select":
			base = "input-padding"
		case "card":
			base = "card-padding"
		case "nav_item":
			base = "nav-padding"
		default:
			if topKind != "" && topKind != "custom" {
				base = topKind + "-padding"
			}
		}
		name := base
		n := 2
		for used[name] {
			name = base + "-" + strconv.Itoa(n)
			n++
		}
		used[name] = true
		out = append(out, NamedValue{
			Name:    name,
			Value:   h.value,
			Comment: commentFromSeen(h.kinds, "component padding"),
		})
	}
	return out
}

// NameRadii names border-radius tokens, collapsing full/pill radii.
func NameRadii(tokens []ScaleToken, components []Component) []NamedValue {
	entries := scaleEntries(tokens)
	var full []ScaleToken
	var scale []ScaleToken
	seenLabels := map[string]map[string]int{}

	for _, e := range entries {
		v := strings.TrimSpace(e.Value)
		if IsFullRadius(v) {
			full = append(full, e)
		} else {
			scale = append(scale, e)
		}
		seenLabels[e.Value] = map[string]int{}
	}

	for _, component := range components {
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		br := RadiusShorthand(styles)
		if br == "" || br == "0" || br == "0px" {
			continue
		}
		fields := strings.Fields(br)
		first := fields[0]
		key := first
		if _, ok := seenLabels[key]; !ok {
			if _, ok2 := seenLabels[br]; ok2 {
				key = br
			} else {
				continue
			}
		}
		m := seenLabels[key]
		m[string(component.Kind)]++
	}

	var out []NamedValue
	if len(full) > 0 {
		best := full[0]
		for _, e := range full[1:] {
			if e.Count > best.Count {
				best = e
			}
		}
		out = append(out, NamedValue{
			Name:  "full",
			Value: "9999px",
			Comment: commentFromSeen(
				seenLabels[best.Value],
				"pill radius (was "+best.Value+")",
			),
		})
	}

	labels := tshirtLabels(len(scale))
	for i, e := range scale {
		out = append(out, NamedValue{
			Name:    labels[i],
			Value:   NormalizeLength(e.Value),
			Comment: commentFromSeen(seenLabels[e.Value], "border radius"),
		})
	}
	return out
}

// NameShadows names box-shadow tokens from usage evidence.
func NameShadows(tokens []ShadowToken, components []Component) []NamedValue {
	sorted := make([]ShadowToken, 0, len(tokens))
	for _, t := range tokens {
		if t.Value == "" || strings.EqualFold(t.Value, "none") {
			continue
		}
		sorted = append(sorted, t)
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Count != sorted[j].Count {
			return sorted[i].Count > sorted[j].Count
		}
		return sorted[i].Value < sorted[j].Value
	})
	index := map[string]int{}
	for i, t := range sorted {
		index[t.Value] = i
	}
	labels := make([]map[string]int, len(sorted))
	for i := range labels {
		labels[i] = map[string]int{}
	}

	for _, component := range components {
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		sh := styles["boxShadow"]
		if sh == "" || strings.EqualFold(sh, "none") {
			continue
		}
		i, ok := index[sh]
		if !ok {
			continue
		}
		labels[i][string(component.Kind)]++
	}

	claimed := map[int]bool{}
	used := map[string]bool{}
	var out []NamedValue
	claim := func(name string, pred func(i int) bool) {
		if used[name] {
			return
		}
		best := -1
		for i := range sorted {
			if claimed[i] || !pred(i) {
				continue
			}
			if best < 0 || sorted[i].Count > sorted[best].Count {
				best = i
			}
		}
		if best < 0 {
			return
		}
		claimed[best] = true
		used[name] = true
		out = append(out, NamedValue{
			Name:    name,
			Value:   sorted[best].Value,
			Comment: commentFromSeen(labels[best], "box shadow"),
		})
	}
	claim("card", func(i int) bool { return labels[i]["card"] > 0 })
	claim("button", func(i int) bool { return labels[i]["button"] > 0 })

	scaleNames := []string{"sm", "md", "lg", "xl", "2xl"}
	si := 0
	extra := 1
	for i := range sorted {
		if claimed[i] {
			continue
		}
		var name string
		if si < len(scaleNames) {
			name = scaleNames[si]
			si++
		} else {
			name = "extra-" + strconv.Itoa(extra)
			extra++
		}
		for used[name] {
			name = "extra-" + strconv.Itoa(extra)
			extra++
		}
		used[name] = true
		claimed[i] = true
		out = append(out, NamedValue{
			Name:    name,
			Value:   sorted[i].Value,
			Comment: commentFromSeen(labels[i], "box shadow"),
		})
	}
	return out
}
