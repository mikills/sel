package sel

func (l *Lexer) scanArray() Token {
	return l.scanBalancedLiteral('[', ']', TokenArray, "unterminated array literal")
}
