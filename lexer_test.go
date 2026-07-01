package sel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "empty input",
			input: "",
			expected: []Token{
				{Type: TokenEOF, Value: "", Pos: 0, Line: 0},
			},
		},
		{
			name:  "single variable",
			input: "age",
			expected: []Token{
				{Type: TokenVariable, Value: "age", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 4, Line: 0},
			},
		},
		{
			name:  "variable with underscore",
			input: "user_name",
			expected: []Token{
				{Type: TokenVariable, Value: "user_name", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 10, Line: 0},
			},
		},
		{
			name:  "variable with dot notation",
			input: "user.name.first",
			expected: []Token{
				{Type: TokenVariable, Value: "user.name.first", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 16, Line: 0},
			},
		},
		{
			name:  "numbers",
			input: "42 3.14",
			expected: []Token{
				{Type: TokenNumber, Value: "42", Pos: 0, Line: 0},
				{Type: TokenNumber, Value: "3.14", Pos: 3, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 7, Line: 0},
			},
		},
		{
			name:  "strings",
			input: `"Hello" "World with \"quotes\""`,
			expected: []Token{
				{Type: TokenString, Value: "Hello", Pos: 0, Line: 0},
				{Type: TokenString, Value: `World with "quotes"`, Pos: 8, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 31, Line: 0},
			},
		},
		{
			name:  "operators",
			input: "+ - * / == != < <= > >= %",
			expected: []Token{
				{Type: TokenPlus, Value: "+", Pos: 0, Line: 0},
				{Type: TokenMinus, Value: "-", Pos: 2, Line: 0},
				{Type: TokenMultiply, Value: "*", Pos: 4, Line: 0},
				{Type: TokenDivide, Value: "/", Pos: 6, Line: 0},
				{Type: TokenEqual, Value: "==", Pos: 8, Line: 0},
				{Type: TokenNotEqual, Value: "!=", Pos: 11, Line: 0},
				{Type: TokenLessThan, Value: "<", Pos: 14, Line: 0},
				{Type: TokenLessThanOrEqual, Value: "<=", Pos: 16, Line: 0},
				{Type: TokenGreaterThan, Value: ">", Pos: 19, Line: 0},
				{Type: TokenGreaterThanOrEqual, Value: ">=", Pos: 21, Line: 0},
				{Type: TokenModulo, Value: "%", Pos: 24, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 25, Line: 0},
			},
		},
		{
			name:  "Keywords",
			input: "IF THEN ELSE AND OR NOT",
			expected: []Token{
				{Type: TokenIf, Value: "IF", Pos: 0, Line: 0},
				{Type: TokenThen, Value: "THEN", Pos: 3, Line: 0},
				{Type: TokenElse, Value: "ELSE", Pos: 8, Line: 0},
				{Type: TokenAnd, Value: "AND", Pos: 13, Line: 0},
				{Type: TokenOr, Value: "OR", Pos: 17, Line: 0},
				{Type: TokenNot, Value: "NOT", Pos: 20, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 23, Line: 0},
			},
		},
		{
			name:  "parentheses",
			input: "( )",
			expected: []Token{
				{Type: TokenLeftParen, Value: "(", Pos: 0, Line: 0},
				{Type: TokenRightParen, Value: ")", Pos: 2, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 3, Line: 0},
			},
		},
		{
			name:  "arrays",
			input: "[2]",
			expected: []Token{
				{Type: TokenArray, Value: "[2]", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 3, Line: 0},
			},
		},
		{
			name:  "nested arrays",
			input: "[[2],[3]]",
			expected: []Token{
				{Type: TokenArray, Value: "[[2],[3]]", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 9, Line: 0},
			},
		},
		{
			name:  "single line expression",
			input: `age > 18 AND age < 60 THEN "adult" ELSE "child"`,
			expected: []Token{
				{Type: TokenVariable, Value: "age", Pos: 0, Line: 0},
				{Type: TokenGreaterThan, Value: ">", Pos: 5, Line: 0},
				{Type: TokenNumber, Value: "18", Pos: 7, Line: 0},
				{Type: TokenAnd, Value: "AND", Pos: 10, Line: 0},
				{Type: TokenVariable, Value: "age", Pos: 14, Line: 0},
				{Type: TokenLessThan, Value: "<", Pos: 19, Line: 0},
				{Type: TokenNumber, Value: "60", Pos: 21, Line: 0},
				{Type: TokenThen, Value: "THEN", Pos: 24, Line: 0},
				{Type: TokenString, Value: "adult", Pos: 29, Line: 0},
				{Type: TokenElse, Value: "ELSE", Pos: 37, Line: 0},
				{Type: TokenString, Value: "child", Pos: 42, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 49, Line: 0},
			},
		},
		{
			name:  "multi-line expression",
			input: "age > 18 \nAND height > 170",
			expected: []Token{
				{Type: TokenVariable, Value: "age", Pos: 0, Line: 0},
				{Type: TokenGreaterThan, Value: ">", Pos: 5, Line: 0},
				{Type: TokenNumber, Value: "18", Pos: 7, Line: 0},
				{Type: TokenAnd, Value: "AND", Pos: 11, Line: 1},
				{Type: TokenVariable, Value: "height", Pos: 15, Line: 1},
				{Type: TokenGreaterThan, Value: ">", Pos: 23, Line: 1},
				{Type: TokenNumber, Value: "170", Pos: 25, Line: 1},
				{Type: TokenEOF, Value: "", Pos: 28, Line: 1},
			},
		},
		{
			name:  "multi expression via semicolon delimiter",
			input: "42; age",
			expected: []Token{
				{Type: TokenNumber, Value: "42", Pos: 0, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 2, Line: 0},
				{Type: TokenVariable, Value: "age", Pos: 4, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 8, Line: 0},
			},
		},
		{
			name:  "variable assignment",
			input: "var loan_to_income = monthly_income / loan_amount;",
			expected: []Token{
				{Type: TokenVarKeyword, Value: "var", Pos: 0, Line: 0},
				{Type: TokenVariable, Value: "loan_to_income", Pos: 4, Line: 0},
				{Type: TokenAssignment, Value: "=", Pos: 19, Line: 0},
				{Type: TokenVariable, Value: "monthly_income", Pos: 21, Line: 0},
				{Type: TokenDivide, Value: "/", Pos: 37, Line: 0},
				{Type: TokenVariable, Value: "loan_amount", Pos: 39, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 51, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 52, Line: 0},
			},
		},
		{
			name:  "variable assignment with arithmetic",
			input: "var total_cost = base_price + tax_rate * base_price;",
			expected: []Token{
				{Type: TokenVarKeyword, Value: "var", Pos: 0, Line: 0},
				{Type: TokenVariable, Value: "total_cost", Pos: 4, Line: 0},
				{Type: TokenAssignment, Value: "=", Pos: 15, Line: 0},
				{Type: TokenVariable, Value: "base_price", Pos: 17, Line: 0},
				{Type: TokenPlus, Value: "+", Pos: 29, Line: 0},
				{Type: TokenVariable, Value: "tax_rate", Pos: 31, Line: 0},
				{Type: TokenMultiply, Value: "*", Pos: 41, Line: 0},
				{Type: TokenVariable, Value: "base_price", Pos: 43, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 54, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 55, Line: 0},
			},
		},
		{
			name:  "variable assignment with arithmetic",
			input: "var total_cost = base_price + tax_rate * base_price;",
			expected: []Token{
				{Type: TokenVarKeyword, Value: "var", Pos: 0, Line: 0},
				{Type: TokenVariable, Value: "total_cost", Pos: 4, Line: 0},
				{Type: TokenAssignment, Value: "=", Pos: 15, Line: 0},
				{Type: TokenVariable, Value: "base_price", Pos: 17, Line: 0},
				{Type: TokenPlus, Value: "+", Pos: 29, Line: 0},
				{Type: TokenVariable, Value: "tax_rate", Pos: 31, Line: 0},
				{Type: TokenMultiply, Value: "*", Pos: 41, Line: 0},
				{Type: TokenVariable, Value: "base_price", Pos: 43, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 54, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 55, Line: 0},
			},
		},
		{
			name:  "multiple variable assignments",
			input: "var x = 10; var y = x * 2;",
			expected: []Token{
				{Type: TokenVarKeyword, Value: "var", Pos: 0, Line: 0},
				{Type: TokenVariable, Value: "x", Pos: 4, Line: 0},
				{Type: TokenAssignment, Value: "=", Pos: 6, Line: 0},
				{Type: TokenNumber, Value: "10", Pos: 8, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 10, Line: 0},
				{Type: TokenVarKeyword, Value: "var", Pos: 12, Line: 0},
				{Type: TokenVariable, Value: "y", Pos: 16, Line: 0},
				{Type: TokenAssignment, Value: "=", Pos: 18, Line: 0},
				{Type: TokenVariable, Value: "x", Pos: 20, Line: 0},
				{Type: TokenMultiply, Value: "*", Pos: 22, Line: 0},
				{Type: TokenNumber, Value: "2", Pos: 24, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 25, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 26, Line: 0},
			},
		},
		{
			name:  "var assignment followed by conditional",
			input: "var threshold = 50; IF value > threshold THEN \"High\" ELSE \"Low\"",
			expected: []Token{
				{Type: TokenVarKeyword, Value: "var", Pos: 0, Line: 0},
				{Type: TokenVariable, Value: "threshold", Pos: 4, Line: 0},
				{Type: TokenAssignment, Value: "=", Pos: 14, Line: 0},
				{Type: TokenNumber, Value: "50", Pos: 16, Line: 0},
				{Type: TokenSemicolon, Value: ";", Pos: 18, Line: 0},
				{Type: TokenIf, Value: "IF", Pos: 20, Line: 0},
				{Type: TokenVariable, Value: "value", Pos: 23, Line: 0},
				{Type: TokenGreaterThan, Value: ">", Pos: 30, Line: 0},
				{Type: TokenVariable, Value: "threshold", Pos: 32, Line: 0},
				{Type: TokenThen, Value: "THEN", Pos: 42, Line: 0},
				{Type: TokenString, Value: "High", Pos: 47, Line: 0},
				{Type: TokenElse, Value: "ELSE", Pos: 54, Line: 0},
				{Type: TokenString, Value: "Low", Pos: 59, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 64, Line: 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)

			for i, expectedToken := range tt.expected {
				token := lexer.GetNextToken()

				assert.Equal(t, expectedToken.Type, token.Type, "Token %d type mismatch (input: %s)", i, tt.input)
				assert.Equal(t, expectedToken.Value, token.Value, "Token %d value mismatch (input: %s)", i, tt.input)
			}
		})
	}

	lexTests := []struct {
		name        string
		input       string
		expectedLen int
		expectedErr bool
	}{
		{
			name:        "success lexer.Lex()",
			input:       "age > 18 AND height > 170",
			expectedLen: 8,
			expectedErr: false,
		},
		{
			name:        "error lexer.Lex()",
			input:       "@age > 18",
			expectedLen: 0,
			expectedErr: true,
		},
	}

	for _, tt := range lexTests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewLexer(tt.input)
			tokens, err := lexer.Lex()

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.Nil(t, err)
			}
			assert.Len(t, tokens, tt.expectedLen)
		})
	}
}

func TestLexerFunctionCall(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "bare identifier is variable without call",
			input: "filter",
			expected: []Token{
				{Type: TokenVariable, Value: "filter", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 6, Line: 0},
			},
		},
		{
			name:  "function call with parentheses",
			input: "filter([1,2,3], item % 2 == 0)",
			expected: []Token{
				{Type: TokenFunctionCall, Value: "filter", Pos: 0, Line: 0},
				{Type: TokenLeftParen, Value: "(", Pos: 8, Line: 0},
				{Type: TokenArray, Value: "[1,2,3]", Pos: 9, Line: 0},
				{Type: TokenComma, Value: ",", Pos: 16, Line: 0},
				{Type: TokenVariable, Value: "item", Pos: 18, Line: 0},
				{Type: TokenModulo, Value: "%", Pos: 24, Line: 0},
				{Type: TokenNumber, Value: "2", Pos: 26, Line: 0},
				{Type: TokenEqual, Value: "==", Pos: 28, Line: 0},
				{Type: TokenNumber, Value: "0", Pos: 31, Line: 0},
				{Type: TokenRightParen, Value: ")", Pos: 32, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 33, Line: 0},
			},
		},
		{
			name:  "function call on nested field",
			input: "filter(people, item.age > 18)",
			expected: []Token{
				{Type: TokenFunctionCall, Value: "filter", Pos: 0, Line: 0},
				{Type: TokenLeftParen, Value: "(", Pos: 8, Line: 0},
				{Type: TokenVariable, Value: "people", Pos: 9, Line: 0},
				{Type: TokenComma, Value: ",", Pos: 16, Line: 0},
				{Type: TokenVariable, Value: "item.age", Pos: 18, Line: 0},
				{Type: TokenGreaterThan, Value: ">", Pos: 28, Line: 0},
				{Type: TokenNumber, Value: "18", Pos: 30, Line: 0},
				{Type: TokenRightParen, Value: ")", Pos: 32, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 33, Line: 0},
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

func TestLexerMap(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []Token
	}{
		{
			name:  "empty map",
			input: "{}",
			expected: []Token{
				{Type: TokenMap, Value: "{}", Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 2, Line: 0},
			},
		},
		{
			name:  "simple map",
			input: `{"key": "value"}`,
			expected: []Token{
				{Type: TokenMap, Value: `{"key": "value"}`, Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 16, Line: 0},
			},
		},
		{
			name:  "map with multiple pairs",
			input: `{"key1": "value1", "key2": 42}`,
			expected: []Token{
				{Type: TokenMap, Value: `{"key1": "value1", "key2": 42}`, Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 30, Line: 0},
			},
		},
		{
			name:  "map with nested map",
			input: `{"outer": {"inner": "value"}}`,
			expected: []Token{
				{Type: TokenMap, Value: `{"outer": {"inner": "value"}}`, Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 29, Line: 0},
			},
		},
		{
			name:  "map with array",
			input: `{"array": [1, 2, 3]}`,
			expected: []Token{
				{Type: TokenMap, Value: `{"array": [1, 2, 3]}`, Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 20, Line: 0},
			},
		},
		{
			name:  "map with boolean values",
			input: `{"active": true, "verified": false}`,
			expected: []Token{
				{Type: TokenMap, Value: `{"active": true, "verified": false}`, Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 35, Line: 0},
			},
		},
		{
			name:  "map with string value",
			input: `{"name": "John"}`,
			expected: []Token{
				{Type: TokenMap, Value: `{"name": "John"}`, Pos: 0, Line: 0},
				{Type: TokenEOF, Value: "", Pos: 16, Line: 0},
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
