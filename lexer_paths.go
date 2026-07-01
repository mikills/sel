package sel

import "strings"

func (l *Lexer) reachedEOF() bool {
	return l.atEOF || l.pos >= len(l.input)
}

func (l *Lexer) scanNumberOrDate() Token {
	if l.isDatePattern() {
		return l.scanDate()
	}
	return l.scanNumber()
}

func (l *Lexer) scanBarePath() (string, string) {
	var path strings.Builder
	lastWasDot := false

	for l.pos < len(l.input) {
		char := l.input[l.pos]
		if !isBarePathPart(char) {
			break
		}
		if err := updateDotState(char, &lastWasDot); err != "" {
			return "", err
		}
		path.WriteByte(char)
		l.advance()
	}

	if lastWasDot {
		return "", "invalid path: cannot end with a dot"
	}
	return path.String(), ""
}

func isBarePathPart(char byte) bool {
	return isIdentifierPart(rune(char)) || char == '.'
}
