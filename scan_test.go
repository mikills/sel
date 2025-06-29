package sel

import (
	"go/token"
	"testing"
)

func TestScanString(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantType  int
		wantError bool
	}{
		{
			name:      "Simple string",
			input:     `"hello"`,
			wantValue: `hello`,
			wantType:  int(token.STRING),
			wantError: false,
		},
		{
			name:      "Empty string",
			input:     `""`,
			wantValue: ``,
			wantType:  int(token.STRING),
			wantError: false,
		},
		{
			name:  "String with escape sequences",
			input: `"hello\nworld\t!"`,
			wantValue: `hello
world	!`,
			wantType:  int(token.STRING),
			wantError: false,
		},
		{
			name:      "String with quotes",
			input:     `"hello \"world\""`,
			wantValue: `hello "world"`,
			wantType:  int(token.STRING),
			wantError: false,
		},
		{
			name:      "Unterminated string",
			input:     `"hello`,
			wantType:  int(token.ILLEGAL),
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			tok := scanString(l)

			if (tok.Type == int(token.ILLEGAL)) != tt.wantError {
				t.Errorf("scanString() error = %v, wantError = %v", tok.Type == int(token.ILLEGAL), tt.wantError)
			}

			if !tt.wantError && tok.Value != tt.wantValue {
				t.Errorf("scanString() value = %q, want %q", tok.Value, tt.wantValue)
			}

			if !tt.wantError && tok.Type != tt.wantType {
				t.Errorf("scanString() type = %v, want %v", tok.Type, tt.wantType)
			}
		})
	}
}

func TestScanNumber(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantType  int
	}{
		{
			name:      "Integer",
			input:     "42",
			wantValue: `42`,
			wantType:  int(token.INT),
		},
		{
			name:      "Zero",
			input:     "0",
			wantValue: `0`,
			wantType:  int(token.INT),
		},
		{
			name:      "Float",
			input:     "3.14",
			wantValue: `3.14`,
			wantType:  int(token.FLOAT),
		},
		{
			name:      "Float starting with dot",
			input:     ".5",
			wantValue: `.5`,
			wantType:  int(token.FLOAT),
		},
		{
			name:      "Float ending with dot",
			input:     "5.",
			wantValue: `5.`,
			wantType:  int(token.FLOAT),
		},
		{
			name:      "Large number",
			input:     "9999999999",
			wantValue: `9999999999`,
			wantType:  int(token.INT),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			tok := scanNumber(l)

			if tok.Value != tt.wantValue && tt.wantType != int(token.ILLEGAL) {
				t.Errorf("scanNumber() value = %q, want %q", tok.Value, tt.wantValue)
			}

			if tok.Type != tt.wantType {
				t.Errorf("scanNumber() type = %v, want %v", tok.Type, tt.wantType)
			}
		})
	}
}

func TestScanOperators(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantValue string
		wantType  int
	}{
		{
			name:      "Plus",
			input:     "+",
			wantValue: `+`,
			wantType:  int(token.ADD),
		},
		{
			name:      "Minus",
			input:     "-",
			wantValue: `-`,
			wantType:  int(token.SUB),
		},
		{
			name:      "Multiply",
			input:     "*",
			wantValue: `*`,
			wantType:  int(token.MUL),
		},
		{
			name:      "Power",
			input:     "**",
			wantValue: `**`,
			wantType:  int(TokenPower),
		},
		{
			name:      "Divide",
			input:     "/",
			wantValue: `/`,
			wantType:  int(token.QUO),
		},
		{
			name:      "Modulo",
			input:     "%",
			wantValue: `%`,
			wantType:  int(token.REM),
		},
		{
			name:      "Left Parenthesis",
			input:     "(",
			wantValue: `(`,
			wantType:  int(token.LPAREN),
		},
		{
			name:      "Right Parenthesis",
			input:     ")",
			wantValue: `)`,
			wantType:  int(token.RPAREN),
		},
		{
			name:      "Equal",
			input:     "==",
			wantValue: `==`,
			wantType:  int(token.EQL),
		},
		{
			name:      "Not Equal",
			input:     "!=",
			wantValue: `!=`,
			wantType:  int(token.NEQ),
		},
		{
			name:      "Less Than",
			input:     "<",
			wantValue: `<`,
			wantType:  int(token.LSS),
		},
		{
			name:      "Less Than or Equal",
			input:     "<=",
			wantValue: `<=`,
			wantType:  int(token.LEQ),
		},
		{
			name:      "Greater Than",
			input:     ">",
			wantValue: `>`,
			wantType:  int(token.GTR),
		},
		{
			name:      "Greater Than or Equal",
			input:     ">=",
			wantValue: `>=`,
			wantType:  int(token.GEQ),
		},
		{
			name:      "Semicolon",
			input:     ";",
			wantValue: `;`,
			wantType:  int(token.SEMICOLON),
		},
		{
			name:      "Invalid Operator",
			input:     "@",
			wantValue: "invalid character",
			wantType:  int(token.ILLEGAL),
		},
		{
			name:      "Equals with no second equals",
			input:     "=",
			wantValue: "Expected '=' after '='",
			wantType:  int(token.ILLEGAL),
		},
		{
			name:      "Not with no equals",
			input:     "!",
			wantValue: "Expected '=' after '!'",
			wantType:  int(token.ILLEGAL),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			var tok Token

			// We need to handle the first character differently depending on the operator
			if len(tt.input) > 0 {
				tok = scanOperators(l, tt.input[0])
			}

			if tok.Value != tt.wantValue {
				t.Errorf("scanOperators() value = %q, want %q", tok.Value, tt.wantValue)
			}

			if tok.Type != tt.wantType {
				t.Errorf("scanOperators() type = %v, want %v", tok.Type, tt.wantType)
			}
		})
	}
}
