package sel

import (
	"testing"
)

func BenchmarkGetNestedValue_General(b *testing.B) {
	data := map[string]any{
		"direct": "value",
		"user": map[string]any{
			"name": "John",
			"address": map[string]any{
				"city": "New York",
			},
		},
		"users": []any{
			map[string]any{"name": "Alice"},
			map[string]any{"name": "Bob"},
		},
		"user.address.city": "Direct City",
	}

	cases := []struct {
		name string
		path string
	}{
		{"Direct", "direct"},
		{"Simple_Nested", "user.name"},
		{"Deep_Nested", "user.address.city"},
		{"Array_Access", "users.1.name"},
		{"Shortcut_Path", "user.address.city"},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = GetNestedValue(data, tc.path) // Ignore results for benchmark
			}
		})
	}
}

// direct copy of json from github.com/tidwall/gjson benchmark
func BenchmarkGetNestedValue_Widget(b *testing.B) {
	widgetData := map[string]any{
		"widget": map[string]any{
			"debug": "on",
			"window": map[string]any{
				"title":  "Sample Konfabulator Widget",
				"name":   "main_window",
				"width":  500,
				"height": 500,
			},
			"image": map[string]any{
				"src":       "Images/Sun.png",
				"hOffset":   250,
				"vOffset":   250,
				"alignment": "center",
			},
			"text": map[string]any{
				"data":      "Click Here",
				"size":      36,
				"style":     "bold",
				"vOffset":   100,
				"alignment": "center",
				"onMouseUp": "sun1.opacity = (sun1.opacity / 100) * 90;",
			},
		},
	}

	cases := []struct {
		name string
		path string
	}{
		{"Window_Name", "widget.window.name"},
		{"Image_HOffset", "widget.image.hOffset"},
		{"Text_OnMouseUp", "widget.text.onMouseUp"},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, _ = GetNestedValue(widgetData, tc.path)
			}
		})
	}
}
