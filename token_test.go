package sel

import (
	"fmt"
	"go/token"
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
				Type:  int(token.ILLEGAL),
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
				Type:  int(token.EOF),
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
				Type:  int(token.INT),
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

			if tt.token.Type != int(token.ILLEGAL) && tt.token.Type != int(token.EOF) {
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
		tokenType int
		want      string
	}{
		{
			name:      "Error token type",
			tokenType: int(token.ILLEGAL),
			want:      "ERROR",
		},
		{
			name:      "EOF token type",
			tokenType: int(token.EOF),
			want:      "EOF",
		},
		{
			name:      "Integer token type",
			tokenType: int(token.INT),
			want:      "INTEGER",
		},
		{
			name:      "Float token type",
			tokenType: int(token.FLOAT),
			want:      "FLOAT",
		},
		{
			name:      "String token type",
			tokenType: int(token.STRING),
			want:      "STRING",
		},
		{
			name:      "Variable token type",
			tokenType: int(TokenVariable),
			want:      "VARIABLE",
		},
		{
			name:      "Right parenthesis token type",
			tokenType: int(token.RPAREN),
			want:      "RIGHTPAREN",
		},
		{
			name:      "Left parenthesis token type",
			tokenType: int(token.LPAREN),
			want:      "LEFTPAREN",
		},
		{
			name:      "Plus token type",
			tokenType: int(token.ADD),
			want:      "PLUS",
		},
		{
			name:      "Minus token type",
			tokenType: int(token.SUB),
			want:      "MINUS",
		},
		{
			name:      "Multiply token type",
			tokenType: int(token.MUL),
			want:      "MULTIPLY",
		},
		{
			name:      "Power token type",
			tokenType: int(TokenPower),
			want:      "POWER",
		},
		{
			name:      "Divide token type",
			tokenType: int(token.QUO),
			want:      "DIVIDE",
		},
		{
			name:      "Modulo token type",
			tokenType: int(token.REM),
			want:      "MODULO",
		},
		{
			name:      "Semicolon token type",
			tokenType: int(token.SEMICOLON),
			want:      "SEMICOLON",
		},
		{
			name:      "Equal token type",
			tokenType: int(token.EQL),
			want:      "EQUAL",
		},
		{
			name:      "Not equal token type",
			tokenType: int(token.NEQ),
			want:      "NOTEQUAL",
		},
		{
			name:      "Less than token type",
			tokenType: int(token.LSS),
			want:      "LESSTHAN",
		},
		{
			name:      "Less than or equal token type",
			tokenType: int(token.LEQ),
			want:      "LESSTHANOREQUAL",
		},
		{
			name:      "Greater than token type",
			tokenType: int(token.GTR),
			want:      "GREATERTHAN",
		},
		{
			name:      "Greater than or equal token type",
			tokenType: int(token.GEQ),
			want:      "GREATERTHANOREQUAL",
		},
		{
			name:      "Unknown token type",
			tokenType: 999,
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
