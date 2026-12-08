package skrubexport

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// HexColor is an RGBA color parsed from #rrggbb / #rrggbbaa (channels 0–255, A 0–1).
type HexColor struct {
	R float64
	G float64
	B float64
	A float64
}

func channelHex(n float64) string {
	v := int(jsRound(clamp(n, 0, 255)))
	h := strconv.FormatInt(int64(v), 16)
	if len(h) == 1 {
		return "0" + h
	}
	return h
}

// RgbaToHex canonicalizes RGBA channels to #rrggbb / #rrggbbaa.
// Returns ok=false when any channel is NaN or alpha <= 0.
func RgbaToHex(r, g, b, a float64) (string, bool) {
	if math.IsNaN(r) || math.IsNaN(g) || math.IsNaN(b) || math.IsNaN(a) || a <= 0 {
		return "", false
	}
	rh := channelHex(r)
	gh := channelHex(g)
	bh := channelHex(b)
	if a >= 0.999 {
		return "#" + rh + gh + bh, true
	}
	aa := channelHex(jsRound(clamp(a, 0, 1) * 255))
	return "#" + rh + gh + bh + aa, true
}

func parseAlpha(s string) float64 {
	if strings.HasSuffix(s, "%") {
		n, _ := strconv.ParseFloat(s[:len(s)-1], 64)
		return n / 100
	}
	n, _ := strconv.ParseFloat(s, 64)
	return n
}

func linearToSRGB(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

func oklabToSRGB(L, a, b float64) (float64, float64, float64) {
	l_ := L + 0.3963377774*a + 0.2158037573*b
	m_ := L - 0.1055613458*a - 0.0638541728*b
	s_ := L - 0.0894841775*a - 1.291485548*b
	l := l_ * l_ * l_
	m := m_ * m_ * m_
	s := s_ * s_ * s_
	lr := 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	lg := -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	lb := -0.0041960863*l - 0.7034186147*m + 1.707614701*s
	return linearToSRGB(lr), linearToSRGB(lg), linearToSRGB(lb)
}

func labPivot(t float64) float64 {
	d := 6.0 / 29.0
	if t > d {
		return t * t * t
	}
	return 3 * d * d * (t - 4.0/29.0)
}

func labToSRGB(L, a, b float64) (float64, float64, float64) {
	fy := (L + 16) / 116
	fx := a/500 + fy
	fz := fy - b/200
	x := labPivot(fx) * 0.95047
	y := labPivot(fy) * 1.0
	z := labPivot(fz) * 1.08883
	rl := 3.2404542*x - 1.5371385*y - 0.4985314*z
	gl := -0.969266*x + 1.8760108*y + 0.041556*z
	blin := 0.0556434*x - 0.2040259*y + 1.0572252*z
	return linearToSRGB(rl), linearToSRGB(gl), linearToSRGB(blin)
}

var (
	hexColorRe = regexp.MustCompile(`(?i)^#([0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$`)
	rgbCommaRe = regexp.MustCompile(`(?i)^rgba?\(\s*([.\d]+)\s*,\s*([.\d]+)\s*,\s*([.\d]+)(?:\s*,\s*([.\d]+))?\s*\)$`)
	rgbSpaceRe = regexp.MustCompile(`(?i)^rgba?\(\s*([.\d]+)\s+([.\d]+)\s+([.\d]+)(?:\s*/\s*([.\d%]+))?\s*\)$`)
	oklabRe    = regexp.MustCompile(`(?i)^oklab\(\s*([-\d.]+)\s+([-\d.]+)\s+([-\d.]+)(?:\s*/\s*([.\d%]+))?\s*\)$`)
	labRe      = regexp.MustCompile(`(?i)^lab\(\s*([-\d.]+)\s+([-\d.]+)\s+([-\d.]+)(?:\s*/\s*([.\d%]+))?\s*\)$`)
	transparentRe = regexp.MustCompile(`(?i)^transparent$`)
	noneRe        = regexp.MustCompile(`(?i)^none$`)
)

// CanonicalizeColorDetailed canonicalizes a color to #hex / #rrggbbaa.
// ok is false when the value cannot be canonicalized.
func CanonicalizeColorDetailed(value string) (canon string, originalNote string, ok bool) {
	v := strings.TrimSpace(value)
	if v == "" || transparentRe.MatchString(v) || noneRe.MatchString(v) {
		return "", "", false
	}

	if m := hexColorRe.FindStringSubmatch(v); m != nil {
		h := strings.ToLower(m[1])
		if len(h) == 3 || len(h) == 4 {
			var b strings.Builder
			for i := 0; i < len(h); i++ {
				b.WriteByte(h[i])
				b.WriteByte(h[i])
			}
			h = b.String()
		}
		return "#" + h, "", true
	}

	if m := rgbCommaRe.FindStringSubmatch(v); m != nil {
		r, _ := strconv.ParseFloat(m[1], 64)
		g, _ := strconv.ParseFloat(m[2], 64)
		b, _ := strconv.ParseFloat(m[3], 64)
		a := 1.0
		if m[4] != "" {
			a, _ = strconv.ParseFloat(m[4], 64)
		}
		hex, ok := RgbaToHex(r, g, b, a)
		return hex, "", ok
	}

	if m := rgbSpaceRe.FindStringSubmatch(v); m != nil {
		r, _ := strconv.ParseFloat(m[1], 64)
		g, _ := strconv.ParseFloat(m[2], 64)
		b, _ := strconv.ParseFloat(m[3], 64)
		a := 1.0
		if m[4] != "" {
			a = parseAlpha(m[4])
		}
		hex, ok := RgbaToHex(r, g, b, a)
		return hex, "", ok
	}

	if m := oklabRe.FindStringSubmatch(v); m != nil {
		alpha := 1.0
		if m[4] != "" {
			alpha = parseAlpha(m[4])
		}
		L, _ := strconv.ParseFloat(m[1], 64)
		a, _ := strconv.ParseFloat(m[2], 64)
		b, _ := strconv.ParseFloat(m[3], 64)
		r, g, bl := oklabToSRGB(L, a, b)
		hexOut, ok := RgbaToHex(r*255, g*255, bl*255, alpha)
		if !ok {
			return "", "", false
		}
		return hexOut, v, true
	}

	if m := labRe.FindStringSubmatch(v); m != nil {
		alpha := 1.0
		if m[4] != "" {
			alpha = parseAlpha(m[4])
		}
		L, _ := strconv.ParseFloat(m[1], 64)
		a, _ := strconv.ParseFloat(m[2], 64)
		b, _ := strconv.ParseFloat(m[3], 64)
		r, g, bl := labToSRGB(L, a, b)
		hexOut, ok := RgbaToHex(r*255, g*255, bl*255, alpha)
		if !ok {
			return "", "", false
		}
		return hexOut, v, true
	}

	return "", "", false
}

// CanonicalizeColor returns the canonical #hex form of a CSS color value.
func CanonicalizeColor(value string) (string, bool) {
	c, _, ok := CanonicalizeColorDetailed(value)
	return c, ok
}

// ParseHex parses #rrggbb / #rrggbbaa into an HexColor.
func ParseHex(value string) (HexColor, bool) {
	v := strings.ToLower(strings.TrimPrefix(value, "#"))
	if len(v) != 6 && len(v) != 8 {
		return HexColor{}, false
	}
	r64, err1 := strconv.ParseInt(v[0:2], 16, 0)
	g64, err2 := strconv.ParseInt(v[2:4], 16, 0)
	b64, err3 := strconv.ParseInt(v[4:6], 16, 0)
	if err1 != nil || err2 != nil || err3 != nil {
		return HexColor{}, false
	}
	a := 1.0
	if len(v) == 8 {
		a64, err4 := strconv.ParseInt(v[6:8], 16, 0)
		if err4 != nil {
			return HexColor{}, false
		}
		a = float64(a64) / 255
	}
	r, g, b := float64(r64), float64(g64), float64(b64)
	if math.IsNaN(r) || math.IsNaN(g) || math.IsNaN(b) || math.IsNaN(a) {
		return HexColor{}, false
	}
	return HexColor{R: r, G: g, B: b, A: a}, true
}

// IsOpaque reports whether a hex color is fully opaque (alpha >= 0.999).
func IsOpaque(value string) bool {
	p, ok := ParseHex(value)
	return ok && p.A >= 0.999
}

// Chroma returns max(R,G,B) - min(R,G,B) for a hex color.
func Chroma(value string) float64 {
	p, ok := ParseHex(value)
	if !ok {
		return 0
	}
	return math.Max(p.R, math.Max(p.G, p.B)) - math.Min(p.R, math.Min(p.G, p.B))
}

// RelativeLuminance computes WCAG relative luminance for a hex color.
func RelativeLuminance(hex string) float64 {
	p, ok := ParseHex(hex)
	if !ok {
		return 0
	}
	lin := func(c float64) float64 {
		x := c / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(p.R) + 0.7152*lin(p.G) + 0.0722*lin(p.B)
}

// ContrastRatio returns the WCAG contrast ratio between two hex colors.
func ContrastRatio(a, b string) float64 {
	l1 := RelativeLuminance(a)
	l2 := RelativeLuminance(b)
	lighter := math.Max(l1, l2)
	darker := math.Min(l1, l2)
	return (lighter + 0.05) / (darker + 0.05)
}

func isNeutral(hex string) bool {
	return Chroma(hex) < 28
}

func luminanceDelta(a, b string) float64 {
	return math.Abs(RelativeLuminance(a) - RelativeLuminance(b))
}

func isNearBackground(hex, bg string) bool {
	if !IsOpaque(hex) || !isNeutral(hex) {
		return false
	}
	return luminanceDelta(hex, bg) < 0.12
}

func isElevatedSurface(hex, bg string, darkSite bool) bool {
	if hex == bg || !isNearBackground(hex, bg) {
		return false
	}
	cL := RelativeLuminance(hex)
	bgL := RelativeLuminance(bg)
	if darkSite {
		return cL > bgL+0.0008
	}
	return cL < bgL-0.0008 || luminanceDelta(hex, bg) >= 0.002
}

func hueFamily(hex string) string {
	p, ok := ParseHex(hex)
	if !ok {
		return "stone"
	}
	rf := p.R / 255
	gf := p.G / 255
	bf := p.B / 255
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	if max == min {
		return "zinc"
	}
	d := max - min
	var h float64
	switch max {
	case rf:
		h = (gf-bf)/d + mapBool(gf < bf, 6, 0)
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	if h < 15 || h >= 345 {
		return "red"
	}
	if h < 33 {
		return "orange"
	}
	if h < 45 {
		return "amber"
	}
	if h < 62 {
		return "yellow"
	}
	if h < 90 {
		return "lime"
	}
	if h < 150 {
		return "green"
	}
	if h < 175 {
		return "teal"
	}
	if h < 200 {
		return "cyan"
	}
	if h < 255 {
		return "blue"
	}
	if h < 290 {
		return "violet"
	}
	if h < 330 {
		return "pink"
	}
	return "red"
}

func mapBool(cond bool, t, f float64) float64 {
	if cond {
		return t
	}
	return f
}

const (
	minAlpha           = 0.08
	minFaintAlphaCount = 5
)

func isNegligibleAlpha(hex string, count int) bool {
	p, ok := ParseHex(hex)
	if !ok {
		return false
	}
	return p.A < minAlpha && count < minFaintAlphaCount
}

func alphaTonePct(hex string) (tone string, pct int, ok bool) {
	p, pok := ParseHex(hex)
	if !pok {
		return "", 0, false
	}
	pctF := jsRound(p.A * 100)
	if pctF < 1 {
		pctF = 1
	}
	pct = int(pctF)
	max := math.Max(p.R, math.Max(p.G, p.B))
	min := math.Min(p.R, math.Min(p.G, p.B))
	l := (max + min) / 2 / 255
	if max-min < 18 {
		if l > 0.85 {
			return "white", pct, true
		}
		if l < 0.15 {
			return "black", pct, true
		}
		return "zinc", pct, true
	}
	return hueFamily(hex), pct, true
}

func huePaletteName(hex string) string {
	p, ok := ParseHex(hex)
	if !ok {
		return "swatch"
	}
	rf := p.R / 255
	gf := p.G / 255
	bf := p.B / 255
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	l := (max + min) / 2
	hueName := hueFamily(hex)
	if max == min || Chroma(hex) < 18 {
		hueName = "zinc"
	}

	shade := 500
	switch {
	case l >= 0.93:
		shade = 50
	case l >= 0.85:
		shade = 100
	case l >= 0.75:
		shade = 200
	case l >= 0.65:
		shade = 300
	case l >= 0.55:
		shade = 400
	case l >= 0.45:
		shade = 500
	case l >= 0.35:
		shade = 600
	case l >= 0.25:
		shade = 700
	case l >= 0.15:
		shade = 800
	case l >= 0.08:
		shade = 900
	default:
		shade = 950
	}
	return hueName + "-" + strconv.Itoa(shade)
}

func ctaFillContrasts(fill, bg string) bool {
	if !IsOpaque(fill) {
		return false
	}
	if Chroma(fill) > 40 {
		return true
	}
	return ContrastRatio(fill, bg) >= 1.8
}

var tailwindShades = []int{50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950}

func splitHueShade(name string) (hue string, shade int, ok bool) {
	i := strings.LastIndex(name, "-")
	if i <= 0 {
		return "", 0, false
	}
	shade64, err := strconv.ParseFloat(name[i+1:], 64)
	if err != nil || math.IsInf(shade64, 0) || math.IsNaN(shade64) {
		return "", 0, false
	}
	return name[:i], int(shade64), true
}

func uniqueTokenName(base string, usedNames map[string]bool) string {
	if !usedNames[base] {
		return base
	}
	if hue, shade, ok := splitHueShade(base); ok {
		at := -1
		for i, s := range tailwindShades {
			if s == shade {
				at = i
				break
			}
		}
		if at >= 0 {
			for dist := 1; dist < len(tailwindShades); dist++ {
				for _, idx := range []int{at + dist, at - dist} {
					if idx < 0 || idx >= len(tailwindShades) {
						continue
					}
					cand := hue + "-" + strconv.Itoa(tailwindShades[idx])
					if !usedNames[cand] {
						return cand
					}
				}
			}
		}
	}
	n := 2
	for {
		cand := base + "-" + strconv.Itoa(n)
		n++
		if !usedNames[cand] {
			return cand
		}
	}
}
