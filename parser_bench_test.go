package sel

import (
	"testing"
)

func BenchmarkSimpleExpressions(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Integer", "42"},
		{"Float", "3.14159"},
		{"String", `"hello world"`},
		{"Boolean", "TRUE"},
		{"Variable", "name"},
		{"Date", "2023-01-15"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkArithmeticExpressions(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Simple Addition", "1 + 2"},
		{"Simple Multiplication", "3 * 4"},
		{"Mixed Operators", "1 + 2 * 3"},
		{"Parentheses", "(1 + 2) * 3"},
		{"Complex", "(10 / 2) * (3 + 4) - 5"},
		{"With Variables", "price * (1 - discount / 100)"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkLogicalExpressions(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Simple Comparison", "age >= 18"},
		{"AND Operation", "age >= 18 AND isRegistered"},
		{"OR Operation", "isMember OR isAdmin"},
		{"NOT Operation", "NOT isExpired"},
		{"Complex Logic", "(age >= 18 AND isVerified) OR isAdmin"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkConditionalExpressions(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Simple IF", `IF age >= 18 THEN "adult" ELSE "minor"`},
		{"Nested IF", `IF score > 90 THEN "A" ELSE IF score > 80 THEN "B" ELSE "C"`},
		{"Complex Condition", "IF (price > 100 AND isDiscounted) THEN price * 0.9 ELSE price"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkCollectionExpressions(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Empty Array", "[]"},
		{"Simple Array", "[1, 2, 3, 4, 5]"},
		{"Array With Mixed Types", `[1, "text", TRUE, variable]`},
		{"Nested Array", "[1, [2, 3], [4, [5, 6]]]"},
		{"Empty Map", "{}"},
		{"Simple Map", `{"name": "John", "age": 30}`},
		{"Nested Map", `{"user": {"name": "John", "address": {"city": "New York"}}}`},
		{"Map With Array", `{"name": "John", "scores": [85, 90, 95]}`},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkFunctionCalls(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Simple Filter", "filter([1, 2, 3, 4], item % 2 == 0)"},
		{"Length Function", "len([1, 2, 3, 4, 5])"},
		{"Nested Functions", "len(filter([1, 2, 3, 4, 5], item > 2))"},
		{"Date Function", `date("2023-01-15")`},
		{"Get Function", `get({"key": "value"}, "key", "default")`},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkComplexExpressions(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "Complex Calculation",
			input: "var base_price = 100; var tax_rate = 0.08; var discount = 15; var total = base_price * (1 + tax_rate) * (1 - discount / 100)",
		},
		{
			name:  "Conditional With Functions",
			input: `var items = [10, 20, 30, 40, 50]; IF len(items) > 0 THEN "has items" ELSE "empty"`,
		},
		{
			name:  "Simple Map Processing",
			input: `var user = {"name": "John", "active": TRUE}; IF user.active THEN "active user" ELSE "inactive user"`,
		},
		{
			name:  "Date Comparison",
			input: `var today = 2023-01-15; var threshold = 2023-01-01; IF today > threshold THEN "current" ELSE "outdated"`,
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})
	}
}

func BenchmarkParserPooling(b *testing.B) {
	tests := []struct {
		name  string
		input string
	}{
		{"Simple Expression", "42"},
		{"Medium Expression", "price * (1 + taxRate)"},
		{"Complex Expression", `IF score > 90 THEN "A" ELSE IF score > 80 THEN "B" ELSE "C"`},
	}

	for _, tt := range tests {
		// Without pooling
		b.Run(tt.name+"_No_Pool", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				lexer := NewLexer(tt.input)
				parser, _ := NewParser(lexer)
				_, _ = parser.Parse()
			}
		})

		// With manual pooling simulation
		b.Run(tt.name+"_With_Pool", func(b *testing.B) {
			b.ReportAllocs()
			// Initialize parser once
			lexer := NewLexer(tt.input)
			parser, _ := NewParser(lexer)
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				// Reset lexer and parser state instead of creating new ones
				parser.currentToken = 0
				_, _ = parser.Parse()
			}
		})
	}
}
