package sel

import (
	"fmt"
	"strings"
	"testing"
)

func TestToken_String(t *testing.T) {
	tests := []struct {
		name       string
		token      Token
		wantPrefix string
		wantSuffix string
	}{
		{
			name: "Error token",
			token: Token{
				Type:  ILLEGAL,
				Value: "test error",
				Position: Position{
					Start: 0,
					End:   10,
					Line:  1,
				},
			},
			wantPrefix: "\033[31mError: test error",
			wantSuffix: "\033[0m",
		},
		{
			name: "EOF token",
			token: Token{
				Type:  EOF,
				Value: "",
				Position: Position{
					Start: 10,
					End:   10,
					Line:  1,
				},
			},
			wantPrefix: "EOF",
			wantSuffix: "EOF", // Same as prefix for exact matching
		},
		{
			name: "Integer token",
			token: Token{
				Type:  INT,
				Value: "42",
				Position: Position{
					Start: 5,
					End:   7,
					Line:  2,
				},
			},
			wantPrefix: "Token{\n\tType: INTEGER",
			wantSuffix: "LineNumber: 3\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.token.String()

			// Check that output contains expected prefix and suffix
			if !strings.HasPrefix(got, tt.wantPrefix) {
				t.Errorf("Token.String() doesn't have expected prefix.\nGot: %v\nWant prefix: %v", got, tt.wantPrefix)
			}

			if !strings.HasSuffix(got, tt.wantSuffix) {
				t.Errorf("Token.String() doesn't have expected suffix.\nGot: %v\nWant suffix: %v", got, tt.wantSuffix)
			}

			if tt.token.Type != ILLEGAL && tt.token.Type != EOF {
				if !strings.Contains(got, fmt.Sprintf("Value: %q", tt.token.Value)) {
					t.Errorf("Token.String() doesn't contain the expected value. Got: %v", got)
				}

				if !strings.Contains(got, fmt.Sprintf("StartPosition: %d", tt.token.Position.Start)) {
					t.Errorf("Token.String() doesn't contain the expected start position. Got: %v", got)
				}

				if !strings.Contains(got, fmt.Sprintf("EndPosition: %d", tt.token.Position.End)) {
					t.Errorf("Token.String() doesn't contain the expected end position. Got: %v", got)
				}
			}
		})
	}
}

func TestTokenType_String(t *testing.T) {
	tests := []struct {
		name      string
		tokenType TokenType
		want      string
	}{
		{
			name:      "Error token type",
			tokenType: ILLEGAL,
			want:      "ERROR",
		},
		{
			name:      "EOF token type",
			tokenType: EOF,
			want:      "EOF",
		},
		{
			name:      "Integer token type",
			tokenType: INT,
			want:      "INTEGER",
		},
		{
			name:      "Float token type",
			tokenType: FLOAT,
			want:      "FLOAT",
		},
		{
			name:      "String token type",
			tokenType: STRING,
			want:      "STRING",
		},
		{
			name:      "Variable token type",
			tokenType: VARIABLE,
			want:      "VARIABLE",
		},
		{
			name:      "Ident token type",
			tokenType: IDENT,
			want:      "IDENT",
		},
		{
			name:      "Right parenthesis token type",
			tokenType: RPAREN,
			want:      "RIGHTPAREN",
		},
		{
			name:      "Left parenthesis token type",
			tokenType: LPAREN,
			want:      "LEFTPAREN",
		},
		{
			name:      "Plus token type",
			tokenType: ADD,
			want:      "PLUS",
		},
		{
			name:      "Minus token type",
			tokenType: SUB,
			want:      "MINUS",
		},
		{
			name:      "Multiply token type",
			tokenType: MUL,
			want:      "MULTIPLY",
		},
		{
			name:      "Power token type",
			tokenType: POWER,
			want:      "POWER",
		},
		{
			name:      "Divide token type",
			tokenType: QUO,
			want:      "DIVIDE",
		},
		{
			name:      "Modulo token type",
			tokenType: REM,
			want:      "MODULO",
		},
		{
			name:      "Semicolon token type",
			tokenType: SEMICOLON,
			want:      "SEMICOLON",
		},
		{
			name:      "Equal token type",
			tokenType: EQL,
			want:      "EQUAL",
		},
		{
			name:      "Not equal token type",
			tokenType: NEQ,
			want:      "NOTEQUAL",
		},
		{
			name:      "Less than token type",
			tokenType: LSS,
			want:      "LESSTHAN",
		},
		{
			name:      "Less than or equal token type",
			tokenType: LEQ,
			want:      "LESSTHANOREQUAL",
		},
		{
			name:      "Greater than token type",
			tokenType: GTR,
			want:      "GREATERTHAN",
		},
		{
			name:      "Greater than or equal token type",
			tokenType: GEQ,
			want:      "GREATERTHANOREQUAL",
		},
		{
			name:      "Unknown token type",
			tokenType: TokenType(999),
			want:      fmt.Sprintf("UNKNOWN(%d)", 999),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TokenTypeStringer(tt.tokenType)
			if got != tt.want {
				t.Errorf("TokenTypeStringer() = %v, want %v", got, tt.want)
			}
		})
	}
}
