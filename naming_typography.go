package skrubexport

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

// NameFonts assigns heading/sans/mono (and leftover) font stack names.
func NameFonts(fonts []string, components []Component) []NamedValue {
	if len(fonts) == 0 {
		return nil
	}
	type fontMeta struct {
		stack   string
		primary string
		heading int
		body    int
		mono    bool
		claimed bool
	}
	metas := make([]*fontMeta, len(fonts))
	for i, stack := range fonts {
		metas[i] = &fontMeta{
			stack:   stack,
			primary: primaryFamily(stack),
			mono:    isMonoFamily(stack),
		}
	}

	for _, component := range components {
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		ff := styles["fontFamily"]
		if ff == "" {
			continue
		}
		primary := strings.ToLower(primaryFamily(ff))
		var meta *fontMeta
		for _, m := range metas {
			if strings.ToLower(m.primary) == primary {
				meta = m
				break
			}
		}
		if meta == nil {
			for _, m := range metas {
				if strings.Contains(strings.ToLower(m.stack), primary) {
					meta = m
					break
				}
			}
		}
		if meta == nil {
			continue
		}
		if component.Kind == KindHeading {
			meta.heading++
		} else {
			meta.body++
		}
		if isMonoFamily(ff) {
			meta.mono = true
		}
	}

	used := map[string]bool{}
	var out []NamedValue
	claim := func(name string, pred func(*fontMeta) bool, better func(a, b *fontMeta) bool) {
		if used[name] {
			return
		}
		best := -1
		for i, m := range metas {
			if m.claimed || !pred(m) {
				continue
			}
			if best < 0 || better(m, metas[best]) {
				best = i
			}
		}
		if best < 0 {
			return
		}
		metas[best].claimed = true
		used[name] = true
		comment := "typeface"
		switch name {
		case "heading":
			comment = "headings"
		case "sans":
			comment = "body text"
		case "mono":
			comment = "monospace"
		}
		out = append(out, NamedValue{
			Name:    name,
			Value:   fontStackFor(metas[best].primary, name),
			Comment: comment,
		})
	}

	claim("mono",
		func(m *fontMeta) bool { return m.mono },
		func(a, b *fontMeta) bool { return a.body+a.heading >= b.body+b.heading },
	)
	claim("heading",
		func(m *fontMeta) bool { return !m.mono && m.heading > 0 },
		func(a, b *fontMeta) bool { return a.heading > b.heading },
	)
	claim("sans",
		func(m *fontMeta) bool { return !m.mono },
		func(a, b *fontMeta) bool { return a.body > b.body },
	)

	alias := func(from, to, comment string) {
		if used[to] || !used[from] {
			return
		}
		var src *NamedValue
		for i := range out {
			if out[i].Name == from {
				src = &out[i]
				break
			}
		}
		if src == nil {
			return
		}
		out = append(out, NamedValue{
			Name:    to,
			Value:   fontStackFor(primaryFamily(src.Value), to),
			Comment: comment,
		})
		used[to] = true
	}
	alias("heading", "sans", "body text")
	alias("sans", "heading", "headings")

	for _, m := range metas {
		if m.claimed {
			continue
		}
		name := Slugify(m.primary)
		if name == "" {
			name = "font"
		}
		base := name
		n := 2
		for used[name] {
			name = base + "-" + strconv.Itoa(n)
			n++
		}
		used[name] = true
		role := "sans"
		if m.mono {
			role = "mono"
		}
		out = append(out, NamedValue{
			Name:    name,
			Value:   fontStackFor(m.primary, role),
			Comment: "typeface",
		})
	}
	return out
}

// NameTypography names font-size tokens with t-shirt or px-based labels.
func NameTypography(tokens []TypographyToken) []NamedValue {
	sorted := append([]TypographyToken{}, tokens...)
	sort.SliceStable(sorted, func(i, j int) bool {
		da := ParseCssLength(sorted[i].FontSize)
		db := ParseCssLength(sorted[j].FontSize)
		if da != db {
			return da < db
		}
		return sorted[i].Count > sorted[j].Count
	})
	labels := tshirtLabels(len(sorted))
	var names []string
	if len(sorted) <= 5 {
		names = labels
	} else if len(sorted) <= len(tshirtLabelsAll) {
		names = labels
	} else {
		bases := make([]string, len(sorted))
		for i, t := range sorted {
			px := ParseCssLength(t.FontSize)
			if jsFinite(px) && px != math.Inf(1) {
				bases[i] = strconv.FormatInt(int64(jsRound(px)), 10)
			} else {
				bases[i] = strconv.Itoa(i + 1)
			}
		}
		names = uniqueNames(bases)
	}
	out := make([]NamedValue, len(sorted))
	for i, token := range sorted {
		name := "text-" + strconv.Itoa(i+1)
		if i < len(names) && names[i] != "" {
			name = names[i]
		}
		out[i] = NamedValue{Name: name, Value: token.FontSize}
	}
	return out
}

// NameMotion names duration/easing/delay motion tokens.
func NameMotion(tokens []MotionToken) NamedMotion {
	byProp := func(property MotionProperty) []MotionToken {
		var items []MotionToken
		for _, t := range tokens {
			if t.Property == property {
				items = append(items, t)
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			if property == MotionTimingFunction {
				return items[i].Count > items[j].Count
			}
			da := ParseCssTime(items[i].Value)
			db := ParseCssTime(items[j].Value)
			if da == db {
				return false
			}
			return da < db
		})
		return items
	}

	durations := byProp(MotionDuration)
	easings := byProp(MotionTimingFunction)
	delays := byProp(MotionDelay)

	nameTimed := func(items []MotionToken, fallback string) []NamedValue {
		if len(items) == 0 {
			return nil
		}
		if len(items) == 1 {
			return []NamedValue{{Name: "DEFAULT", Value: items[0].Value}}
		}
		labels := tshirtLabels(len(items))
		out := make([]NamedValue, len(items))
		for i, t := range items {
			name := fallback + "-" + strconv.Itoa(i+1)
			if i < len(labels) && labels[i] != "" {
				name = labels[i]
			}
			out[i] = NamedValue{Name: name, Value: t.Value}
		}
		return out
	}

	easingOut := make([]NamedValue, len(easings))
	for i, t := range easings {
		name := "ease-" + strconv.Itoa(i+1)
		if len(easings) == 1 {
			name = "DEFAULT"
		}
		easingOut[i] = NamedValue{Name: name, Value: t.Value}
	}

	return NamedMotion{
		Duration: nameTimed(durations, "duration"),
		Easing:   easingOut,
		Delay:    nameTimed(delays, "delay"),
	}
}

// NameBreakpoints names breakpoint tokens with sm/md/lg/xl/2xl labels.
func NameBreakpoints(tokens []BreakpointToken) []NamedValue {
	sorted := append([]BreakpointToken{}, tokens...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return ParseCssLength(sorted[i].Value) < ParseCssLength(sorted[j].Value)
	})
	labels := []string{"sm", "md", "lg", "xl", "2xl"}
	out := make([]NamedValue, len(sorted))
	for i, token := range sorted {
		name := strconv.FormatInt(int64(jsRound(ParseCssLength(token.Value))), 10)
		if i < len(labels) {
			name = labels[i]
		}
		out[i] = NamedValue{Name: name, Value: token.Value}
	}
	return out
}
