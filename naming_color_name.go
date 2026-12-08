package skrubexport

import (
	"math"
	"sort"
	"strconv"
	"strings"
)

type colorInfo struct {
	value      string
	original   string
	usageShare float64
	count      int
	roles      map[string]bool
	seen       map[string]int
}

func colorRolesSet(roles []ColorRole) map[string]bool {
	out := map[string]bool{}
	for _, r := range roles {
		out[string(r)] = true
	}
	return out
}

func prepareColors(colors []ColorToken) []*colorInfo {
	byVal := map[string]*colorInfo{}
	var order []string

	for _, token := range colors {
		canon, origNote, ok := CanonicalizeColorDetailed(token.Value)
		if !ok {
			continue
		}
		prev := byVal[canon]
		roles := colorRolesSet(token.Roles)
		if prev == nil || token.Count > prev.count {
			if prev != nil {
				for r := range prev.roles {
					roles[r] = true
				}
			}
			ci := &colorInfo{
				value:      canon,
				original:   origNote,
				usageShare: token.UsageShare,
				count:      token.Count,
				roles:      roles,
				seen:       map[string]int{},
			}
			if ci.original == "" && prev != nil {
				ci.original = prev.original
			}
			if prev == nil {
				order = append(order, canon)
			}
			byVal[canon] = ci
		} else {
			for r := range roles {
				prev.roles[r] = true
			}
			byVal[canon] = prev
		}
	}

	out := make([]*colorInfo, 0, len(order))
	for _, k := range order {
		out = append(out, byVal[k])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].count != out[j].count {
			return out[i].count > out[j].count
		}
		return out[i].value < out[j].value
	})
	return out
}

func markSeen(c *colorInfo, label string) {
	c.seen[label]++
}

func collectColorEvidence(colors []*colorInfo, components []Component) {
	index := map[string]int{}
	for i, c := range colors {
		index[c.value] = i
	}
	mark := func(raw, label string) {
		if raw == "" {
			return
		}
		canon, _, ok := CanonicalizeColorDetailed(raw)
		if !ok {
			return
		}
		i, ok := index[canon]
		if !ok {
			return
		}
		markSeen(colors[i], label)
	}
	markBorder := func(styles StyleMap, label string) {
		if !borderColorIsPainted(styles, "borderColor") {
			return
		}
		mark(styles["borderColor"], label)
	}

	for _, component := range components {
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		kind := string(component.Kind)
		switch component.Kind {
		case KindButton:
			mark(styles["backgroundColor"], "button background")
			mark(styles["color"], "button text")
			markBorder(styles, "button border")
		case KindHeading:
			mark(styles["color"], "heading text")
		case KindLink:
			mark(styles["color"], "link text")
		case KindNavItem:
			mark(styles["color"], "nav link")
		case KindCard:
			mark(styles["backgroundColor"], "card background")
			mark(styles["color"], "card text")
			markBorder(styles, "card border")
		case KindBadge:
			mark(styles["backgroundColor"], "badge background")
			mark(styles["color"], "badge text")
		case KindInput, KindTextarea, KindSelect:
			mark(styles["backgroundColor"], "input background")
			mark(styles["color"], "input text")
			markBorder(styles, "input border")
		default:
			mark(styles["backgroundColor"], kind+" background")
			mark(styles["color"], kind+" text")
		}
	}
}

type ctaCandidate struct {
	bg    string
	fg    string
	kind  string
	area  float64
	count int
	name  string
}

func ctaScore(c ctaCandidate) float64 {
	kindBoost := 1.0
	switch c.kind {
	case "button":
		kindBoost = 3
	case "link":
		kindBoost = 2.2
	case "badge":
		kindBoost = 0.6
	}
	avg := c.area / math.Max(float64(c.count), 1)
	return avg * float64(c.count) * kindBoost
}

func collectCTAs(components []Component) []ctaCandidate {
	agg := map[string]*ctaCandidate{}
	var order []string
	for _, component := range components {
		kind := string(component.Kind)
		if kind != "button" && kind != "link" && kind != "badge" {
			continue
		}
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		bg, _ := CanonicalizeColor(styles["backgroundColor"])
		fg, _ := CanonicalizeColor(styles["color"])
		if bg == "" || !IsOpaque(bg) {
			continue
		}
		w := component.Box.Width
		h := component.Box.Height
		if w <= 0 || h <= 0 {
			continue
		}
		if w*h > 120_000 && (h > 120 || w > 600) {
			continue
		}
		controlLike := h >= 24 && h <= 72 && w >= 48 && w <= 480
		if kind == "link" && !controlLike {
			if h > 96 || w > 560 {
				continue
			}
		}
		k := bg + "|" + fg + "|" + kind
		hit := agg[k]
		if hit == nil {
			hit = &ctaCandidate{bg: bg, fg: fg, kind: kind, name: component.Name}
			agg[k] = hit
			order = append(order, k)
		}
		hit.count++
		hit.area += w * h
	}
	out := make([]ctaCandidate, 0, len(order))
	for _, k := range order {
		out = append(out, *agg[k])
	}
	sort.SliceStable(out, func(i, j int) bool {
		sa := ctaScore(out[i])
		sb := ctaScore(out[j])
		if sa != sb {
			return sa > sb
		}
		return out[i].bg < out[j].bg
	})
	return out
}

func pickPrimaryCTA(ctas []ctaCandidate, bg string, claimed map[string]bool, colors []*colorInfo) (ctaBg, ctaFg string) {
	for _, cta := range ctas {
		if claimed[cta.bg] {
			continue
		}
		if !ctaFillContrasts(cta.bg, bg) {
			continue
		}
		return cta.bg, cta.fg
	}
	var best *ctaCandidate
	bestChroma := 0.0
	bestScore := math.Inf(-1)
	for i := range ctas {
		cta := &ctas[i]
		if claimed[cta.bg] || Chroma(cta.bg) <= 40 {
			continue
		}
		ch := Chroma(cta.bg)
		sc := ctaScore(*cta)
		if ch > bestChroma || (ch == bestChroma && sc > bestScore) {
			best = cta
			bestChroma = ch
			bestScore = sc
		}
	}
	if best != nil {
		return best.bg, best.fg
	}

	var bestColor *colorInfo
	bestScore = math.Inf(-1)
	for _, c := range colors {
		if claimed[c.value] || !IsOpaque(c.value) || Chroma(c.value) <= 40 {
			continue
		}
		s := float64(c.count)*20 + Chroma(c.value)*2
		s += float64(c.seen["button background"]) * 80
		s += float64(c.seen["link text"]+c.seen["nav link"]) * 40
		if c.roles["background"] || c.roles["fill"] {
			s += 30
		}
		if s > bestScore {
			bestScore = s
			bestColor = c
		}
	}
	if bestColor != nil {
		return bestColor.value, ""
	}
	return "", ""
}

func linkTextCounts(components []Component) map[string]int {
	out := map[string]int{}
	for _, component := range components {
		if component.Kind != KindLink && component.Kind != KindNavItem {
			continue
		}
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		col, ok := CanonicalizeColor(styles["color"])
		if !ok || !IsOpaque(col) {
			continue
		}
		out[col]++
	}
	return out
}

type borderGate struct {
	width []string
	style []string
}

var borderColorGates = map[string]borderGate{
	"borderColor": {
		width: []string{"borderWidth", "borderTopWidth"},
		style: []string{"borderStyle", "borderTopStyle"},
	},
	"borderTopColor":    {width: []string{"borderTopWidth"}, style: []string{"borderTopStyle"}},
	"borderRightColor":  {width: []string{"borderRightWidth"}, style: []string{"borderRightStyle"}},
	"borderBottomColor": {width: []string{"borderBottomWidth"}, style: []string{"borderBottomStyle"}},
	"borderLeftColor":   {width: []string{"borderLeftWidth"}, style: []string{"borderLeftStyle"}},
	"outlineColor":      {width: []string{"outlineWidth"}, style: []string{"outlineStyle"}},
}

func borderColorIsPainted(styles StyleMap, colorKey string) bool {
	gate, ok := borderColorGates[colorKey]
	if !ok {
		return true
	}
	for _, k := range gate.style {
		v := strings.ToLower(strings.TrimSpace(styles[k]))
		if v == "none" || v == "hidden" {
			return false
		}
		if v != "" {
			break
		}
	}
	for _, k := range gate.width {
		v, exists := styles[k]
		if !exists || v == "" {
			continue
		}
		if isZeroWidth(v) {
			return false
		}
		break
	}
	return true
}

func borderColorCounts(components []Component) map[string]int {
	out := map[string]int{}
	keys := []string{"borderColor", "borderTopColor", "borderBottomColor", "outlineColor"}
	for _, component := range components {
		styles := DefaultStyles(component)
		if styles == nil {
			continue
		}
		for _, key := range keys {
			if !borderColorIsPainted(styles, key) {
				continue
			}
			col, ok := CanonicalizeColor(styles[key])
			if !ok {
				continue
			}
			out[col]++
		}
	}
	return out
}

// NameColors assigns semantic / palette names to captured colors.
func NameColors(colors []ColorToken, components []Component) []NamedValue {
	prepared := prepareColors(colors)
	collectColorEvidence(prepared, components)
	byVal := map[string]*colorInfo{}
	for _, c := range prepared {
		byVal[c.value] = c
	}

	claimed := map[string]bool{}
	usedNames := map[string]bool{}
	type slot struct {
		name, value, comment string
		group                int
	}
	var slots []slot

	take := func(name, value, comment string, group int) bool {
		if value == "" || claimed[value] || usedNames[name] {
			return false
		}
		if _, ok := byVal[value]; !ok {
			return false
		}
		claimed[value] = true
		usedNames[name] = true
		slots = append(slots, slot{name: name, value: value, comment: comment, group: group})
		return true
	}

	findBest := func(pred func(*colorInfo) bool, score func(*colorInfo) float64) *colorInfo {
		var best *colorInfo
		bestScore := math.Inf(-1)
		for _, c := range prepared {
			if claimed[c.value] || !pred(c) {
				continue
			}
			s := score(c)
			if s > bestScore {
				bestScore = s
				best = c
			}
		}
		return best
	}

	bgInfo := findBest(
		func(c *colorInfo) bool {
			return IsOpaque(c.value) && isNeutral(c.value) &&
				(c.roles["background"] || c.seen["card background"] > 0)
		},
		func(c *colorInfo) float64 {
			s := float64(c.count)*10 + float64(c.seen["card background"])*40
			if c.roles["background"] {
				s += 200
			}
			l := RelativeLuminance(c.value)
			s += math.Max(l, 1-l) * 80
			return s
		},
	)
	bg := "#ffffff"
	if bgInfo != nil {
		bg = bgInfo.value
		take("background", bg, "page background", 0)
	}
	darkSite := RelativeLuminance(bg) < 0.45

	{
		c := findBest(
			func(c *colorInfo) bool {
				return IsOpaque(c.value) &&
					(c.roles["text"] || c.seen["heading text"] > 0 || c.seen["card text"] > 0) &&
					ContrastRatio(c.value, bg) >= 4.5
			},
			func(c *colorInfo) float64 {
				cr := ContrastRatio(c.value, bg)
				return float64(c.count)*8 +
					float64(c.seen["heading text"])*60 +
					float64(c.seen["card text"])*20 +
					(cr-4.5)*30
			},
		)
		if c != nil {
			take("foreground", c.value, "primary text against background", 0)
		}
	}

	{
		c := findBest(
			func(c *colorInfo) bool {
				if !IsOpaque(c.value) {
					return false
				}
				cr := ContrastRatio(c.value, bg)
				return cr >= 2.2 && cr < 7.0 &&
					(c.roles["text"] ||
						c.seen["button text"] > 0 ||
						c.seen["badge text"] > 0 ||
						c.seen["link text"] > 0 ||
						c.seen["nav link"] > 0)
			},
			func(c *colorInfo) float64 {
				cr := ContrastRatio(c.value, bg)
				target := 3.5
				return float64(c.count)*10 -
					math.Abs(cr-target)*40 +
					float64(c.seen["link text"]+c.seen["nav link"]+c.seen["badge text"])*15
			},
		)
		if c != nil {
			take("muted-foreground", c.value, "secondary text against background", 0)
		}
	}

	borderHits := borderColorCounts(components)
	{
		c := findBest(
			func(c *colorInfo) bool {
				if claimed[c.value] {
					return false
				}
				if IsOpaque(c.value) {
					if !isNeutral(c.value) {
						return false
					}
					return luminanceDelta(c.value, bg) < 0.22 && ContrastRatio(c.value, bg) < 3.5
				}
				return c.roles["border"] || borderHits[c.value] > 0
			},
			func(c *colorInfo) float64 {
				s := float64(borderHits[c.value])*50 + float64(c.count)*3
				if c.roles["border"] {
					s += 80
				}
				if IsOpaque(c.value) {
					s += (0.22 - luminanceDelta(c.value, bg)) * 200
					s -= math.Max(0, ContrastRatio(c.value, bg)-2.5) * 60
				} else {
					s += float64(c.count) * 5
				}
				return s
			},
		)
		if c != nil {
			take("border", c.value, "low-contrast border against background", 0)
		}
	}

	ctas := collectCTAs(components)
	primaryBg, primaryFg := pickPrimaryCTA(ctas, bg, claimed, prepared)
	if primaryBg != "" {
		take("primary", primaryBg, "primary CTA fill", 0)
		if primaryFg != "" {
			if _, ok := byVal[primaryFg]; ok && !claimed[primaryFg] {
				take("primary-foreground", primaryFg, "primary CTA text", 0)
			}
		}
	}

	{
		c := findBest(
			func(c *colorInfo) bool {
				if c.value == bg || !IsOpaque(c.value) || !isNeutral(c.value) {
					return false
				}
				if c.seen["card background"] > 0 && luminanceDelta(c.value, bg) < 0.2 {
					return true
				}
				return isElevatedSurface(c.value, bg, darkSite)
			},
			func(c *colorInfo) float64 {
				return float64(c.seen["card background"])*100 + float64(c.count)*5 - luminanceDelta(c.value, bg)*50
			},
		)
		if c != nil {
			take("card", c.value, "card surface", 0)
		}
	}
	{
		c := findBest(
			func(c *colorInfo) bool {
				return isElevatedSurface(c.value, bg, darkSite)
			},
			func(c *colorInfo) float64 {
				return float64(c.count)*5 +
					float64(c.seen["badge background"]+c.seen["input background"])*20 -
					luminanceDelta(c.value, bg)*100
			},
		)
		if c != nil {
			take("muted", c.value, "muted surface near background", 0)
		}
	}

	{
		type pair struct {
			v string
			n int
		}
		var linkHits []pair
		for v, n := range linkTextCounts(components) {
			linkHits = append(linkHits, pair{v, n})
		}
		sort.SliceStable(linkHits, func(i, j int) bool {
			if linkHits[i].n != linkHits[j].n {
				return linkHits[i].n > linkHits[j].n
			}
			return linkHits[i].v < linkHits[j].v
		})
		for _, hit := range linkHits {
			if claimed[hit.v] {
				continue
			}
			if ContrastRatio(hit.v, bg) < 2.5 {
				continue
			}
			take("link", hit.v, "link text", 1)
			break
		}
	}

	{
		c := findBest(
			func(c *colorInfo) bool {
				return IsOpaque(c.value) && Chroma(c.value) > 40 && c.count >= 2
			},
			func(c *colorInfo) float64 {
				return float64(c.count)*20 + Chroma(c.value)*2
			},
		)
		if c != nil {
			take("accent", c.value, "accent color", 0)
		}
	}

	{
		c := findBest(
			func(c *colorInfo) bool {
				return c.seen["button background"] > 0 && IsOpaque(c.value)
			},
			func(c *colorInfo) float64 {
				return float64(c.seen["button background"]) * 10
			},
		)
		if c != nil {
			take("button-primary-bg", c.value, "button fill", 1)
		}
	}
	{
		c := findBest(
			func(c *colorInfo) bool {
				return c.seen["button text"] > 0 && IsOpaque(c.value)
			},
			func(c *colorInfo) float64 {
				return float64(c.seen["button text"]) * 10
			},
		)
		if c != nil {
			take("button-primary-text", c.value, "button text", 1)
		}
	}
	{
		c := findBest(
			func(c *colorInfo) bool {
				return c.seen["heading text"] > 0 && IsOpaque(c.value) && ContrastRatio(c.value, bg) >= 3
			},
			func(c *colorInfo) float64 {
				return float64(c.seen["heading text"]) * 10
			},
		)
		if c != nil {
			take("heading", c.value, "heading text", 1)
		}
	}

	type alphaBucket struct {
		tone string
		pct  int
		best *colorInfo
	}
	buckets := map[string]*alphaBucket{}
	var bucketOrder []string
	for _, c := range prepared {
		if claimed[c.value] || IsOpaque(c.value) {
			continue
		}
		tone, pct, ok := alphaTonePct(c.value)
		if !ok {
			continue
		}
		if isNegligibleAlpha(c.value, c.count) {
			continue
		}
		rounded := int(jsRound(float64(pct)/5.0) * 5)
		if rounded < 1 {
			rounded = 5
		}
		key := tone + "-" + strconv.Itoa(rounded)
		prev := buckets[key]
		if prev == nil || c.count > prev.best.count {
			if prev == nil {
				bucketOrder = append(bucketOrder, key)
			}
			buckets[key] = &alphaBucket{tone: tone, pct: rounded, best: c}
		}
	}
	alphaList := make([]*alphaBucket, 0, len(bucketOrder))
	for _, k := range bucketOrder {
		alphaList = append(alphaList, buckets[k])
	}
	sort.SliceStable(alphaList, func(i, j int) bool {
		if alphaList[i].tone != alphaList[j].tone {
			return alphaList[i].tone < alphaList[j].tone
		}
		return alphaList[i].pct < alphaList[j].pct
	})
	for _, b := range alphaList {
		name := uniqueTokenName(b.tone+"-"+strconv.Itoa(b.pct), usedNames)
		comment := "translucent color"
		if b.best.roles["shadow"] {
			comment = "shadow tint"
		} else if b.best.roles["border"] || borderHits[b.best.value] > 0 {
			comment = "translucent border"
		} else if b.best.roles["background"] {
			comment = "translucent surface"
		}
		take(name, b.best.value, comment, 3)
	}

	for _, c := range prepared {
		if claimed[c.value] {
			continue
		}
		if !IsOpaque(c.value) {
			continue
		}
		name := uniqueTokenName(huePaletteName(c.value), usedNames)
		take(name, c.value, "palette color", 2)
	}

	coreOrder := map[string]int{
		"background": 1, "foreground": 2, "card": 3, "muted": 4,
		"muted-foreground": 5, "border": 6, "primary": 7, "primary-foreground": 8,
		"accent": 9,
		"button-primary-bg": 20, "button-primary-text": 21, "button-primary-border": 22,
		"heading": 23, "link": 24,
	}

	sort.SliceStable(slots, func(i, j int) bool {
		a, b := slots[i], slots[j]
		if a.group != b.group {
			return a.group < b.group
		}
		if a.group == 0 || a.group == 1 {
			oi, oj := 50, 50
			if v, ok := coreOrder[a.name]; ok {
				oi = v
			}
			if v, ok := coreOrder[b.name]; ok {
				oj = v
			}
			if oi != oj {
				return oi < oj
			}
		}
		if a.group == 3 {
			return a.name < b.name
		}
		return a.name < b.name
	})

	out := make([]NamedValue, len(slots))
	for i, s := range slots {
		out[i] = NamedValue{Name: s.name, Value: s.value, Comment: s.comment}
	}
	return out
}
