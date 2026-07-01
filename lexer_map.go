package sel

func (l *Lexer) scanMap() Token {
	return l.scanBalancedLiteral('{', '}', TokenMap, "unterminated map literal")
}
