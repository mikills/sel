package sel

import (
	"fmt"
	"strings"
	"unicode"
)

type lexerScanner func(*Lexer) Token

var byteTokenScanners = map[byte]lexerScanner{
	'"': scanStringToken,
	'[': scanArrayToken,
	'{': scanMapToken,
	'(': scanCurrentOperator,
	')': scanCurrentOperator,
	'+': scanCurrentOperator,
	'-': scanCurrentOperator,
	'*': scanCurrentOperator,
	'/': scanCurrentOperator,
	'%': scanCurrentOperator,
	'!': scanCurrentOperator,
	'<': scanCurrentOperator,
	'>': scanCurrentOperator,
	',': scanCurrentOperator,
	';': scanCurrentOperator,
	'=': scanCurrentOperator,
	':': scanCurrentOperator,
	'}': scanCurrentOperator,
}

func (l *Lexer) scanExpectedIdentifier() Token {
	l.expectIdentifier = false
	if isIdentifierStart(l.input[l.pos]) {
		return l.scanIdentifier()
	}
	return Token{Type: TokenError, Value: "expected identifier after 'var'", Pos: l.start, Line: l.line}
}

func (l *Lexer) scanTokenStartingWith(c byte) Token {
	if scanner, ok := byteTokenScanners[c]; ok {
		return scanner(l)
	}
	if unicode.IsDigit(rune(c)) {
		return l.scanNumberOrDate()
	}
	if unicode.IsLetter(rune(c)) {
		return l.scanIdentifierOrKeyword()
	}

	l.advance()
	return Token{Type: TokenError, Value: fmt.Sprintf("invalid character: %c", c), Pos: l.start, Line: l.line}
}

func scanStringToken(l *Lexer) Token {
	return l.scanString()
}

func scanArrayToken(l *Lexer) Token {
	return l.scanArray()
}

func scanMapToken(l *Lexer) Token {
	return l.scanMap()
}

func scanCurrentOperator(l *Lexer) Token {
	return l.scanOperators(l.input[l.pos])
}

func (l *Lexer) scanIdentifierOrKeyword() Token {
	startPos := l.start
	path, err := l.scanBarePath()
	if err != "" {
		return Token{Type: TokenError, Value: err, Pos: startPos, Line: l.line}
	}

	if token, ok := keywordToken(path, startPos, l.line); ok {
		if token.Type == TokenVarKeyword || token.Type == TokenFnKeyword {
			l.expectIdentifier = true
		}
		return token
	}
	if isBareFunctionCall(path, l.input, l.pos) {
		return Token{Type: TokenFunctionCall, Value: path, Pos: startPos, Line: l.line}
	}
	return Token{Type: TokenVariable, Value: path, Pos: startPos, Line: l.line}
}

func keywordToken(path string, pos, line int) (Token, bool) {
	if strings.Contains(path, ".") {
		return Token{}, false
	}
	token, ok := keywordTokens[strings.ToUpper(path)]
	if !ok {
		return Token{}, false
	}
	token.Pos = pos
	token.Line = line
	return token, true
}

func isBareFunctionCall(path, input string, pos int) bool {
	if strings.Contains(path, ".") {
		return false
	}
	for pos < len(input) && unicode.IsSpace(rune(input[pos])) {
		pos++
	}
	return pos < len(input) && input[pos] == '('
}

func isIdentifierStart(b byte) bool {
	return unicode.IsLetter(rune(b)) || b == '_'
}

func isIdentifierPart(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}
