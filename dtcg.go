package skrubexport

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/Salman-js/skrub-export/internal/jsonorder"
)

func init() {
	registerFunc(FormatDTCG, exportDTCG)
}

// DtcgShadow is a parsed CSS box-shadow layer in DTCG shape.
type DtcgShadow struct {
	Color   string `json:"color"`
	OffsetX string `json:"offsetX"`
	OffsetY string `json:"offsetY"`
	Blur    string `json:"blur"`
	Spread  string `json:"spread"`
	Inset   bool   `json:"inset"`
}

func splitTopLevel(value string, sep byte) []string {
	var out []string
	depth := 0
	var cur strings.Builder
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch == '(' {
			depth++
		} else if ch == ')' {
			if depth > 0 {
				depth--
			}
		}
		isSep := depth == 0 && ((sep == ' ' && (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r')) || (sep != ' ' && ch == sep))
		if isSep {
			if t := strings.TrimSpace(cur.String()); t != "" {
				out = append(out, t)
			}
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	if t := strings.TrimSpace(cur.String()); t != "" {
		out = append(out, t)
	}
	return out
}

var lengthTokenRe = regexp.MustCompile(`(?i)^-?(?:\d+\.?\d*|\.\d+)(?:px|rem|em)?$`)
var zeroLengthRe = regexp.MustCompile(`^-?0*\.?0*$`)

func shadowDimension(raw string) string {
	v := strings.TrimSpace(raw)
	if zeroLengthRe.MatchString(v) {
		return "0px"
	}
	return v
}

// ParseCssShadow best-effort parses a CSS box-shadow into DTCG shadow objects.
// Returns ok=false when any layer cannot be understood.
func ParseCssShadow(value string) ([]DtcgShadow, bool) {
	layers := splitTopLevel(strings.TrimSpace(value), ',')
	if len(layers) == 0 {
		return nil, false
	}
	out := make([]DtcgShadow, 0, len(layers))
	for _, layer := range layers {
		inset := false
		color := ""
		var lengths []string
		for _, tok := range splitTopLevel(layer, ' ') {
			if strings.EqualFold(tok, "inset") {
				inset = true
				continue
			}
			if lengthTokenRe.MatchString(tok) {
				lengths = append(lengths, shadowDimension(tok))
				continue
			}
			if color == "" {
				if c, ok := CanonicalizeColor(tok); ok {
					color = c
				} else {
					color = tok
				}
				continue
			}
			return nil, false
		}
		if len(lengths) < 2 || len(lengths) > 4 {
			return nil, false
		}
		blur, spread := "0px", "0px"
		if len(lengths) > 2 {
			blur = lengths[2]
		}
		if len(lengths) > 3 {
			spread = lengths[3]
		}
		if color == "" {
			color = "#000000"
		}
		out = append(out, DtcgShadow{
			Color:   color,
			OffsetX: lengths[0],
			OffsetY: lengths[1],
			Blur:    blur,
			Spread:  spread,
			Inset:   inset,
		})
	}
	return out, true
}

func dtcgDimensionGroup(entries []NamedValue) *jsonorder.Object {
	out := jsonorder.NewObject()
	for _, e := range entries {
		node := jsonorder.NewObject()
		node.Set("$type", "dimension")
		node.Set("$value", e.Value)
		if e.Comment != "" {
			node.Set("$description", e.Comment)
		}
		out.Set(CssKey(e.Name), node)
	}
	return out
}

func dtcgStringGroup(entries []NamedValue, typ string) *jsonorder.Object {
	out := jsonorder.NewObject()
	for _, e := range entries {
		node := jsonorder.NewObject()
		node.Set("$type", typ)
		node.Set("$value", e.Value)
		out.Set(CssKey(e.Name), node)
	}
	return out
}

func exportDTCG(input ExportInput) ([]ExportFile, error) {
	named := BuildNamedTokens(input.Tokens, input.Components)

	color := jsonorder.NewObject()
	for _, c := range named.Colors {
		node := jsonorder.NewObject()
		node.Set("$type", "color")
		node.Set("$value", c.Value)
		if c.Comment != "" {
			node.Set("$description", c.Comment)
		}
		color.Set(CssKey(c.Name), node)
	}

	typography := jsonorder.NewObject()
	for i, t := range named.Typography {
		key := "style-" + strconv.Itoa(i+1)
		if i < len(named.FontSizes) {
			key = named.FontSizes[i].Name
		}
		val := jsonorder.NewObject()
		val.Set("fontFamily", t.FontFamily)
		val.Set("fontSize", t.FontSize)
		val.Set("fontWeight", t.FontWeight)
		val.Set("lineHeight", t.LineHeight)
		val.Set("letterSpacing", t.LetterSpacing)
		node := jsonorder.NewObject()
		node.Set("$type", "typography")
		node.Set("$value", val)
		typography.Set(CssKey(key), node)
	}

	font := jsonorder.NewObject()
	for _, f := range named.Fonts {
		node := jsonorder.NewObject()
		node.Set("$type", "fontFamily")
		node.Set("$value", splitFontStack(f.Value))
		font.Set(CssKey(f.Name), node)
	}

	shadow := jsonorder.NewObject()
	for _, s := range named.Shadows {
		node := jsonorder.NewObject()
		node.Set("$type", "shadow")
		if parsed, ok := ParseCssShadow(s.Value); ok {
			if len(parsed) == 1 {
				node.Set("$value", parsed[0])
			} else {
				node.Set("$value", parsed)
			}
		} else {
			node.Set("$value", s.Value)
		}
		if s.Comment != "" {
			node.Set("$description", s.Comment)
		}
		shadow.Set(CssKey(s.Name), node)
	}

	duration := jsonorder.NewObject()
	for _, d := range named.Motion.Duration {
		node := jsonorder.NewObject()
		node.Set("$type", "duration")
		node.Set("$value", d.Value)
		duration.Set(CssKey(d.Name), node)
	}

	cubicBezier := jsonorder.NewObject()
	for _, e := range named.Motion.Easing {
		node := jsonorder.NewObject()
		node.Set("$type", "cubicBezier")
		node.Set("$value", e.Value)
		cubicBezier.Set(CssKey(e.Name), node)
	}

	slug := strings.TrimSpace(input.Slug)
	tokens := jsonorder.NewObject()
	tokens.Set("$schema", "https://design-tokens.github.io/community-group/format/")
	if slug != "" {
		tokens.Set("$description", "Generated by skrub-exporters from "+slug+" (DTCG format)")
	} else {
		tokens.Set("$description", "Generated by skrub-exporters (DTCG format)")
	}

	if color.Len() > 0 {
		tokens.Set("color", color)
	}
	if len(named.Radii) > 0 {
		tokens.Set("radius", dtcgDimensionGroup(named.Radii))
	}
	if len(named.Spacing) > 0 {
		tokens.Set("spacing", dtcgDimensionGroup(named.Spacing))
	}
	if len(named.Sizes) > 0 {
		tokens.Set("size", dtcgDimensionGroup(named.Sizes))
	}
	if len(named.Paddings) > 0 {
		tokens.Set("padding", dtcgDimensionGroup(named.Paddings))
	}
	if len(named.Borders) > 0 {
		tokens.Set("borderWidth", dtcgDimensionGroup(named.Borders))
	}
	if font.Len() > 0 {
		tokens.Set("font", font)
	}
	if shadow.Len() > 0 {
		tokens.Set("shadow", shadow)
	}
	if typography.Len() > 0 {
		tokens.Set("typography", typography)
	}
	if len(named.FontSizes) > 0 {
		tokens.Set("fontSize", dtcgDimensionGroup(named.FontSizes))
	}
	if len(named.FontWeights) > 0 {
		tokens.Set("fontWeight", dtcgStringGroup(named.FontWeights, "fontWeight"))
	}
	if len(named.LineHeights) > 0 {
		tokens.Set("lineHeight", dtcgStringGroup(named.LineHeights, "number"))
	}
	if len(named.LetterSpacings) > 0 {
		tokens.Set("letterSpacing", dtcgDimensionGroup(named.LetterSpacings))
	}
	if duration.Len() > 0 {
		tokens.Set("duration", duration)
	}
	if cubicBezier.Len() > 0 {
		tokens.Set("cubicBezier", cubicBezier)
	}
	if len(named.Motion.Delay) > 0 {
		tokens.Set("delay", dtcgDimensionGroup(named.Motion.Delay))
	}
	if len(named.Breakpoints) > 0 {
		tokens.Set("breakpoint", dtcgDimensionGroup(named.Breakpoints))
	}

	raw, err := jsonorder.MarshalIndent(tokens, "", "  ")
	if err != nil {
		return nil, err
	}
	content := string(raw) + "\n"

	path := "tokens.json"
	if slug != "" {
		path = slug + "-tokens.json"
	}
	return []ExportFile{{Path: path, Content: content, Language: "json"}}, nil
}
