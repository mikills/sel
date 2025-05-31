package sel

import (
	"testing"
)

func TestScanString(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantType  TokenType
		wantError bool
	}{
		{
			name:      "Simple string",
			input:     `"hello"`,
			wantValue: `hello`,
			wantType:  TokenTypeString,
			wantError: false,
		},
		{
			name:      "Empty string",
			input:     `""`,
			wantValue: ``,
			wantType:  TokenTypeString,
			wantError: false,
		},
		{
			name:  "String with escape sequences",
			input: `"hello\nworld\t!"`,
			wantValue: `hello
world	!`,
			wantType:  TokenTypeString,
			wantError: false,
		},
		{
			name:      "String with quotes",
			input:     `"hello \"world\""`,
			wantValue: `hello "world"`,
			wantType:  TokenTypeString,
			wantError: false,
		},
		{
			name:      "Unterminated string",
			input:     `"hello`,
			wantType:  TokenTypeError,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			token := scanString(l)

			if (token.Type == TokenTypeError) != tt.wantError {
				t.Errorf("scanString() error = %v, wantError = %v", token.Type == TokenTypeError, tt.wantError)
			}

			if !tt.wantError && token.Value != tt.wantValue {
				t.Errorf("scanString() value = %q, want %q", token.Value, tt.wantValue)
			}

			if !tt.wantError && token.Type != tt.wantType {
				t.Errorf("scanString() type = %v, want %v", token.Type, tt.wantType)
			}
		})
	}
}

func TestScanNumber(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantType  TokenType
	}{
		{
			name:      "Integer",
			input:     "42",
			wantValue: `42`,
			wantType:  TokenTypeInteger,
		},
		{
			name:      "Zero",
			input:     "0",
			wantValue: `0`,
			wantType:  TokenTypeInteger,
		},
		{
			name:      "Float",
			input:     "3.14",
			wantValue: `3.14`,
			wantType:  TokenTypeFloat,
		},
		{
			name:      "Float starting with dot",
			input:     ".5",
			wantValue: `.5`,
			wantType:  TokenTypeFloat,
		},
		{
			name:      "Float ending with dot",
			input:     "5.",
			wantValue: `5.`,
			wantType:  TokenTypeFloat,
		},
		{
			name:      "Large number",
			input:     "9999999999",
			wantValue: `9999999999`,
			wantType:  TokenTypeInteger,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			token := scanNumber(l)

			if token.Value != tt.wantValue && tt.wantType != TokenTypeError {
				t.Errorf("scanNumber() value = %q, want %q", token.Value, tt.wantValue)
			}

			if token.Type != tt.wantType {
				t.Errorf("scanNumber() type = %v, want %v", token.Type, tt.wantType)
			}
		})
	}
}

func TestScanOperators(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantType  TokenType
	}{
		{
			name:      "Plus",
			input:     "+",
			wantValue: `+`,
			wantType:  TokenTypePlus,
		},
		{
			name:      "Minus",
			input:     "-",
			wantValue: `-`,
			wantType:  TokenTypeMinus,
		},
		{
			name:      "Multiply",
			input:     "*",
			wantValue: `*`,
			wantType:  TokenTypeMultiply,
		},
		{
			name:      "Power",
			input:     "**",
			wantValue: `**`,
			wantType:  TokenTypePower,
		},
		{
			name:      "Divide",
			input:     "/",
			wantValue: `/`,
			wantType:  TokenTypeDivide,
		},
		{
			name:      "Modulo",
			input:     "%",
			wantValue: `%`,
			wantType:  TokenTypeModulo,
		},
		{
			name:      "Left Parenthesis",
			input:     "(",
			wantValue: `(`,
			wantType:  TokenTypeLeftParen,
		},
		{
			name:      "Right Parenthesis",
			input:     ")",
			wantValue: `)`,
			wantType:  TokenTypeRightParen,
		},
		{
			name:      "Equal",
			input:     "==",
			wantValue: `==`,
			wantType:  TokenTypeEqual,
		},
		{
			name:      "Not Equal",
			input:     "!=",
			wantValue: `!=`,
			wantType:  TokenTypeNotEqual,
		},
		{
			name:      "Less Than",
			input:     "<",
			wantValue: `<`,
			wantType:  TokenTypeLessThan,
		},
		{
			name:      "Less Than or Equal",
			input:     "<=",
			wantValue: `<=`,
			wantType:  TokenTypeLessThanOrEqual,
		},
		{
			name:      "Greater Than",
			input:     ">",
			wantValue: `>`,
			wantType:  TokenTypeGreaterThan,
		},
		{
			name:      "Greater Than or Equal",
			input:     ">=",
			wantValue: `>=`,
			wantType:  TokenTypeGreaterThanOrEqual,
		},
		{
			name:      "Semicolon",
			input:     ";",
			wantValue: `;`,
			wantType:  TokenTypeSemicolon,
		},
		{
			name:      "Invalid Operator",
			input:     "@",
			wantValue: "invalid character",
			wantType:  TokenTypeError,
		},
		{
			name:      "Equals with no second equals",
			input:     "=",
			wantValue: "Expected '=' after '='",
			wantType:  TokenTypeError,
		},
		{
			name:      "Not with no equals",
			input:     "!",
			wantValue: "Expected '=' after '!'",
			wantType:  TokenTypeError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			var token Token

			// We need to handle the first character differently depending on the operator
			if len(tt.input) > 0 {
				token = scanOperators(l, tt.input[0])
			}

			if token.Value != tt.wantValue {
				t.Errorf("scanOperators() value = %q, want %q", token.Value, tt.wantValue)
			}

			if token.Type != tt.wantType {
				t.Errorf("scanOperators() type = %v, want %v", token.Type, tt.wantType)
			}
		})
	}
}
