package sel

import (
	"go/token"
	"strings"
	"unicode"
)

// scanString scans a string literal
func scanString(l *Lexer) Token {
	l.advance() // skip opening quote

	var str strings.Builder

	for l.position.Start < len(l.input) && l.input[l.position.Start] != '"' {
		if l.input[l.position.Start] == '\\' && l.position.Start+1 < len(l.input) {
			l.advance()
			switch l.input[l.position.Start] {
			case 'n':
				str.WriteByte('\n')
			case 't':
				str.WriteByte('\t')
			case 'r':
				str.WriteByte('\r')
			case '"':
				str.WriteByte('"')
			case '\\':
				str.WriteByte('\\')
			default:
				str.WriteByte(l.input[l.position.Start])
			}
		} else {
			str.WriteByte(l.input[l.position.Start])
			// Note: l.line++ is no longer needed here as it's handled in advance()
		}
		l.advance()
	}

	if l.position.Start >= len(l.input) {
		return Token{
			Type:  int(token.ILLEGAL),
			Value: `Unterminated string literal`,
			Position: Position{
				Start: l.currTokenStart,
				End:   l.position.Start,
				Line:  l.position.Line,
			},
		}
	}

	l.advance() // closing quote

	return Token{
		Type:  int(token.STRING),
		Value: str.String(),
		Position: Position{
			Start: l.currTokenStart,
			End:   l.position.Start,
			Line:  l.position.Line,
		},
	}
}

// scanNumber scans a numeric literal (integer or float)
func scanNumber(l *Lexer) Token {
	var num strings.Builder
	isFloat := false

	// Handle numbers that start with a dot (e.g., .5)
	if l.position.Start < len(l.input) && l.input[l.position.Start] == '.' {
		isFloat = true
		num.WriteByte('.')
		l.advance()

		// Must have at least one digit after the dot
		if l.position.Start < len(l.input) && unicode.IsDigit(rune(l.input[l.position.Start])) {
			for l.position.Start < len(l.input) && unicode.IsDigit(rune(l.input[l.position.Start])) {
				num.WriteByte(l.input[l.position.Start])
				l.advance()
			}
		}
	} else {
		// Handle numbers that start with digits
		for l.position.Start < len(l.input) && unicode.IsDigit(rune(l.input[l.position.Start])) {
			num.WriteByte(l.input[l.position.Start])
			l.advance()
		}

		// Check for decimal point
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '.' {
			isFloat = true
			num.WriteByte('.')
			l.advance()

			// Read digits after decimal point
			for l.position.Start < len(l.input) && unicode.IsDigit(rune(l.input[l.position.Start])) {
				num.WriteByte(l.input[l.position.Start])
				l.advance()
			}
		}
	}

	tokenType := int(token.INT)
	if isFloat {
		tokenType = int(token.FLOAT)
	}

	return Token{
		Type:  tokenType,
		Value: num.String(),
		Position: Position{
			Start: l.currTokenStart,
			End:   l.position.Start,
			Line:  l.position.Line,
		},
	}
}

// scanOperators scans operator tokens
func scanOperators(l *Lexer, c byte) Token {
	switch c {
	case '(':
		l.advance()
		return Token{Type: int(token.LPAREN), Value: `(`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case ')':
		l.advance()
		return Token{Type: int(token.RPAREN), Value: `)`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '+':
		l.advance()
		return Token{Type: int(token.ADD), Value: `+`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '-':
		l.advance()
		return Token{Type: int(token.SUB), Value: `-`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '*':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '*' {
			l.advance()
			return Token{Type: int(TokenPower), Value: `**`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: int(token.MUL), Value: `*`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '/':
		l.advance()
		return Token{Type: int(token.QUO), Value: `/`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '%':
		l.advance()
		return Token{Type: int(token.REM), Value: `%`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '=':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: int(token.EQL), Value: `==`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: int(token.ILLEGAL), Value: `Expected '=' after '='`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '!':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: int(token.NEQ), Value: `!=`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: int(token.ILLEGAL), Value: `Expected '=' after '!'`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '<':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: int(token.LEQ), Value: `<=`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: int(token.LSS), Value: `<`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '>':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: int(token.GEQ), Value: `>=`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: int(token.GTR), Value: `>`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case ';':
		l.advance()
		return Token{Type: int(token.SEMICOLON), Value: `;`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	default:
		return Token{Type: int(token.ILLEGAL), Value: `invalid character`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	}
}
