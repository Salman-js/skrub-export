package skrubexport

import (
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func init() {
	registerFunc(FormatCvaReact, exportCvaReact)
}

func cvaColor(v string) string {
	c, ok := CanonicalizeColor(v)
	if !ok {
		return ""
	}
	return c
}

func cvaS(v string) string {
	return strings.TrimSpace(v)
}

func cvaFields(v string) []string {
	return strings.Fields(strings.TrimSpace(v))
}

func cvaFmt(n float64) string {
	if math.IsNaN(n) {
		return "NaN"
	}
	if math.IsInf(n, 1) {
		return "Infinity"
	}
	if math.IsInf(n, -1) {
		return "-Infinity"
	}
	if n == math.Trunc(n) && math.Abs(n) < 1e21 {
		return strconv.FormatInt(int64(n), 10)
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

func cvaIsFinite(n float64) bool {
	return !math.IsNaN(n) && !math.IsInf(n, 0)
}

func cvaJsRound(n float64) float64 {
	// Match Math.round for non-negative values (opacity scaling).
	return math.Floor(n + 0.5)
}

func isZeroBox(shorthand string) bool {
	f := cvaFields(shorthand)
	if len(f) == 0 {
		return true
	}
	for _, x := range f {
		if ParseCssLength(x) != 0 {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Token lookups (class names reference the exported v4 theme names)
// ---------------------------------------------------------------------------

type cvaCtx struct {
	pageBg   string
	color    map[string]string
	radius   map[string]string
	padding  map[string]string
	fontSize map[string]string
	shadow   map[string]string
}

func newCvaCtx(named NamedTokenSet) *cvaCtx {
	ctx := &cvaCtx{
		pageBg:   "#ffffff",
		color:    map[string]string{},
		radius:   map[string]string{},
		padding:  map[string]string{},
		fontSize: map[string]string{},
		shadow:   map[string]string{},
	}
	for _, c := range named.Colors {
		if _, ok := ctx.color[c.Value]; !ok {
			ctx.color[c.Value] = c.Name
		}
		if c.Name == "background" && IsOpaque(c.Value) {
			ctx.pageBg = c.Value
		}
	}
	for _, r := range named.Radii {
		ctx.radius[NormalizeLength(r.Value)] = r.Name
	}
	for _, p := range named.Paddings {
		ctx.padding[p.Value] = p.Name
	}
	for _, f := range named.FontSizes {
		ctx.fontSize[f.Value] = f.Name
	}
	for _, sh := range named.Shadows {
		ctx.shadow[sh.Value] = sh.Name
	}
	return ctx
}

func escapeArbitrary(v string) string {
	return strings.Join(cvaFields(v), "_")
}

func colorUtil(ctx *cvaCtx, prefix, canon string) string {
	if canon == "" {
		return ""
	}
	if name, ok := ctx.color[canon]; ok {
		return prefix + "-" + CssKey(name)
	}
	return prefix + "-[" + canon + "]"
}

func twPx(px float64) string {
	if px == 0 {
		return "0"
	}
	if px == 1 {
		return "px"
	}
	if px == math.Trunc(px) {
		return cvaFmt(px / 4)
	}
	return "[" + cvaFmt(px) + "px]"
}

func spaceUtil(prefix string, px float64) string {
	return prefix + "-" + twPx(px)
}

func radiusClass(ctx *cvaCtx, shorthand string) string {
	if isZeroBox(shorthand) {
		return ""
	}
	f := cvaFields(shorthand)
	if len(f) == 1 {
		v := NormalizeLength(f[0])
		if IsFullRadius(v) {
			return "rounded-full"
		}
		if name, ok := ctx.radius[v]; ok {
			return "rounded-" + CssKey(name)
		}
		return "rounded-[" + v + "]"
	}
	return "rounded-[" + escapeArbitrary(shorthand) + "]"
}

func paddingClasses(ctx *cvaCtx, shorthand string) []string {
	if isZeroBox(shorthand) {
		return nil
	}
	if name, ok := ctx.padding[shorthand]; ok {
		return []string{"p-(--" + CssKey(name) + ")"}
	}
	f := cvaFields(shorthand)
	var t, r, b, l string
	switch len(f) {
	case 1:
		t, r, b, l = f[0], f[0], f[0], f[0]
	case 2:
		t, r, b, l = f[0], f[1], f[0], f[1]
	case 3:
		t, r, b, l = f[0], f[1], f[2], f[1]
	default:
		t, r, b, l = f[0], f[1], f[2], f[3]
	}
	px := func(v string) float64 {
		n := ParseCssLength(v)
		if cvaIsFinite(n) {
			return n
		}
		return 0
	}
	pt, pr, pb, pl := px(t), px(r), px(b), px(l)
	var out []string
	add := func(prefix string, v float64) {
		if v != 0 {
			out = append(out, spaceUtil(prefix, v))
		}
	}
	if pt == pr && pr == pb && pb == pl {
		add("p", pt)
	} else if pt == pb && pr == pl {
		add("py", pt)
		add("px", pr)
	} else {
		add("pt", pt)
		add("pr", pr)
		add("pb", pb)
		add("pl", pl)
	}
	return out
}

func fontSizeClass(ctx *cvaCtx, size string) string {
	size = strings.TrimSpace(size)
	if size == "" {
		return ""
	}
	if name, ok := ctx.fontSize[size]; ok {
		return "text-" + CssKey(name)
	}
	return "text-[" + size + "]"
}

func fontWeightClass(weight string) string {
	switch strings.TrimSpace(weight) {
	case "", "400", "normal":
		return ""
	case "100":
		return "font-thin"
	case "200":
		return "font-extralight"
	case "300":
		return "font-light"
	case "500":
		return "font-medium"
	case "600":
		return "font-semibold"
	case "700", "bold":
		return "font-bold"
	case "800":
		return "font-extrabold"
	case "900":
		return "font-black"
	default:
		return "font-[" + strings.TrimSpace(weight) + "]"
	}
}

func visibleShadow(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" || strings.EqualFold(v, "none") {
		return false
	}
	layers, ok := ParseCssShadow(v)
	if !ok {
		return true
	}
	for _, l := range layers {
		p, pok := ParseHex(cvaColor(l.Color))
		if !pok || p.A > 0.01 {
			return true
		}
	}
	return false
}

func shadowClass(ctx *cvaCtx, v string) string {
	if !visibleShadow(v) {
		return ""
	}
	if name, ok := ctx.shadow[v]; ok {
		return "shadow-" + CssKey(name)
	}
	return "shadow-[" + escapeArbitrary(v) + "]"
}

func borderWidthClass(px float64) string {
	if px <= 0 {
		return ""
	}
	if px == 1 {
		return "border"
	}
	if px == math.Trunc(px) {
		return "border-" + cvaFmt(px)
	}
	return "border-[" + cvaFmt(px) + "px]"
}

// ---------------------------------------------------------------------------
// Clusters
// ---------------------------------------------------------------------------

type cvaCluster struct {
	usage      int
	styles     StyleMap
	states     map[string]StyleMap
	bg         string
	fg         string
	borderCol  string
	borderW    float64
	radius     string
	padding    string
	fontSize   string
	fontWeight string
	shadow     string
	decoration string
	width      float64
	height     float64
}

func alphaOf(hex string) (float64, bool) {
	p, ok := ParseHex(hex)
	if !ok {
		return 0, false
	}
	return p.A, true
}

func filled(c *cvaCluster) bool {
	a, ok := alphaOf(c.bg)
	return c.bg != "" && ok && a > 0.01
}

func bordered(c *cvaCluster) bool {
	if c.borderCol == "" || c.borderW <= 0 {
		return false
	}
	a, ok := alphaOf(c.borderCol)
	return ok && a > 0.01 && c.borderCol != c.bg
}

func appearanceKey(c *cvaCluster) string {
	b := ""
	if bordered(c) {
		b = c.borderCol + "/" + cvaFmt(c.borderW)
	}
	sh := ""
	if visibleShadow(c.shadow) {
		sh = c.shadow
	}
	return strings.Join([]string{c.bg, c.fg, b, sh, c.decoration}, "|")
}

func geometryKey(c *cvaCluster) string {
	return strings.Join([]string{c.radius, c.padding, c.fontSize, c.fontWeight, cvaFmt(c.height)}, "|")
}

func firstPaintedBorder(styles StyleMap) (string, float64) {
	for _, side := range []string{"Top", "Right", "Bottom", "Left"} {
		st := strings.ToLower(cvaS(styles["border"+side+"Style"]))
		if st == "none" || st == "hidden" {
			continue
		}
		w := ParseCssLength(styles["border"+side+"Width"])
		if !cvaIsFinite(w) || w <= 0 {
			continue
		}
		col := cvaColor(styles["border"+side+"Color"])
		if col != "" {
			return col, w
		}
	}
	return "", 0
}

var borderUnpaintedRe = regexp.MustCompile(`(?i)^(none|0+(\.0+)?(px|em|rem)?)$`)

func borderColorUnpainted(styles StyleMap) bool {
	style := strings.ToLower(cvaS(styles["borderStyle"]))
	if style == "none" || style == "hidden" {
		return true
	}
	w := styles["borderWidth"]
	if strings.TrimSpace(w) != "" && borderUnpaintedRe.MatchString(strings.TrimSpace(w)) {
		return true
	}
	return false
}

func clusterFromComponent(c Component, styles StyleMap) *cvaCluster {
	cl := &cvaCluster{
		usage:      1,
		styles:     styles,
		bg:         cvaColor(styles["backgroundColor"]),
		fg:         cvaColor(styles["color"]),
		radius:     RadiusShorthand(styles),
		padding:    PaddingShorthand(styles),
		fontSize:   cvaS(styles["fontSize"]),
		fontWeight: cvaS(styles["fontWeight"]),
		shadow:     cvaS(styles["boxShadow"]),
		decoration: strings.ToLower(cvaS(styles["textDecorationLine"])),
		width:      c.Box.Width,
		height:     c.Box.Height,
		states:     map[string]StyleMap{},
		borderCol:  "",
		borderW:    0,
	}
	if cl.decoration == "none" {
		cl.decoration = ""
	}
	cl.borderCol, cl.borderW = firstPaintedBorder(styles)
	if cl.borderCol == "" {
		col := cvaColor(styles["borderColor"])
		if col != "" && !borderColorUnpainted(styles) {
			cl.borderCol = col
			cl.borderW = 1
		}
	}
	for _, st := range c.States {
		if st.Styles != nil {
			cl.states[string(st.Name)] = st.Styles
		}
	}
	return cl
}

type cvaPools struct {
	button []*cvaCluster
	link   []*cvaCluster
	input  []*cvaCluster
	card   []*cvaCluster
	badge  []*cvaCluster
}

func poolOf(pools *cvaPools, kind string) *[]*cvaCluster {
	switch kind {
	case "button":
		return &pools.button
	case "link":
		return &pools.link
	case "input":
		return &pools.input
	case "card":
		return &pools.card
	case "badge":
		return &pools.badge
	default:
		return nil
	}
}

func addToPool(pools *cvaPools, kind string, cl *cvaCluster) {
	pool := poolOf(pools, kind)
	if pool == nil {
		return
	}
	key := appearanceKey(cl) + "||" + geometryKey(cl)
	for _, ex := range *pool {
		if appearanceKey(ex)+"||"+geometryKey(ex) == key {
			ex.usage++
			if len(cl.states) > len(ex.states) {
				ex.states = cl.states
				ex.styles = cl.styles
			}
			return
		}
	}
	*pool = append(*pool, cl)
}

func firstField(shorthand string, idx int) string {
	f := cvaFields(shorthand)
	if len(f) == 0 {
		return ""
	}
	if len(f) == 1 {
		return f[0]
	}
	if idx < len(f) {
		return f[idx]
	}
	return f[len(f)-1]
}

func buttonLikeLink(cl *cvaCluster) bool {
	if !(filled(cl) || bordered(cl)) {
		return false
	}
	px := ParseCssLength(firstField(cl.padding, 1))
	if !cvaIsFinite(px) || px <= 0 {
		return false
	}
	return cl.height == 0 || (cl.height >= 20 && cl.height <= 72)
}

func collectClusters(components []Component) *cvaPools {
	pools := &cvaPools{}
	allowed := map[string]bool{
		"button": true, "link": true, "input": true, "card": true, "badge": true,
	}
	for _, c := range components {
		kind := string(c.Kind)
		styles := DefaultStyles(c)
		if styles == nil {
			continue
		}
		if kind == "textarea" || kind == "select" {
			kind = "input"
		}
		if !allowed[kind] {
			continue
		}
		cl := clusterFromComponent(c, styles)
		if cl.width > 0 && cl.height > 0 {
			if (kind == "button" || kind == "badge") && (cl.height > 96 || cl.width > 640) {
				continue
			}
			if kind == "link" && cl.height > 200 {
				continue
			}
		}
		if kind == "input" && cl.height > 96 {
			cl.height = 0
		}
		if kind == "link" && buttonLikeLink(cl) {
			kind = "button"
		}
		addToPool(pools, kind, cl)
	}
	return pools
}

// ---------------------------------------------------------------------------
// Appearances and variant ranking
// ---------------------------------------------------------------------------

type cvaAppearance struct {
	key      string
	usage    int
	clusters []*cvaCluster
	rep      *cvaCluster
	cls      string // "filled" | "outline" | "ghost" | "link" | ""
	score    float64
}

func groupAppearances(pool []*cvaCluster, keyOf func(*cvaCluster) string) []*cvaAppearance {
	if keyOf == nil {
		keyOf = appearanceKey
	}
	byKey := map[string]*cvaAppearance{}
	var order []*cvaAppearance
	for _, cl := range pool {
		k := keyOf(cl)
		a := byKey[k]
		if a == nil {
			a = &cvaAppearance{key: k, usage: 0, clusters: nil, rep: cl, cls: "", score: 0}
			byKey[k] = a
			order = append(order, a)
		}
		a.usage += cl.usage
		a.clusters = append(a.clusters, cl)
		if len(cl.states) > len(a.rep.states) {
			a.rep = cl
		}
	}
	return order
}

func modeBy(clusters []*cvaCluster, key func(*cvaCluster) string) string {
	counts := map[string]int{}
	var order []string
	for _, c := range clusters {
		k := key(c)
		if _, ok := counts[k]; !ok {
			order = append(order, k)
		}
		counts[k] += c.usage
	}
	best := ""
	bestN := -1
	for _, k := range order {
		n := counts[k]
		if n > bestN {
			best = k
			bestN = n
		}
	}
	return best
}

func radiusOf(a *cvaAppearance) string {
	return modeBy(a.clusters, func(c *cvaCluster) string { return c.radius })
}

func blendOver(fg, bg string) string {
	f, fok := ParseHex(fg)
	b, bok := ParseHex(bg)
	if !fok || !bok {
		return bg
	}
	mix := func(x, y float64) float64 {
		return x*f.A + y*(1-f.A)
	}
	out, ok := RgbaToHex(mix(f.R, b.R), mix(f.G, b.G), mix(f.B, b.B), 1)
	if !ok {
		return bg
	}
	return out
}

func effectiveBg(ctx *cvaCtx, cl *cvaCluster) string {
	if filled(cl) {
		return blendOver(cl.bg, ctx.pageBg)
	}
	return ctx.pageBg
}

func isTextOnly(a *cvaAppearance) bool {
	return isZeroBox(modeBy(a.clusters, func(c *cvaCluster) string { return c.padding }))
}

// classify ranks solids by page separation, legibility, usage, opacity, and saturation.
func classify(ctx *cvaCtx, apps []*cvaAppearance) {
	for _, a := range apps {
		cl := a.rep
		if filled(cl) {
			a.cls = "filled"
			eff := effectiveBg(ctx, cl)
			sep := ContrastRatio(eff, ctx.pageBg)
			legib := 1.0
			if cl.fg != "" {
				legib = ContrastRatio(cl.fg, eff)
			}
			a.score =
				(math.Min(sep, 12)/12)*3 +
					math.Min(legib, 12)/12 +
					math.Log2(1+float64(a.usage))*0.6
			if IsOpaque(cl.bg) {
				a.score += 1.5
			}
			if Chroma(eff) > 40 {
				a.score += 0.5
			}
		} else if bordered(cl) {
			a.cls = "outline"
			a.score = float64(a.usage)
		} else if isTextOnly(a) {
			a.cls = "link"
			a.score = float64(a.usage)
		} else {
			a.cls = "ghost"
			a.score = float64(a.usage)
		}
	}
}

func rankBy(apps []*cvaAppearance, cls string) []*cvaAppearance {
	var out []*cvaAppearance
	for _, a := range apps {
		if a.cls == cls {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].score > out[j].score
	})
	return out
}

type namedAppearance struct {
	name string
	app  *cvaAppearance
}

func pickVariants(ctx *cvaCtx, apps []*cvaAppearance, badge bool) []namedAppearance {
	classify(ctx, apps)
	filledApps := rankBy(apps, "filled")
	outline := rankBy(apps, "outline")
	ghost := rankBy(apps, "ghost")
	link := rankBy(apps, "link")
	var out []namedAppearance
	add := func(name string, list []*cvaAppearance, idx int) {
		if idx < len(list) {
			out = append(out, namedAppearance{name: name, app: list[idx]})
		}
	}
	if badge {
		add("default", filledApps, 0)
		add("secondary", filledApps, 1)
		rest := append([]*cvaAppearance{}, outline...)
		rest = append(rest, ghost...)
		sort.SliceStable(rest, func(i, j int) bool {
			return rest[i].usage > rest[j].usage
		})
		add("outline", rest, 0)
		return out
	}
	add("primary", filledApps, 0)
	if len(filledApps) > 1 {
		add("secondary", filledApps, 1)
	} else if len(outline) > 0 {
		add("secondary", outline, 0)
		outline = outline[1:]
	}
	add("outline", outline, 0)
	add("ghost", ghost, 0)
	add("link", link, 0)
	return out
}

// ---------------------------------------------------------------------------
// Sizes
// ---------------------------------------------------------------------------

type sizeGroup struct {
	dim      float64
	height   float64
	usage    int
	padding  string
	fontSize string
	clusters []*cvaCluster
}

func clusterDim(cl *cvaCluster) float64 {
	if cl.height > 0 {
		return cl.height
	}
	pt := ParseCssLength(firstField(cl.padding, 0))
	if !cvaIsFinite(pt) {
		pt = 0
	}
	fs := ParseCssLength(cl.fontSize)
	if !cvaIsFinite(fs) {
		fs = 14
	}
	return pt*2 + fs*1.5
}

func groupSizes(pool []*cvaCluster) []*sizeGroup {
	var groups []*sizeGroup
	for _, cl := range pool {
		d := clusterDim(cl)
		var g *sizeGroup
		for _, ex := range groups {
			if math.Abs(ex.dim-d) <= 2 {
				g = ex
				break
			}
		}
		if g == nil {
			g = &sizeGroup{dim: d, height: cl.height, usage: 0, padding: "", fontSize: "", clusters: nil}
			groups = append(groups, g)
		}
		g.usage += cl.usage
		g.clusters = append(g.clusters, cl)
	}
	for _, g := range groups {
		g.padding = modeBy(g.clusters, func(c *cvaCluster) string { return c.padding })
		g.fontSize = modeBy(g.clusters, func(c *cvaCluster) string { return c.fontSize })
		g.height = 0
		best := -1
		for _, c := range g.clusters {
			if c.height > 0 && c.usage > best {
				g.height = c.height
				best = c.usage
			}
		}
	}
	sort.SliceStable(groups, func(i, j int) bool {
		return groups[i].usage > groups[j].usage
	})
	return groups
}

type sizeChoice struct {
	name string
	g    *sizeGroup
}

func pickSizes(groups []*sizeGroup) (def *sizeGroup, sizes []sizeChoice) {
	if len(groups) == 0 {
		return nil, nil
	}
	md := groups[0]
	var sm, lg *sizeGroup
	for _, g := range groups[1:] {
		if g.dim < md.dim-2 && sm == nil {
			sm = g
		} else if g.dim > md.dim+2 && lg == nil {
			lg = g
		}
	}
	if sm != nil {
		sizes = append(sizes, sizeChoice{name: "sm", g: sm})
	}
	sizes = append(sizes, sizeChoice{name: "md", g: md})
	if lg != nil {
		sizes = append(sizes, sizeChoice{name: "lg", g: lg})
	}
	if len(sizes) == 1 {
		return md, nil
	}
	return md, sizes
}

type sizeGeometry struct {
	height   float64
	padding  string
	fontSize string
}

func geometryClasses(ctx *cvaCtx, g sizeGeometry, withHeight bool) []string {
	var out []string
	if withHeight && g.height > 0 {
		out = append(out, spaceUtil("h", g.height))
	}
	out = append(out, paddingClasses(ctx, g.padding)...)
	fsz := fontSizeClass(ctx, g.fontSize)
	if fsz != "" {
		out = append(out, fsz)
	}
	return out
}

// ---------------------------------------------------------------------------
// State classes
// ---------------------------------------------------------------------------

type stateClassSet struct {
	hover        []string
	focus        []string
	focusVisible []string
	active       []string
	disabled     []string
}

func prefixAll(prefix string, classes []string) []string {
	out := make([]string, len(classes))
	for i, c := range classes {
		out[i] = prefix + c
	}
	return out
}

var outlineSteps = map[float64]bool{1: true, 2: true, 4: true, 8: true}

func diffClasses(ctx *cvaCtx, def, st StyleMap, cl *cvaCluster) []string {
	changed := func(k string) bool {
		return cvaS(st[k]) != cvaS(def[k]) && st[k] != ""
	}
	var out []string
	if changed("backgroundColor") {
		col := cvaColor(st["backgroundColor"])
		if col != "" {
			out = append(out, colorUtil(ctx, "bg", col))
		} else {
			out = append(out, "bg-transparent")
		}
	}
	if changed("color") {
		col := cvaColor(st["color"])
		if col != "" {
			out = append(out, colorUtil(ctx, "text", col))
		}
	}
	if bordered(cl) && changed("borderTopColor") {
		col := cvaColor(st["borderTopColor"])
		if col != "" {
			out = append(out, colorUtil(ctx, "border", col))
		}
	}
	if changed("boxShadow") {
		sh := shadowClass(ctx, st["boxShadow"])
		if sh == "" {
			out = append(out, "shadow-none")
		} else {
			out = append(out, sh)
		}
	}
	if changed("opacity") {
		o, err := strconv.ParseFloat(cvaS(st["opacity"]), 64)
		if err == nil && cvaIsFinite(o) {
			out = append(out, "opacity-"+cvaFmt(cvaJsRound(o*100)))
		}
	}
	if changed("textDecorationLine") {
		if strings.Contains(strings.ToLower(st["textDecorationLine"]), "underline") {
			out = append(out, "underline")
		} else {
			out = append(out, "no-underline")
		}
	}
	if changed("outlineColor") || changed("outlineWidth") || changed("outlineStyle") || changed("outlineOffset") {
		style := strings.ToLower(cvaS(st["outlineStyle"]))
		w := ParseCssLength(st["outlineWidth"])
		if style != "none" && style != "hidden" && cvaIsFinite(w) && w > 0 {
			if outlineSteps[w] {
				out = append(out, "outline-"+cvaFmt(w))
			} else {
				out = append(out, "outline-["+cvaFmt(w)+"px]")
			}
			off := ParseCssLength(st["outlineOffset"])
			if cvaIsFinite(off) && off != 0 {
				if outlineSteps[off] {
					out = append(out, "outline-offset-"+cvaFmt(off))
				} else {
					out = append(out, "outline-offset-["+cvaFmt(off)+"px]")
				}
			}
			col := cvaColor(st["outlineColor"])
			if col != "" {
				out = append(out, colorUtil(ctx, "outline", col))
			}
		}
	}
	return out
}

// stateClasses diffs measured states against default. With focusAsRing, a plain
// :focus state without a focus-visible capture is emitted as focus-visible:.
func stateClasses(ctx *cvaCtx, a *cvaAppearance, focusAsRing bool) stateClassSet {
	def := a.rep.styles
	diff := func(name string) []string {
		st, ok := a.rep.states[name]
		if !ok {
			return nil
		}
		return diffClasses(ctx, def, st, a.rep)
	}
	set := stateClassSet{
		hover:    prefixAll("hover:", diff("hover")),
		active:   prefixAll("active:", diff("active")),
		disabled: prefixAll("disabled:", diff("disabled")),
	}
	fv := diff("focus_visible")
	f := diff("focus")
	if focusAsRing {
		src := fv
		if len(src) == 0 {
			src = f
		}
		set.focusVisible = prefixAll("focus-visible:", src)
	} else {
		set.focusVisible = prefixAll("focus-visible:", fv)
		set.focus = prefixAll("focus:", f)
	}
	return set
}

func joinClasses(parts ...[]string) string {
	seen := map[string]bool{}
	var out []string
	for _, p := range parts {
		for _, c := range p {
			if c == "" || seen[c] {
				continue
			}
			seen[c] = true
			out = append(out, c)
		}
	}
	return strings.Join(out, " ")
}

func hoistFocusRing(sets []stateClassSet) (ring []string, hoisted bool) {
	var shared []string
	sharedSet := false
	for _, set := range sets {
		if len(set.focusVisible) == 0 {
			continue
		}
		if !sharedSet {
			shared = set.focusVisible
			sharedSet = true
			continue
		}
		if strings.Join(shared, " ") != strings.Join(set.focusVisible, " ") {
			return nil, false
		}
	}
	if !sharedSet {
		return nil, false
	}
	return shared, true
}

// ---------------------------------------------------------------------------
// Component specs
// ---------------------------------------------------------------------------

type variantSpec struct {
	name    string
	classes string
}

type componentSpec struct {
	name        string
	tag         string
	propsType   string
	elementType string
	base        string
	variants    []variantSpec
	sizes       []variantSpec
	defaultVar  string
	defaultSize string
	compound    []string
	selfClosing bool
}

func newSpec(name, tag, propsType, elementType string, selfClosing bool) *componentSpec {
	return &componentSpec{
		name:        name,
		tag:         tag,
		propsType:   propsType,
		elementType: elementType,
		selfClosing: selfClosing,
	}
}

func appearanceClasses(ctx *cvaCtx, a *cvaAppearance, sets stateClassSet, hoistFocus bool, extra []string) []string {
	cl := a.rep
	var out []string
	r := radiusClass(ctx, radiusOf(a))
	if r != "" {
		out = append(out, r)
	}
	if filled(cl) {
		out = append(out, colorUtil(ctx, "bg", cl.bg))
	} else {
		out = append(out, "bg-transparent")
	}
	if cl.fg != "" {
		out = append(out, colorUtil(ctx, "text", cl.fg))
	}
	if bordered(cl) {
		out = append(out, borderWidthClass(cl.borderW), colorUtil(ctx, "border", cl.borderCol))
	}
	sh := shadowClass(ctx, cl.shadow)
	if sh != "" {
		out = append(out, sh)
	}
	if strings.Contains(cl.decoration, "underline") {
		out = append(out, "underline")
	}
	out = append(out, extra...)
	out = append(out, sets.hover...)
	if !hoistFocus {
		out = append(out, sets.focusVisible...)
	}
	out = append(out, sets.focus...)
	out = append(out, sets.active...)
	out = append(out, sets.disabled...)
	return out
}

func buildButton(ctx *cvaCtx, pools *cvaPools) *componentSpec {
	spec := newSpec(
		"Button",
		"button",
		"React.ButtonHTMLAttributes<HTMLButtonElement>",
		"HTMLButtonElement",
		false,
	)
	apps := groupAppearances(pools.button, nil)
	named := pickVariants(ctx, apps, false)
	base := []string{
		"inline-flex",
		"shrink-0",
		"items-center",
		"justify-center",
		"gap-2",
		"whitespace-nowrap",
		"select-none",
		"transition-colors",
		"disabled:pointer-events-none",
	}
	if len(named) == 0 {
		spec.variants = []variantSpec{
			{name: "primary", classes: "bg-neutral-900 text-white hover:bg-neutral-800 disabled:opacity-50"},
			{name: "secondary", classes: "bg-neutral-100 text-neutral-900 hover:bg-neutral-200 disabled:opacity-50"},
			{name: "ghost", classes: "bg-transparent text-neutral-900 hover:bg-neutral-100 disabled:opacity-50"},
			{name: "link", classes: "bg-transparent text-neutral-900 hover:underline disabled:opacity-50"},
		}
		spec.defaultVar = "primary"
		spec.base = joinClasses(base, []string{
			"rounded-md",
			"px-4",
			"py-2",
			"text-sm",
			"font-medium",
			"focus-visible:outline-2",
			"focus-visible:outline-offset-2",
		})
		return spec
	}

	sets := make([]stateClassSet, len(named))
	for i, n := range named {
		sets[i] = stateClasses(ctx, n.app, true)
	}
	ring, hoisted := hoistFocusRing(sets)

	var pool []*cvaCluster
	var all []*cvaCluster
	for _, n := range named {
		all = append(all, n.app.clusters...)
		if n.name == "link" {
			continue
		}
		for _, cl := range n.app.clusters {
			if cl.width > 0 && cl.height > 0 && cl.width <= cl.height*1.25 && isZeroBox(cl.padding) {
				continue // icon-only squares do not define a size
			}
			pool = append(pool, cl)
		}
	}
	if len(pool) == 0 {
		pool = all
	}
	def, sizes := pickSizes(groupSizes(pool))

	weight := fontWeightClass(modeBy(all, func(c *cvaCluster) string { return c.fontWeight }))
	if weight != "" {
		base = append(base, weight)
	}
	if hoisted {
		base = append(base, ring...)
	}
	if def != nil && len(sizes) == 0 {
		base = append(base, geometryClasses(ctx, sizeGeometry{height: def.height, padding: def.padding, fontSize: def.fontSize}, true)...)
	}
	spec.base = joinClasses(base)

	for i, n := range named {
		set := sets[i]
		var extra []string
		if len(set.disabled) == 0 {
			extra = append(extra, "disabled:opacity-50")
		}
		classes := appearanceClasses(ctx, n.app, set, hoisted, extra)
		if n.name == "link" {
			classes = append(classes, "underline-offset-4")
			hasUnderline := false
			for _, c := range set.hover {
				if strings.HasSuffix(c, "underline") {
					hasUnderline = true
					break
				}
			}
			if !hasUnderline && !strings.Contains(n.app.rep.decoration, "underline") {
				classes = append(classes, "hover:underline")
			}
		}
		spec.variants = append(spec.variants, variantSpec{name: n.name, classes: joinClasses(classes)})
	}
	spec.defaultVar = named[0].name
	for _, sz := range sizes {
		spec.sizes = append(spec.sizes, variantSpec{
			name:    sz.name,
			classes: joinClasses(geometryClasses(ctx, sizeGeometry{height: sz.g.height, padding: sz.g.padding, fontSize: sz.g.fontSize}, true)),
		})
		if sz.g == def {
			spec.defaultSize = sz.name
		}
	}
	for _, n := range named {
		if n.name == "link" && len(sizes) > 0 {
			spec.compound = append(spec.compound, `{ variant: "link", class: "h-auto p-0" }`)
		}
	}
	return spec
}

func buildBadge(ctx *cvaCtx, pools *cvaPools) *componentSpec {
	spec := newSpec("Badge", "span", "React.HTMLAttributes<HTMLSpanElement>", "HTMLSpanElement", false)
	named := pickVariants(ctx, groupAppearances(pools.badge, nil), true)
	base := []string{"inline-flex", "items-center", "whitespace-nowrap", "transition-colors"}
	if len(named) == 0 {
		spec.variants = []variantSpec{
			{name: "default", classes: "bg-neutral-900 text-white"},
			{name: "secondary", classes: "bg-neutral-100 text-neutral-900"},
			{name: "outline", classes: "border border-neutral-300 text-neutral-900"},
		}
		spec.defaultVar = "default"
		spec.base = joinClasses(base, []string{"rounded-full", "px-2.5", "py-0.5", "text-xs", "font-medium"})
		return spec
	}
	var all []*cvaCluster
	sets := make([]stateClassSet, 0, len(named))
	for _, n := range named {
		all = append(all, n.app.clusters...)
		sets = append(sets, stateClasses(ctx, n.app, true))
	}
	ring, hoisted := hoistFocusRing(sets)
	weight := fontWeightClass(modeBy(all, func(c *cvaCluster) string { return c.fontWeight }))
	if weight != "" {
		base = append(base, weight)
	}
	if hoisted {
		base = append(base, ring...)
	}
	if len(groupSizes(all)) > 0 {
		base = append(base, geometryClasses(ctx, sizeGeometry{
			height:   0,
			padding:  modeBy(all, func(c *cvaCluster) string { return c.padding }),
			fontSize: modeBy(all, func(c *cvaCluster) string { return c.fontSize }),
		}, false)...)
	}
	spec.base = joinClasses(base)
	for i, n := range named {
		spec.variants = append(spec.variants, variantSpec{
			name:    n.name,
			classes: joinClasses(appearanceClasses(ctx, n.app, sets[i], hoisted, nil)),
		})
	}
	spec.defaultVar = named[0].name
	return spec
}

func buildInput(ctx *cvaCtx, pools *cvaPools) *componentSpec {
	spec := newSpec(
		"Input",
		"input",
		"React.InputHTMLAttributes<HTMLInputElement>",
		"HTMLInputElement",
		true,
	)
	base := []string{
		"flex",
		"w-full",
		"min-w-0",
		"transition-colors",
		"outline-none",
		"file:border-0",
		"file:bg-transparent",
		"disabled:cursor-not-allowed",
	}
	apps := groupAppearances(pools.input, nil)
	if len(apps) == 0 {
		spec.variants = []variantSpec{
			{
				name:    "default",
				classes: "border border-neutral-300 bg-white text-neutral-900 placeholder:text-neutral-500 focus:border-neutral-900 disabled:opacity-50",
			},
		}
		spec.defaultVar = "default"
		spec.base = joinClasses(base, []string{"rounded-md", "px-3", "py-2", "text-sm"})
		return spec
	}
	sort.SliceStable(apps, func(i, j int) bool {
		return apps[i].usage > apps[j].usage
	})
	top := apps[0]
	set := stateClasses(ctx, top, false)
	def, sizes := pickSizes(groupSizes(top.clusters))
	if len(sizes) == 0 && def != nil {
		base = append(base, geometryClasses(ctx, sizeGeometry{height: def.height, padding: def.padding, fontSize: def.fontSize}, true)...)
	}
	weight := fontWeightClass(modeBy(top.clusters, func(c *cvaCluster) string { return c.fontWeight }))
	if weight != "" {
		base = append(base, weight)
	}
	spec.base = joinClasses(base)
	var extra []string
	if len(set.disabled) == 0 {
		extra = append(extra, "disabled:opacity-50")
	}
	spec.variants = []variantSpec{
		{name: "default", classes: joinClasses(appearanceClasses(ctx, top, set, false, extra))},
	}
	spec.defaultVar = "default"
	for _, sz := range sizes {
		spec.sizes = append(spec.sizes, variantSpec{
			name:    sz.name,
			classes: joinClasses(geometryClasses(ctx, sizeGeometry{height: sz.g.height, padding: sz.g.padding, fontSize: sz.g.fontSize}, true)),
		})
		if sz.g == def {
			spec.defaultSize = sz.name
		}
	}
	return spec
}

func buildCard(ctx *cvaCtx, pools *cvaPools) *componentSpec {
	spec := newSpec("Card", "div", "React.HTMLAttributes<HTMLDivElement>", "HTMLDivElement", false)
	apps := groupAppearances(pools.card, nil)
	if len(apps) == 0 {
		spec.variants = []variantSpec{
			{name: "default", classes: "border border-neutral-200 bg-white text-neutral-900"},
			{name: "elevated", classes: "bg-white text-neutral-900 shadow-md"},
			{name: "outline", classes: "border border-neutral-300 bg-transparent text-neutral-900"},
		}
		spec.defaultVar = "default"
		spec.base = "rounded-lg p-4"
		return spec
	}
	sort.SliceStable(apps, func(i, j int) bool {
		return apps[i].usage > apps[j].usage
	})
	def := apps[0]
	chosen := []namedAppearance{{name: "default", app: def}}
	var elevated, outline *cvaAppearance
	for _, a := range apps[1:] {
		if elevated == nil && visibleShadow(a.rep.shadow) {
			elevated = a
		} else if outline == nil && bordered(a.rep) && !filled(a.rep) && !visibleShadow(a.rep.shadow) {
			outline = a
		}
	}
	if elevated != nil {
		chosen = append(chosen, namedAppearance{name: "elevated", app: elevated})
	}
	if outline != nil {
		chosen = append(chosen, namedAppearance{name: "outline", app: outline})
	}
	sets := make([]stateClassSet, len(chosen))
	for i, n := range chosen {
		sets[i] = stateClasses(ctx, n.app, true)
	}
	ring, hoisted := hoistFocusRing(sets)
	base := []string{"transition-colors"}
	base = append(base, paddingClasses(ctx, modeBy(def.clusters, func(c *cvaCluster) string { return c.padding }))...)
	if hoisted {
		base = append(base, ring...)
	}
	spec.base = joinClasses(base)
	for i, n := range chosen {
		spec.variants = append(spec.variants, variantSpec{
			name:    n.name,
			classes: joinClasses(appearanceClasses(ctx, n.app, sets[i], hoisted, nil)),
		})
	}
	spec.defaultVar = "default"
	return spec
}

func linkColor(ctx *cvaCtx, a *cvaAppearance) string {
	if a.rep.fg != "" && IsOpaque(a.rep.fg) {
		return a.rep.fg
	}
	if a.rep.fg != "" {
		return blendOver(a.rep.fg, ctx.pageBg)
	}
	return ctx.pageBg
}

func buildLink(ctx *cvaCtx, pools *cvaPools) *componentSpec {
	spec := newSpec(
		"Link",
		"a",
		"React.AnchorHTMLAttributes<HTMLAnchorElement>",
		"HTMLAnchorElement",
		false,
	)
	base := []string{"transition-colors", "underline-offset-4"}
	apps := groupAppearances(pools.link, func(c *cvaCluster) string {
		return c.fg + "|" + c.decoration
	})
	if len(apps) == 0 {
		spec.variants = []variantSpec{
			{name: "default", classes: "text-neutral-900 hover:underline"},
			{name: "muted", classes: "text-neutral-500 hover:text-neutral-900"},
		}
		spec.defaultVar = "default"
		spec.base = joinClasses(base)
		return spec
	}
	sort.SliceStable(apps, func(i, j int) bool {
		return apps[i].usage > apps[j].usage
	})
	def := apps[0]
	defC := ContrastRatio(linkColor(ctx, def), ctx.pageBg)
	chosen := []namedAppearance{{name: "default", app: def}}
	var strong, muted, underline *cvaAppearance
	for _, a := range apps[1:] {
		c := ContrastRatio(linkColor(ctx, a), ctx.pageBg)
		if strong == nil && c > defC+1 {
			strong = a
		} else if muted == nil && c < defC-1 {
			muted = a
		} else if underline == nil &&
			strings.Contains(a.rep.decoration, "underline") &&
			!strings.Contains(def.rep.decoration, "underline") {
			underline = a
		}
	}
	if strong != nil {
		chosen = append(chosen, namedAppearance{name: "strong", app: strong})
	}
	if muted != nil {
		chosen = append(chosen, namedAppearance{name: "muted", app: muted})
	}
	if underline != nil {
		chosen = append(chosen, namedAppearance{name: "underline", app: underline})
	}
	sets := make([]stateClassSet, len(chosen))
	for i, n := range chosen {
		sets[i] = stateClasses(ctx, n.app, true)
	}
	ring, hoisted := hoistFocusRing(sets)
	if hoisted {
		base = append(base, ring...)
	}
	spec.base = joinClasses(base)
	for i, n := range chosen {
		set := sets[i]
		var classes []string
		if n.app.rep.fg != "" {
			classes = append(classes, colorUtil(ctx, "text", n.app.rep.fg))
		}
		if strings.Contains(n.app.rep.decoration, "underline") {
			classes = append(classes, "underline")
		}
		classes = append(classes, set.hover...)
		if !hoisted {
			classes = append(classes, set.focusVisible...)
		}
		classes = append(classes, set.active...)
		classes = append(classes, set.disabled...)
		spec.variants = append(spec.variants, variantSpec{name: n.name, classes: joinClasses(classes)})
	}
	spec.defaultVar = "default"
	return spec
}

// ---------------------------------------------------------------------------
// Rendering
// ---------------------------------------------------------------------------

func lowerFirst(v string) string {
	if v == "" {
		return v
	}
	return strings.ToLower(v[:1]) + v[1:]
}

func quote(v string) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func jsKey(name string) string {
	if name != "" && !strings.ContainsAny(name, "-. ") {
		return name
	}
	return quote(name)
}

func renderVariantMap(lines *[]string, key string, items []variantSpec) {
	*lines = append(*lines, "    "+key+": {")
	for _, v := range items {
		*lines = append(*lines, "      "+jsKey(v.name)+": "+quote(v.classes)+",")
	}
	*lines = append(*lines, "    },")
}

func renderComponent(spec *componentSpec, header string) string {
	varName := lowerFirst(spec.name) + "Variants"
	lines := []string{
		"/* " + header + " */",
		`import { cva, type VariantProps } from "class-variance-authority";`,
		`import * as React from "react";`,
		`import { cn } from "./cn";`,
		"",
		"export const " + varName + " = cva(" + quote(spec.base) + ", {",
		"  variants: {",
	}
	renderVariantMap(&lines, "variant", spec.variants)
	if len(spec.sizes) > 0 {
		renderVariantMap(&lines, "size", spec.sizes)
	}
	lines = append(lines, "  },")
	if len(spec.compound) > 0 {
		lines = append(lines, "  compoundVariants: [")
		for _, c := range spec.compound {
			lines = append(lines, "    "+c+",")
		}
		lines = append(lines, "  ],")
	}
	lines = append(lines, "  defaultVariants: {")
	lines = append(lines, "    variant: "+quote(spec.defaultVar)+",")
	if len(spec.sizes) > 0 {
		lines = append(lines, "    size: "+quote(spec.defaultSize)+",")
	}
	lines = append(lines, "  },", "});", "")

	propsType := spec.propsType
	if spec.selfClosing && len(spec.sizes) > 0 {
		propsType = `Omit<` + spec.propsType + `, "size">`
	}
	lines = append(lines,
		"export interface "+spec.name+"Props",
		"  extends "+propsType+",",
		"    VariantProps<typeof "+varName+"> {}",
		"",
	)
	destructure := "className, variant"
	args := "variant"
	if len(spec.sizes) > 0 {
		destructure += ", size"
		args += ", size"
	}
	lines = append(lines,
		"export const "+spec.name+" = React.forwardRef<"+spec.elementType+", "+spec.name+"Props>(",
		"  ({ "+destructure+", ...props }, ref) => (",
		"    <"+spec.tag,
		"      ref={ref}",
		"      className={cn("+varName+"({ "+args+" }), className)}",
		"      {...props}",
		"    />",
		"  ),",
		");",
		spec.name+".displayName = "+quote(spec.name)+";",
	)
	return strings.Join(lines, "\n") + "\n"
}

const cnSource = `import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}
`

func genComment(slug, kind string) string {
	site := strings.TrimSpace(slug)
	if site != "" {
		return "Generated by skrub-exporters from " + site + " — " + kind
	}
	return "Generated by skrub-exporters — " + kind
}

func renderIndex(specs []*componentSpec, header string) string {
	lines := []string{"/* " + header + " */", `export { cn } from "./cn";`}
	for _, sp := range specs {
		lines = append(lines, `export * from "./`+sp.name+`";`)
	}
	return strings.Join(lines, "\n") + "\n"
}

func exportCvaReact(input ExportInput) ([]ExportFile, error) {
	components := input.Components
	named := BuildNamedTokens(input.Tokens, components)
	ctx := newCvaCtx(named)
	pools := collectClusters(components)
	header := genComment(input.Slug, "cva + Tailwind components")

	specs := []*componentSpec{
		buildBadge(ctx, pools),
		buildButton(ctx, pools),
		buildCard(ctx, pools),
		buildInput(ctx, pools),
		buildLink(ctx, pools),
	}

	files := []ExportFile{
		{Path: "components/index.ts", Language: "typescript", Content: renderIndex(specs, header)},
		{Path: "components/cn.ts", Language: "typescript", Content: "/* " + header + " */\n" + cnSource},
	}
	for _, sp := range specs {
		files = append(files, ExportFile{
			Path:     "components/" + sp.name + ".tsx",
			Language: "tsx",
			Content:  renderComponent(sp, header),
		})
	}
	files = append(files, ExportFile{
		Path:     "package.snippet.json",
		Language: "json",
		Content: "{\n  \"dependencies\": {\n    \"class-variance-authority\": \"^0.7.1\",\n    \"clsx\": \"^2.1.1\",\n    \"react\": \"^19.0.0\",\n    \"tailwind-merge\": \"^3.0.0\"\n  },\n" +
			"  \"note\": \"Components reference the exported Tailwind v4 theme (theme.css); import it alongside tailwindcss.\"\n}\n",
	})
	return files, nil
}
