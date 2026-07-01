package sel

import (
	"testing"
)

// Benchmark for simple arithmetic expressions
func BenchmarkSimpleArithmetic(b *testing.B) {
	tests := []struct {
		name       string
		expression string
	}{
		{"Addition", "2 + 3"},
		{"Subtraction", "10 - 5"},
		{"Multiplication", "4 * 6"},
		{"Division", "15 / 3"},
		{"Modulo", "17 % 5"},
		{"Mixed", "2 + 4 * 3 - 6 / 2"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, nil)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for expressions with variables
func BenchmarkVariableAccess(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Simple Variable",
			"x + 5",
			map[string]Value{"x": {Type: ValueTypeInteger, Value: int64(10)}},
		},
		{
			"Nested Variable",
			"user.profile.age * 2",
			map[string]Value{
				"user": {Type: ValueTypeMap, Value: map[string]any{
					"profile": map[string]any{
						"age":  int64(25),
						"name": "John",
					},
				}},
			},
		},
		{
			"Array Access",
			"users.1.score + 10",
			map[string]Value{
				"users": {Type: ValueTypeArray, Value: []any{
					map[string]any{"name": "Alice", "score": int64(85)},
					map[string]any{"name": "Bob", "score": int64(92)},
				}},
			},
		},
		{
			"Deep Nested",
			"teams.0.members.1.skills.design",
			map[string]Value{
				"teams": {Type: ValueTypeArray, Value: []any{
					map[string]any{
						"name": "Frontend",
						"members": []any{
							map[string]any{
								"name":   "Dave",
								"skills": map[string]any{"coding": int64(70), "design": int64(85)},
							},
							map[string]any{
								"name":   "Emma",
								"skills": map[string]any{"coding": int64(65), "design": int64(90)},
							},
						},
					},
				}},
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for array functions
func BenchmarkArrayFunctions(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Filter",
			"filter([1, 2, 3, 4, 5, 6, 7, 8, 9, 10], item % 2 == 0)",
			nil,
		},
		{
			"Sort",
			"sort([5, 3, 9, 1, 7, 2, 8, 4, 6])",
			nil,
		},
		{
			"Sum",
			"sum([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])",
			nil,
		},
		{
			"Avg",
			"avg([10, 20, 30, 40, 50, 60, 70, 80, 90, 100])",
			nil,
		},
		{
			"Min",
			"min([10, 5, 8, 3, 7, 2, 9, 4, 6])",
			nil,
		},
		{
			"Max",
			"max([10, 5, 8, 3, 7, 2, 9, 4, 6])",
			nil,
		},
		{
			"Len",
			"len([1, 2, 3, 4, 5, 6, 7, 8, 9, 10])",
			nil,
		},
		{
			"Complex Array Operation",
			"sum(filter(numbers, item > threshold))",
			map[string]Value{
				"numbers": {
					Type:  ValueTypeArray,
					Value: []any{int64(10), int64(20), int64(30), int64(40), int64(50)},
				},
				"threshold": {Type: ValueTypeInteger, Value: int64(25)},
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for map operations
func BenchmarkMapOperations(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Create Map",
			`{"name": "John", "age": 30, "isActive": TRUE}`,
			nil,
		},
		{
			"Nested Map",
			`{"user": {"profile": {"name": "Alice", "age": 25}}, "status": "active"}`,
			nil,
		},
		{
			"Map with Expressions",
			`{"fullName": firstName + " " + lastName, "isAdult": age >= 18}`,
			map[string]Value{
				"firstName": {Type: ValueTypeString, Value: "John"},
				"lastName":  {Type: ValueTypeString, Value: "Doe"},
				"age":       {Type: ValueTypeInteger, Value: int64(30)},
			},
		},
		{
			"Get Function",
			`get({"name": "John", "age": 30}, "city", "Unknown")`,
			nil,
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for date operations
func BenchmarkDateOperations(b *testing.B) {
	// Setup date values
	date1 := mustParseDate("2023-01-15")
	date2 := mustParseDate("2023-02-20")

	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Date Comparison",
			"2023-01-15 > 2022-12-31",
			nil,
		},
		{
			"Date Creation",
			`date("2023-06-15")`,
			nil,
		},
		{
			"Date Diff",
			"dateDiff(2023-02-20, 2023-01-15)",
			nil,
		},
		{
			"Date Components",
			`year(date) + month(date) + day(date)`,
			map[string]Value{
				"date": {Type: ValueTypeDate, Value: date1},
			},
		},
		{
			"Date Filter",
			"filter(dates, item > 2023-01-31)",
			map[string]Value{
				"dates": {Type: ValueTypeArray, Value: []any{date1, date2}},
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for string operations
func BenchmarkStringOperations(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"String Concatenation",
			`"Hello, " + "World!"`,
			nil,
		},
		{
			"String Length",
			`len("This is a test string for measuring performance")`,
			nil,
		},
		{
			"String Comparison",
			`"apple" == "apple"`,
			nil,
		},
		{
			"String Variable Concat",
			`prefix + ", " + name + "!"`,
			map[string]Value{
				"prefix": {Type: ValueTypeString, Value: "Hello"},
				"name":   {Type: ValueTypeString, Value: "World"},
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for reusing the parser
func BenchmarkParserReuse(b *testing.B) {
	// Test with and without parser reuse
	tests := []struct {
		name        string
		expression  string
		data        map[string]Value
		reuseParser bool
	}{
		{
			"Without Parser Reuse",
			"2 + 3 * 4 - 6 / 2",
			nil,
			false,
		},
		{
			"With Parser Reuse",
			"2 + 3 * 4 - 6 / 2",
			nil,
			true,
		},
		{
			"Complex Without Reuse",
			"IF x > 10 THEN x * 2 ELSE x / 2",
			map[string]Value{"x": {Type: ValueTypeInteger, Value: int64(15)}},
			false,
		},
		{
			"Complex With Reuse",
			"IF x > 10 THEN x * 2 ELSE x / 2",
			map[string]Value{"x": {Type: ValueTypeInteger, Value: int64(15)}},
			true,
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()

			var parser *Parser
			if tt.reuseParser {
				lexer := NewLexer(tt.expression)
				var err error
				parser, err = NewParser(lexer)
				if err != nil {
					b.Fatalf("Failed to create parser: %v", err)
				}
				b.ResetTimer() // Only reset timer after parser creation
			}

			for i := 0; i < b.N; i++ {
				var err error
				if !tt.reuseParser {
					lexer := NewLexer(tt.expression)
					parser, err = NewParser(lexer)
					if err != nil {
						b.Fatalf("Failed to create parser: %v", err)
					}
				}

				_, err = Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for multi-line expressions
func BenchmarkMultiLineExpressions(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Simple Multi-line",
			`var x = 10;
			var y = 20;
			x + y`,
			map[string]Value{},
		},
		{
			"Complex Multi-line",
			`var base = 100;
			var tax_rate = 0.1;
			var shipping = 5;
			var discount = IF hasDiscount THEN 15 ELSE 0;
			base + (base * tax_rate) + shipping - discount`,
			map[string]Value{
				"hasDiscount": {Type: ValueTypeBool, Value: true},
			},
		},
		{
			"Array Processing",
			`var numbers = [10, 20, 30, 40, 50];
			var threshold = 25;
			var filtered = filter(numbers, item > threshold);
			var sum = sum(filtered);
			sum`,
			map[string]Value{},
		},
		{
			"Map Construction",
			`var name = "Product";
			var price = 199.99;
			var info = {
				"title": name + " Premium",
				"price_with_tax": price * 1.2
			};
			info`,
			map[string]Value{},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for expression complexity
func BenchmarkExpressionComplexity(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Simple",
			"2 + 3",
			nil,
		},
		{
			"Medium",
			"(2 + 3) * (4 - 1) / 2",
			nil,
		},
		{
			"Complex",
			"((2 + 3) * (4 - 1) / 2) + (10 % 3) * (7 - 2)",
			nil,
		},
		{
			"Very Complex",
			`IF ((2 + 3) * (4 - 1) / 2) > 5 THEN (10 % 3) * (7 - 2) ELSE (x + y) / 2`,
			map[string]Value{
				"x": {Type: ValueTypeInteger, Value: int64(5)},
				"y": {Type: ValueTypeInteger, Value: int64(7)},
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}

// Benchmark for nested function calls
func BenchmarkNestedFunctionCalls(b *testing.B) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
	}{
		{
			"Two Levels",
			"sum(filter([1, 2, 3, 4, 5], item % 2 == 0))",
			nil,
		},
		{
			"Three Levels",
			"avg(filter(sort([5, 2, 8, 1, 7, 3]), item > 3))",
			nil,
		},
		{
			"Mixed Functions",
			"sum(filter(numbers, item > avg(numbers) / 2))",
			map[string]Value{
				"numbers": {Type: ValueTypeArray, Value: []any{int64(10), int64(20), int64(30), int64(40), int64(50)}},
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			// Create parser outside the benchmark loop
			lexer := NewLexer(tt.expression)
			parser, err := NewParser(lexer)
			if err != nil {
				b.Fatalf("Failed to create parser: %v", err)
			}

			b.ReportAllocs()
			b.ResetTimer() // Reset timer to only measure evaluation

			for i := 0; i < b.N; i++ {
				// Only evaluate, not parse
				_, err := Evaluate(parser, tt.expression, tt.data)
				if err != nil {
					b.Fatalf("Failed to evaluate expression: %v", err)
				}
			}
		})
	}
}
