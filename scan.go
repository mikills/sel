package sel

import (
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
			Type:  TokenTypeError,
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
		Type:  TokenTypeString,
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

	tokenType := TokenTypeInteger
	if isFloat {
		tokenType = TokenTypeFloat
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
		return Token{Type: TokenTypeLeftParen, Value: `(`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case ')':
		l.advance()
		return Token{Type: TokenTypeRightParen, Value: `)`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '+':
		l.advance()
		return Token{Type: TokenTypePlus, Value: `+`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '-':
		l.advance()
		return Token{Type: TokenTypeMinus, Value: `-`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '*':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '*' {
			l.advance()
			return Token{Type: TokenTypePower, Value: `**`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: TokenTypeMultiply, Value: `*`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '/':
		l.advance()
		return Token{Type: TokenTypeDivide, Value: `/`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '%':
		l.advance()
		return Token{Type: TokenTypeModulo, Value: `%`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '=':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: TokenTypeEqual, Value: `==`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: TokenTypeError, Value: `Expected '=' after '='`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '!':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: TokenTypeNotEqual, Value: `!=`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: TokenTypeError, Value: `Expected '=' after '!'`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '<':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: TokenTypeLessThanOrEqual, Value: `<=`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: TokenTypeLessThan, Value: `<`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case '>':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: TokenTypeGreaterThanOrEqual, Value: `>=`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
		return Token{Type: TokenTypeGreaterThan, Value: `>`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	case ';':
		l.advance()
		return Token{Type: TokenTypeSemicolon, Value: `;`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	default:
		return Token{Type: TokenTypeError, Value: `invalid character`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
	}
}