package sel

import (
	"go/token"
	"reflect"
	"testing"
)

func TestLexer_Lex(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantTokens  []int
		expectError bool
	}{
		{
			name:        "Empty input",
			input:       "",
			wantTokens:  []int{int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Single integer",
			input:       "42",
			wantTokens:  []int{int(token.INT), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Single float",
			input:       "3.14",
			wantTokens:  []int{int(token.FLOAT), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Simple addition",
			input:       "1 + 2",
			wantTokens:  []int{int(token.INT), int(token.ADD), int(token.INT), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Complex expression",
			input:       "1 + 2 * (3 - 4)",
			wantTokens:  []int{int(token.INT), int(token.ADD), int(token.INT), int(token.MUL), int(token.LPAREN), int(token.INT), int(token.SUB), int(token.INT), int(token.RPAREN), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "String literal",
			input:       `"hello world"`,
			wantTokens:  []int{int(token.STRING), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Comparison operators",
			input:       "1 == 2 != 3 < 4 <= 5 > 6 >= 7",
			wantTokens:  []int{int(token.INT), int(token.EQL), int(token.INT), int(token.NEQ), int(token.INT), int(token.LSS), int(token.INT), int(token.LEQ), int(token.INT), int(token.GTR), int(token.INT), int(token.GEQ), int(token.INT), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Power operator",
			input:       "2 ** 3",
			wantTokens:  []int{int(token.INT), int(TokenPower), int(token.INT), int(token.EOF)},
			expectError: false,
		},
		{
			name:        "Invalid token",
			input:       "1 @ 2",
			expectError: true,
		},
		{
			name:       "String hiding chars token",
			input:      `1 "@" 2`,
			wantTokens: []int{int(token.INT), int(token.STRING), int(token.INT), int(token.EOF)},
		},
		{
			name:        "Unterminated string",
			input:       `"hello`,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			tokens, err := l.Lex()

			// Check if error expectation matches
			if (err != nil) != tt.expectError {
				t.Errorf("Lex() error = %v, expectError = %v", err, tt.expectError)
				return
			}

			// If expecting no error, check token types
			if !tt.expectError {
				tokenTypes := make([]int, len(tokens))
				for i, token := range tokens {
					tokenTypes[i] = token.Type
				}

				if !reflect.DeepEqual(tokenTypes, tt.wantTokens) {
					t.Errorf("Lex() token types = %v, want %v", tokenTypes, tt.wantTokens)
				}
			}
		})
	}
}

func TestLexer_GetNextToken(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantToken int
	}{
		{
			name:      "Empty input",
			input:     "",
			wantToken: int(token.EOF),
		},
		{
			name:      "Complex input",
			input:     "1 + 2",
			wantToken: int(token.INT),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			token := l.GetNextToken()

			if token.Type != tt.wantToken {
				t.Errorf("GetNextToken() token type = %v, want %v", token.Type, tt.wantToken)
			}
		})
	}
}

func TestLexer_String(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Empty input",
			input: "",
			want: `[
		{"Type": "EOF", "Value": "", "Position": 0, "Line": 0}
]`,
		},
		{
			name:  "Simple input",
			input: "1 + 2",
			want: `[
		{"Type": "INTEGER", "Value": "1", "Position": 0, "Line": 0},
		{"Type": "PLUS", "Value": "+", "Position": 2, "Line": 0},
		{"Type": "INTEGER", "Value": "2", "Position": 4, "Line": 0},
		{"Type": "EOF", "Value": "", "Position": 5, "Line": 0}
]`,
		},
		{
			name:  "Complex input",
			input: "1 + 2 * (3 - 4)",
			want: `[
		{"Type": "INTEGER", "Value": "1", "Position": 0, "Line": 0},
		{"Type": "PLUS", "Value": "+", "Position": 2, "Line": 0},
		{"Type": "INTEGER", "Value": "2", "Position": 4, "Line": 0},
		{"Type": "MULTIPLY", "Value": "*", "Position": 6, "Line": 0},
		{"Type": "LEFTPAREN", "Value": "(", "Position": 8, "Line": 0},
		{"Type": "INTEGER", "Value": "3", "Position": 9, "Line": 0},
		{"Type": "MINUS", "Value": "-", "Position": 11, "Line": 0},
		{"Type": "INTEGER", "Value": "4", "Position": 13, "Line": 0},
		{"Type": "RIGHTPAREN", "Value": ")", "Position": 14, "Line": 0},
		{"Type": "EOF", "Value": "", "Position": 15, "Line": 0}
]`,
		},
		{
			name:  "Multi-line input",
			input: "1 + 2\n3 * 4",
			want: `[
		{"Type": "INTEGER", "Value": "1", "Position": 0, "Line": 0},
		{"Type": "PLUS", "Value": "+", "Position": 2, "Line": 0},
		{"Type": "INTEGER", "Value": "2", "Position": 4, "Line": 0},
		{"Type": "INTEGER", "Value": "3", "Position": 6, "Line": 1},
		{"Type": "MULTIPLY", "Value": "*", "Position": 8, "Line": 1},
		{"Type": "INTEGER", "Value": "4", "Position": 10, "Line": 1},
		{"Type": "EOF", "Value": "", "Position": 11, "Line": 1}
]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := NewLexer(tt.input)
			result := l.String()

			// Verify the exact string output
			if result != tt.want {
				t.Errorf("String() =\n%s\nwant:\n%s", result, tt.want)
			}

			// Test idempotence - calling String() twice should give the same result
			secondResult := l.String()
			if result != secondResult {
				t.Errorf("String() is not idempotent.\nFirst call: %v\nSecond call: %v", result, secondResult)
			}
		})
	}
}
