package sel

func (l *Lexer) scanBalancedLiteral(open, close byte, tokenType TokenType, unterminated string) Token {
	startPos := l.pos
	startLine := l.line
	depth := 0
	inQuote := false

	for l.pos < len(l.input) {
		char := l.input[l.pos]
		if char == '"' && !isEscapedAt(l.input, l.pos) {
			inQuote = !inQuote
		}
		if !inQuote {
			if char == open {
				depth++
			}
			if char == close {
				depth--
				l.advance()
				if depth == 0 {
					return Token{Type: tokenType, Value: l.input[startPos:l.pos], Pos: startPos, Line: startLine}
				}
				continue
			}
		}
		l.advance()
	}

	return Token{Type: TokenError, Value: unterminated, Pos: startPos, Line: startLine}
}

func isEscapedAt(input string, pos int) bool {
	backslashes := 0
	for i := pos - 1; i >= 0 && input[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}
