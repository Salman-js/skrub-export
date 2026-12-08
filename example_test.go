package skrubexport_test

import (
	"fmt"

	skrubexport "github.com/Salman-js/skrub-export"
)

func ExampleExportCapture() {
	input := skrubexport.ExportInput{
		Slug: "example-com",
		Tokens: skrubexport.DesignTokens{
			Colors: []skrubexport.ColorToken{
				{Value: "#ffffff", UsageShare: 0.5, Count: 20, Roles: []skrubexport.ColorRole{skrubexport.ColorRoleBackground}},
				{Value: "#111111", UsageShare: 0.3, Count: 12, Roles: []skrubexport.ColorRole{skrubexport.ColorRoleText}},
				{Value: "#2563eb", UsageShare: 0.1, Count: 4, Roles: []skrubexport.ColorRole{skrubexport.ColorRoleFill}},
			},
			Spacing: []skrubexport.ScaleToken{
				{Value: "8px", Count: 10},
				{Value: "16px", Count: 8},
			},
			Fonts: []string{`"Inter", system-ui, sans-serif`},
		},
		Components: []skrubexport.Component{
			{
				ID:      "btn",
				Kind:    skrubexport.KindButton,
				Name:    "Primary",
				TagName: "button",
				States: []skrubexport.ComponentState{{
					Name: skrubexport.StateDefault,
					Styles: skrubexport.StyleMap{
						"backgroundColor": "#2563eb",
						"color":           "#ffffff",
					},
				}},
				Box:         skrubexport.BoxRect{Width: 120, Height: 40},
				HTMLSnippet: "<button>Go</button>",
			},
		},
	}

	result, err := skrubexport.ExportCapture(skrubexport.FormatCSSVariables, input)
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Files[0].Path)
	// Output:
	// example-com-tokens.css
}

func ExampleExportFormats() {
	for _, format := range skrubexport.ExportFormats {
		fmt.Println(format)
	}
	// Output:
	// tailwind-v4
	// tailwind-v3
	// cva-react
	// css-variables
	// dtcg
}
