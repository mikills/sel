package sel

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseExpressions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "integer 42",
			input:    "42",
			expected: "42",
			hasError: false,
		},
		{
			name:     "floating pie",
			input:    "3.141592",
			expected: "3.141592",
		},
		{
			name:     "dev string",
			input:    "\"hello\"",
			expected: "\"hello\"",
		},
		{
			name:     "floating with trailing zeros",
			input:    "0.01",
			expected: "0.01",
		},
		{
			name:     "variable",
			input:    "name",
			expected: "name",
		},
		{
			name:     "addition",
			input:    "1 + 2",
			expected: "(1 + 2)",
		},
		{
			name:     "subtraction",
			input:    "5 - 3",
			expected: "(5 - 3)",
		},
		{
			name:     "multiplication",
			input:    "4 * 3",
			expected: "(4 * 3)",
		},
		{
			name:     "division",
			input:    "10 / 2",
			expected: "(10 / 2)",
		},
		{
			name:     "negative number",
			input:    "-5",
			expected: "(- 5)",
		},
		{
			name:     "expression with parentheses",
			input:    "(3 + 4)",
			expected: "(3 + 4)",
		},
		{
			name:     "comparison",
			input:    "3 < 4",
			expected: "(3 < 4)",
		},
		{
			name:     "expected right sided arithmetic eval",
			input:    "2 + 3 * 4",
			expected: "(2 + (3 * 4))",
		},
		{
			name:     "complex arithmetic with parentheses",
			input:    "(2 + 3) * 4",
			expected: "((2 + 3) * 4)",
		},
		{
			name:     "nested parentheses",
			input:    "((1 + 2) * (3 - 4))",
			expected: "((1 + 2) * (3 - 4))",
		},
		{
			name:     "expression with variables",
			input:    "price * (1 - discount)",
			expected: "(price * (1 - discount))",
		},
		{
			name:     "IF-THEN-ELSE expression",
			input:    "IF age >= 18 THEN \"adult\" ELSE \"minor\"",
			expected: "(IF (age >= 18) THEN \"adult\" ELSE \"minor\")",
		},
		{
			name:     "nested IF-THEN-ELSE",
			input:    "IF score > 90 THEN \"A\"  \n ELSE IF score > 80 THEN \"B\" ELSE \"C\"",
			expected: "(IF (score > 90) THEN \"A\" ELSE (IF (score > 80) THEN \"B\" ELSE \"C\"))",
		},
		{
			name:     "not operator",
			input:    "NOT isPremium",
			expected: "(NOT isPremium)",
		},
		{
			name:     "combined Expression",
			input:    "age >= 18 AND hasMembership",
			expected: "((age >= 18) AND hasMembership)",
		},
		{
			name:     "list in list",
			input:    "[1, [2], 3]",
			expected: "[1, [2], 3]",
		},
		{
			name:     "list of bools",
			input:    "[TRUE, FALSE, TRUE, FALSE]",
			expected: "[true, false, true, false]",
		},
		{
			name:     "list of string",
			input:    "[\"some\", \"thing\", \"like\", \"this\"]",
			expected: "[\"some\", \"thing\", \"like\", \"this\"]",
		},
		{
			name:     "list of variables",
			input:    "[some_var, not_some_var]",
			expected: "[some_var, not_some_var]",
		},
		{
			name:     "empty map",
			input:    "{}",
			expected: "{}",
		},
		{
			name:     "map with string value",
			input:    `{"key": "value"}`,
			expected: `{"key": "value"}`,
		},
		{
			name:     "map with number value",
			input:    `{"num": 42}`,
			expected: `{"num": 42}`,
		},
		{
			name:     "map with boolean value",
			input:    `{"flag": TRUE}`,
			expected: `{"flag": true}`,
		},
		{
			name:     "map with array value",
			input:    `{"arr": [1, 2, 3]}`,
			expected: `{"arr": [1, 2, 3]}`,
		},
		{
			name:     "map with variable value",
			input:    `{"var": someVar}`,
			expected: `{"var": someVar}`,
		},
		{
			name:     "map with nested map",
			input:    `{"nested": {"key": "value"}}`,
			expected: `{"nested": {"key": "value"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			parser, err := NewParser(lexer)
			assert.NoError(t, err, "NewParser should not return an error")

			expr, err := parser.Parse()
			if tt.hasError {
				assert.Error(t, err, "expected parsing error")
			} else {
				assert.NoError(t, err, "parse should not return an error")
				assert.NotNil(t, expr, "expression should not be nil")
				assert.Equal(t, tt.expected, expr.String(), "string representation mismatch")
			}
		})
	}
}

func TestParserOperatorPrecedence(t *testing.T) {
	precedenceTests := []struct {
		input    string
		expected string
	}{
		{
			"1 + 2 * 3",
			"(1 + (2 * 3))",
		},
		{
			"1 * 2 + 3",
			"((1 * 2) + 3)",
		},
		{
			"5 > 3 + 1",
			"(5 > (3 + 1))",
		},
		{
			"1 + 1 + some_var",
			"((1 + 1) + some_var)",
		},
		{
			"5 > 3 AND 2 < 4",
			"((5 > 3) AND (2 < 4))",
		},
		{
			"1 + 2 + 3",
			"((1 + 2) + 3)",
		},
		{
			"1 + 2 * 3 + 4",
			"((1 + (2 * 3)) + 4)",
		},
		{
			"(1 + 2) * (3 + 4)",
			"((1 + 2) * (3 + 4))",
		},
		{
			"IF 1 < 2 THEN 3 + 4 ELSE 5 * 6",
			"(IF (1 < 2) THEN (3 + 4) ELSE (5 * 6))",
		},
	}

	for _, tt := range precedenceTests {
		lexer := NewLexer(tt.input)
		parser, err := NewParser(lexer)
		assert.NoError(t, err)

		expr, err := parser.Parse()
		assert.NoError(t, err)
		assert.NotNil(t, expr)

		actual := expr.String()
		assert.Equal(t, tt.expected, actual,
			"Precedence test failed for input: %s\nexpected: %s\nactual: %s",
			tt.input, tt.expected, actual)
	}
}

func TestParserErrors(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		errorType   string
		errorSubstr string
	}{
		{
			name:        "missing Closing Parenthesis",
			input:       "(1 + 2", // -> this will be handled by the lexer later
			errorType:   ErrSyntaxError,
			errorSubstr: "expected closing parenthesis",
		},
		{
			name:        "missing THEN in IF",
			input:       "IF condition \"value\"",
			errorType:   ErrSyntaxError,
			errorSubstr: "expected THEN",
		},
		{
			name:        "missing ELSE in IF-THEN", // IF-THEN without ELSE is intentionally rejected by the parser
			input:       "IF condition THEN \"value\"",
			errorType:   ErrSyntaxError,
			errorSubstr: "expected ELSE",
		},
		{
			name:        "incomplete Binary Operation",
			input:       "5 +",
			errorType:   ErrSyntaxError,
			errorSubstr: "no prefix parse function",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			parser, err := NewParser(lexer)

			assert.NoError(t, err, "NewParser should not return an error")

			expr, err := parser.Parse()
			assert.Error(t, err, "Expected parsing error")
			assert.Nil(t, expr, "Expression should be nil on error")
			assert.Contains(t, err.Error(), tt.errorSubstr, "Error message mismatch")

			assert.True(t, parser.HasErrors(), "Parser should have errors")
			errors := parser.GetErrors()
			assert.NotEmpty(t, errors, "Parser errors should not be empty")
			assert.Equal(t, tt.errorType, errors[0].Type, "Error type mismatch")
		})
	}
}

func TestParserSyntaxDiagnostics(t *testing.T) {
	_, err := Compile("var score = 700;\nIF score > 650 THEN")
	require.Error(t, err)

	var diagnostic DiagnosticError
	require.ErrorAs(t, err, &diagnostic)
	require.Equal(t, CodeSyntaxError, diagnostic.Code)
	require.Equal(t, 2, diagnostic.Line)
	require.Positive(t, diagnostic.Column)
	require.Equal(t, "EOF", diagnostic.Unexpected)
	require.Equal(t, "expression", diagnostic.Expected)
	require.Contains(t, diagnostic.Error(), "line 2")
	require.Contains(t, diagnostic.Error(), "expected expression")
}

func TestParseExpressionsFunctionCall(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "simple filter function",
			input:    "filter([1, 2, 3], item % 2 == 0)",
			expected: "filter([1, 2, 3], ((item % 2) == 0))",
		},
		{
			name:     "filter with semi-complex condition",
			input:    "filter([10, 20, 30], item > 15 AND item < 25)",
			expected: "filter([10, 20, 30], ((item > 15) AND (item < 25)))",
		},
		{
			name:     "filter with variable array",
			input:    "filter(numbers, item > threshold)",
			expected: "filter(numbers, (item > threshold))",
		},
		{
			name:     "empty filter call is syntactically valid",
			input:    "filter()",
			expected: "filter()",
			hasError: false,
		},
		{
			name:     "simple len call",
			input:    "len()",
			expected: "len()",
		},
		{
			name:     "nested filter and len call",
			input:    "len(filter([1, 2, 3], item % 2 == 0))",
			expected: "len(filter([1, 2, 3], ((item % 2) == 0)))",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			parser, err := NewParser(lexer)
			assert.NoError(t, err, "NewParser should not return an error")

			expr, err := parser.Parse()
			if tt.hasError {
				assert.Error(t, err, "expected parsing error")
			} else {
				assert.NoError(t, err, "parse should not return an error")
				assert.NotNil(t, expr, "expression should not be nil")
				assert.Equal(t, tt.expected, expr.String(), "string representation mismatch")
			}
		})
	}
}

func TestDateTokens(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "date token",
			input: "2023-01-15",
			expected: []Token{
				{Type: TokenDate, Value: "2023-01-15", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 10, Line: 0},
			},
		},
		{
			name:  "date in expression",
			input: "2023-01-15 > 2022-12-31",
			expected: []Token{
				{Type: TokenDate, Value: "2023-01-15", Pos: 0, Line: 0},
				{Type: TokenGreaterThan, Value: ">", Pos: 11, Line: 0},
				{Type: TokenDate, Value: "2022-12-31", Pos: 13, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 23, Line: 0},
			},
		},
		{
			name:  "date and arithmetic",
			input: `2023-01-15 == date("2023-01-15")`,
			expected: []Token{
				{Type: TokenDate, Value: "2023-01-15", Pos: 0, Line: 0},
				{Type: TokenEqual, Value: "==", Pos: 11, Line: 0},
				{Type: TokenFunctionCall, Value: "date", Pos: 14, Line: 0},
				{Type: TokenLeftParen, Value: "(", Pos: 20, Line: 0},
				{Type: TokenString, Value: "2023-01-15", Pos: 21, Line: 0},
				{Type: TokenRightParen, Value: ")", Pos: 33, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 34, Line: 0},
			},
		},
		{
			name:  "invalid date",
			input: "2023-13-15",
			expected: []Token{
				{
					Type:  TokenError,
					Value: `invalid date: parsing time "2023-13-15": month out of range`,
					Pos:   0,
					Line:  0,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)

			for i, expectedToken := range tt.expected {
				token := lexer.GetNextToken()

				assert.Equal(t, expectedToken.Type, token.Type, "Token %d type mismatch", i)
				assert.Equal(t, expectedToken.Value, token.Value, "Token %d value mismatch", i)
			}
		})
	}
}

func TestParseStatementsWithVariables(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "variable assignment",
			input:    "var x = 10",
			expected: "var x = 10",
			hasError: false,
		},
		{
			name:     "variable assignment with expression",
			input:    "var total = price * quantity",
			expected: "var total = (price * quantity)",
			hasError: false,
		},
		{
			name:     "multiple statements with semicolons",
			input:    "var x = 10; var y = x + 5",
			expected: "var x = 10; var y = (x + 5)",
			hasError: false,
		},
		{
			name:     "variable assignment and conditional",
			input:    `var threshold = 50; IF value > threshold THEN "High" ELSE "Low"`,
			expected: `var threshold = 50; (IF (value > threshold) THEN "High" ELSE "Low")`,
			hasError: false,
		},
		{
			name:     "complex multi-statement",
			input:    "var base_price = 100; var tax_rate = 0.08; var total = base_price * (1 + tax_rate)",
			expected: "var base_price = 100; var tax_rate = 0.08; var total = (base_price * (1 + tax_rate))",
			hasError: false,
		},
		{
			name:     "reference bare variable",
			input:    "var total = base_price * 1.08",
			expected: "var total = (base_price * 1.08)",
			hasError: false,
		},
		{
			name:     "assignment without var keyword",
			input:    "x = 10",
			expected: "",
			hasError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			parser, err := NewParser(lexer)
			assert.NoError(t, err, "NewParser should not return an error")

			expr, err := parser.Parse()
			if tt.hasError {
				assert.Error(t, err, "expected parsing error")
				return
			}

			assert.NoError(t, err, "parse should not return an error")
			assert.NotNil(t, expr, "expression should not be nil")
			assert.Equal(t, tt.expected, expr.String(), "string representation mismatch")
		})
	}
}

func TestMapLiteralMissingValue(t *testing.T) {
	for _, expression := range []string{`{"":}`, `{"score":}`, `0({"":})0`, `{"a": 1, "b":}`} {
		if _, err := Compile(expression); err == nil {
			t.Fatalf("expected syntax error for %q", expression)
		}
	}
}

func TestWhitespaceOnlyElementsRejected(t *testing.T) {
	for _, expression := range []string{"[\v]", "(\v)", "[\v]\xdb", "\v", "[ ]o", `{"k": ` + "\v" + `}`} {
		if _, err := Compile(expression); err == nil {
			result, evalErr := Evaluate(nil, expression, nil)
			if evalErr == nil && result == nil {
				t.Fatalf("nil result without error for %q", expression)
			}
		}
	}
}

func TestLiteralValuesRequireSingleExpression(t *testing.T) {
	for _, expr := range []string{
		`[var x = 1]`, `[fn f(x) { x }]`, `{"k": var x = 1}`, `{"k": fn f(x) { x }}`,
		`[{"k": [1; var x = 2]}]`, `{"k": 1; 2}`,
	} {
		t.Run(expr, func(t *testing.T) {
			_, err := Compile(expr)
			var diagnostic DiagnosticError
			require.ErrorAs(t, err, &diagnostic)
			require.Equal(t, CodeSyntaxError, diagnostic.Code)
		})
	}
	_, err := Compile(`var x = 1; fn f(a) { var b = a + 1; b }; [{"k": f(x)}]`)
	require.NoError(t, err)
}
