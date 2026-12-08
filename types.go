// Package skrubexport turns captured design tokens and components into
// ready-to-use theme files (Tailwind v4/v3, CSS variables, DTCG, and cva + React).
//
// It is a faithful Go port of the TypeScript package
// [skrub-exporters](https://www.npmjs.com/package/skrub-exporters) (0.1.0).
// Token JSON input and exporter output match the TypeScript implementation
// byte-for-byte for each supported format.
package skrubexport

// ColorRole describes how a color token was observed in the capture.
type ColorRole string

// Known color roles from skrub-extract / skrub-exporters.
const (
	ColorRoleBackground ColorRole = "background"
	ColorRoleText       ColorRole = "text"
	ColorRoleBorder     ColorRole = "border"
	ColorRoleFill       ColorRole = "fill"
	ColorRoleShadow     ColorRole = "shadow"
	ColorRoleOther      ColorRole = "other"
)

// ColorToken is a captured color with usage metadata.
type ColorToken struct {
	Value      string      `json:"value"`
	UsageShare float64     `json:"usageShare"`
	Count      int         `json:"count"`
	Roles      []ColorRole `json:"roles,omitempty"`
}

// TypographyToken is a captured type style.
type TypographyToken struct {
	FontFamily    string `json:"fontFamily"`
	FontSize      string `json:"fontSize"`
	FontWeight    string `json:"fontWeight"`
	LineHeight    string `json:"lineHeight"`
	LetterSpacing string `json:"letterSpacing"`
	Count         int    `json:"count"`
}

// ScaleToken is a numeric CSS length scale entry (spacing, radii, borders).
type ScaleToken struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// ShadowToken is a captured box-shadow value.
type ShadowToken struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// MotionProperty is the CSS transition/animation property a motion token applies to.
type MotionProperty string

// Motion property names accepted by exporters.
const (
	MotionDuration       MotionProperty = "duration"
	MotionTimingFunction MotionProperty = "timingFunction"
	MotionDelay          MotionProperty = "delay"
)

// MotionToken is a captured motion timing value.
type MotionToken struct {
	Property MotionProperty `json:"property"`
	Value    string         `json:"value"`
	Count    int            `json:"count"`
}

// BreakpointSource describes how a breakpoint was discovered.
type BreakpointSource string

// Breakpoint sources from the capture engine.
const (
	BreakpointMediaQuery BreakpointSource = "media_query"
	BreakpointContainer  BreakpointSource = "container"
	BreakpointInferred   BreakpointSource = "inferred"
)

// BreakpointToken is a captured responsive breakpoint.
type BreakpointToken struct {
	Value  string           `json:"value"`
	Source BreakpointSource `json:"source"`
}

// DesignTokens is the full token bag accepted by exporters.
type DesignTokens struct {
	Colors      []ColorToken      `json:"colors"`
	Typography  []TypographyToken `json:"typography"`
	Spacing     []ScaleToken      `json:"spacing"`
	Radii       []ScaleToken      `json:"radii"`
	Shadows     []ShadowToken     `json:"shadows"`
	Borders     []ScaleToken      `json:"borders"`
	Motion      []MotionToken     `json:"motion"`
	Breakpoints []BreakpointToken `json:"breakpoints"`
	Fonts       []string          `json:"fonts"`
}

// ComponentKind classifies a captured UI component.
type ComponentKind string

// Component kinds recognized by the exporters.
const (
	KindButton   ComponentKind = "button"
	KindInput    ComponentKind = "input"
	KindTextarea ComponentKind = "textarea"
	KindSelect   ComponentKind = "select"
	KindCard     ComponentKind = "card"
	KindLink     ComponentKind = "link"
	KindBadge    ComponentKind = "badge"
	KindNavItem  ComponentKind = "nav_item"
	KindCheckbox ComponentKind = "checkbox"
	KindRadio    ComponentKind = "radio"
	KindHeading  ComponentKind = "heading"
	KindCustom   ComponentKind = "custom"
)

// ComponentStateName is an interactive state name.
type ComponentStateName string

// Known component states.
const (
	StateDefault      ComponentStateName = "default"
	StateHover        ComponentStateName = "hover"
	StateFocus        ComponentStateName = "focus"
	StateFocusVisible ComponentStateName = "focus_visible"
	StateActive       ComponentStateName = "active"
	StateDisabled     ComponentStateName = "disabled"
)

// StyleMap is a computed CSS property map with camelCase keys (as in the TS package).
type StyleMap map[string]string

// BoxRect is a component's bounding box on the page.
type BoxRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// ComponentState holds styles for one interactive state.
type ComponentState struct {
	Name          ComponentStateName `json:"name"`
	Styles        StyleMap           `json:"styles"`
	ScreenshotURL *string            `json:"screenshotUrl,omitempty"`
}

// Component is a captured UI component with states and metadata.
type Component struct {
	ID          string           `json:"id"`
	Kind        ComponentKind    `json:"kind"`
	Name        string           `json:"name"`
	TagName     string           `json:"tagName"`
	Selector    *string          `json:"selector,omitempty"`
	VariantOf   *string          `json:"variantOf,omitempty"`
	States      []ComponentState `json:"states"`
	Box         BoxRect          `json:"box"`
	HTMLSnippet string           `json:"htmlSnippet"`
	ClassName   *string          `json:"className,omitempty"`
	TextSample  *string          `json:"textSample,omitempty"`
	Picked      *bool            `json:"picked,omitempty"`
}

// ExportInput is the minimal input accepted by exporters.
// Font binaries are intentionally omitted.
type ExportInput struct {
	Tokens     DesignTokens `json:"tokens"`
	Components []Component  `json:"components"`
	// Slug is an optional registrable-domain slug (e.g. "example-com") for file names / header comments.
	Slug string `json:"slug,omitempty"`
}

// ExportFormat names a supported exporter.
type ExportFormat string

// Supported export formats (same identifiers as the TypeScript package).
const (
	FormatTailwindV4   ExportFormat = "tailwind-v4"
	FormatTailwindV3   ExportFormat = "tailwind-v3"
	FormatCvaReact     ExportFormat = "cva-react"
	FormatCSSVariables ExportFormat = "css-variables"
	FormatDTCG         ExportFormat = "dtcg"
)

// ExportFile is one generated file.
type ExportFile struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Language string `json:"language"`
}

// ExportResult is the output of ExportCapture.
type ExportResult struct {
	Format ExportFormat `json:"format"`
	Files  []ExportFile `json:"files"`
}

// NamedValue is a named token value with an optional comment.
type NamedValue struct {
	Name    string
	Value   string
	Comment string
}

// Exporter converts an ExportInput into one or more ExportFile values.
type Exporter interface {
	// Format returns the format identifier this exporter produces.
	Format() ExportFormat
	// Export generates output files for the given input.
	Export(input ExportInput) ([]ExportFile, error)
}

// ExporterFunc adapts a function to the Exporter interface.
type ExporterFunc func(input ExportInput) ([]ExportFile, error)

// namedExporter pairs a format name with an ExporterFunc.
type namedExporter struct {
	format ExportFormat
	fn     ExporterFunc
}

func (e namedExporter) Format() ExportFormat { return e.format }

func (e namedExporter) Export(input ExportInput) ([]ExportFile, error) {
	return e.fn(input)
}
