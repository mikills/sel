package sel

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type TokenType int

const (
	TokenError TokenType = iota
	TokenEOF

	TokenNumber
	TokenString     // string literal enclosed in double quotes
	TokenVariable   // variable path, such as start_date or user.age
	TokenRightParen // right paranthesis ')'
	TokenLeftParen  // left paranthesis '('

	TokenPlus     // '+'
	TokenMinus    // '-'
	TokenMultiply // '*'
	TokenDivide   // '/'
	TokenModulo   // '%'

	TokenThen // 'THEN'
	TokenIf   // 'IF'
	TokenElse // 'ELSE'
	TokenAnd  // 'AND'
	TokenOr   // 'OR'
	TokenNot  // 'NOT'

	TokenEqual              // '=='
	TokenNotEqual           // '!='
	TokenLessThan           // '<'
	TokenLessThanOrEqual    // '<='
	TokenGreaterThan        // '>'
	TokenGreaterThanOrEqual // '>='

	TokenTrue  // TRUE or true
	TokenFalse // FALSE or false

	TokenArray        // [1,2, 3]  or ["hello", "world"]
	TokenComma        // ,
	TokenRightBracket // ]
	TokenLeftBracket  // [
	TokenWhiteSpace   // whitespace
	TokenDot          // .

	TokenFunctionCall // function call, such as round(...)
	TokenDate         // date literal strictly in 'YYYY-MM-DD' format

	TokenMap        // {key: value, ...}
	TokenColon      // :
	TokenLeftBrace  // {
	TokenRightBrace // }

	TokenSemicolon  // ;
	TokenVarKeyword // For 'var'
	TokenFnKeyword  // For 'fn'
	TokenAssignment // For = in variable and function definitions
)

type Token struct {
	Type  TokenType
	Value string
	Pos   int // starting position in of token in relation to input
	Line  int // line number where token is found
}

type VerifierFunc func(rune) bool

type Lexer struct {
	input string
	pos   int // current position in input
	start int // start position of current token
	line  int // current line number + 1 (consider new lines seen)
	atEOF bool

	expectIdentifier  bool
	declaredVariables map[string]bool
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:             input,
		pos:               0,
		start:             0,
		line:              0,
		atEOF:             len(input) == 0,
		expectIdentifier:  false,
		declaredVariables: make(map[string]bool),
	}
}

func (l *Lexer) Lex() ([]Token, error) {
	l.reset()
	tokens := make([]Token, 0, 64)

	for {
		token := l.GetNextToken()
		if token.Type == TokenError {
			line, column := lineColumnAt(l.input, token.Pos)
			return tokens, DiagnosticError{
				Code:       CodeSyntaxError,
				Message:    token.Value,
				Pos:        token.Pos,
				Line:       line,
				Column:     column,
				Unexpected: token.Value,
				Expected:   "valid SEL token",
			}
		}

		tokens = append(tokens, token)
		if token.Type == TokenEOF {
			return tokens, nil
		}
	}

}

// returns next rune in input and advances the position
func (l *Lexer) advance() rune {
	if l.pos >= len(l.input) {
		l.atEOF = true
		return rune(TokenEOF)
	}

	r, width := utf8.DecodeRuneInString(l.input[l.pos:])
	l.pos += width

	if r == '\n' {
		l.line++
	}

	return r
}

func (l *Lexer) skipWhiteSpace() {
	for l.pos < len(l.input) {
		r := rune(l.input[l.pos])
		if !unicode.IsSpace(r) {
			return
		}
		if r == '\n' {
			l.line++
		}
		l.pos++
	}
	l.atEOF = true
}

func (l *Lexer) reset() {
	l.pos = 0
	l.start = 0
	l.line = 0
	l.atEOF = len(l.input) == 0
	l.expectIdentifier = false
	l.declaredVariables = make(map[string]bool, 16)
}

func (l *Lexer) GetNextToken() Token {
	l.skipWhiteSpace()
	l.start = l.pos

	if l.reachedEOF() {
		l.expectIdentifier = false
		return Token{Type: TokenEOF, Pos: l.start, Line: l.line}
	}
	if l.expectIdentifier {
		return l.scanExpectedIdentifier()
	}
	return l.scanTokenStartingWith(l.input[l.pos])
}

// scanString scans a string literal enclosed in double quotes.
func (l *Lexer) scanString() Token {
	l.advance() // consume opening quote
	var str strings.Builder

	for l.pos < len(l.input) && l.input[l.pos] != '"' {
		l.appendStringCharacter(&str)
		l.advance()
	}
	if l.pos >= len(l.input) {
		return Token{Type: TokenError, Value: "Unterminated string literal", Pos: l.start, Line: l.line}
	}

	l.advance() // consume closing quote
	return Token{Type: TokenString, Value: str.String(), Pos: l.start, Line: l.line}
}

var stringEscapes = map[byte]byte{
	'n':  '\n',
	't':  '\t',
	'r':  '\r',
	'"':  '"',
	'\\': '\\',
}

func (l *Lexer) appendStringCharacter(str *strings.Builder) {
	if l.input[l.pos] == '\\' && l.pos+1 < len(l.input) {
		l.advance()
		if escaped, ok := stringEscapes[l.input[l.pos]]; ok {
			str.WriteByte(escaped)
			return
		}
	}

	str.WriteByte(l.input[l.pos])
	if l.input[l.pos] == '\n' {
		l.line++
	}
}

func updateDotState(char byte, lastWasDot *bool) string {
	if char != '.' {
		*lastWasDot = false
		return ""
	}
	if *lastWasDot {
		return "invalid variable name: consecutive dots not allowed"
	}
	*lastWasDot = true
	return ""
}

func (l *Lexer) scanNumber() Token {
	var num strings.Builder

	// scan the integer part
	for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
		num.WriteByte(l.input[l.pos])
		l.advance()
	}

	// check for a decimal point
	if l.pos < len(l.input) && l.input[l.pos] == '.' {
		num.WriteByte('.')
		l.advance()

		// scan the fractional part
		for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
			num.WriteByte(l.input[l.pos])
			l.advance()
		}
	}

	return Token{
		Type:  TokenNumber,
		Value: num.String(),
		Pos:   l.start,
		Line:  l.line,
	}
}

var keywordTokens = map[string]Token{
	"THEN":  {Type: TokenThen, Value: "THEN"},
	"IF":    {Type: TokenIf, Value: "IF"},
	"ELSE":  {Type: TokenElse, Value: "ELSE"},
	"AND":   {Type: TokenAnd, Value: "AND"},
	"OR":    {Type: TokenOr, Value: "OR"},
	"NOT":   {Type: TokenNot, Value: "NOT"},
	"TRUE":  {Type: TokenTrue, Value: "TRUE"},
	"FALSE": {Type: TokenFalse, Value: "FALSE"},
	"VAR":   {Type: TokenVarKeyword, Value: "var"},
	"FN":    {Type: TokenFnKeyword, Value: "fn"},
}

var singleCharTokens = map[byte]Token{
	'(': {Type: TokenLeftParen, Value: "("},
	')': {Type: TokenRightParen, Value: ")"},
	',': {Type: TokenComma, Value: ","},
	';': {Type: TokenSemicolon, Value: ";"},
	'{': {Type: TokenLeftBrace, Value: "{"},
	'}': {Type: TokenRightBrace, Value: "}"},
	':': {Type: TokenColon, Value: ":"},
	'+': {Type: TokenPlus, Value: "+"},
	'-': {Type: TokenMinus, Value: "-"},
	'*': {Type: TokenMultiply, Value: "*"},
	'/': {Type: TokenDivide, Value: "/"},
	'%': {Type: TokenModulo, Value: "%"},
}

func (l *Lexer) scanOperators(c byte) Token {
	if token, ok := singleCharTokens[c]; ok {
		l.advance()
		token.Pos = l.start
		token.Line = l.line
		return token
	}

	switch c {
	case '=':
		return l.scanEqualsOperator()
	case '!':
		return l.scanRequiredEqualsOperator(TokenNotEqual, "!=", "Expected '=' after '!'")
	case '<':
		return l.scanOptionalEqualsOperator(TokenLessThan, "<", TokenLessThanOrEqual, "<=")
	case '>':
		return l.scanOptionalEqualsOperator(TokenGreaterThan, ">", TokenGreaterThanOrEqual, ">=")
	default:
		return Token{Type: TokenError, Value: "invalid character", Pos: l.start, Line: l.line}
	}
}

func (l *Lexer) scanEqualsOperator() Token {
	return l.scanOptionalEqualsOperator(TokenAssignment, "=", TokenEqual, "==")
}

func (l *Lexer) scanRequiredEqualsOperator(tokenType TokenType, value, message string) Token {
	l.advance()
	if l.pos < len(l.input) && l.input[l.pos] == '=' {
		l.advance()
		return Token{Type: tokenType, Value: value, Pos: l.start, Line: l.line}
	}
	return Token{Type: TokenError, Value: message, Pos: l.start, Line: l.line}
}

func (l *Lexer) scanOptionalEqualsOperator(
	singleType TokenType,
	singleValue string,
	equalsType TokenType,
	equalsValue string,
) Token {
	l.advance()
	if l.pos < len(l.input) && l.input[l.pos] == '=' {
		l.advance()
		return Token{Type: equalsType, Value: equalsValue, Pos: l.start, Line: l.line}
	}
	return Token{Type: singleType, Value: singleValue, Pos: l.start, Line: l.line}
}

func (l *Lexer) scanDate() Token {
	startPos := l.pos
	dateStr := l.input[l.pos : l.pos+10]

	_, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return Token{
			Type:  TokenError,
			Value: fmt.Sprintf("invalid date: %s", err),
			Pos:   startPos,
			Line:  l.line,
		}
	}

	l.pos += 10 // static 10 char advancement for dates

	return Token{
		Type:  TokenDate,
		Value: dateStr,
		Pos:   startPos,
		Line:  l.line,
	}
}

func (l *Lexer) scanIdentifier() Token {
	var identifier strings.Builder
	startPos := l.pos

	// First character must be a letter or underscore
	if !unicode.IsLetter(rune(l.input[l.pos])) && l.input[l.pos] != '_' {
		return Token{
			Type:  TokenError,
			Value: "invalid identifier: must start with letter or underscore",
			Pos:   startPos,
			Line:  l.line,
		}
	}

	// Add first character
	identifier.WriteByte(l.input[l.pos])
	l.advance()

	// Remaining characters can be letters, digits, or underscores
	for l.pos < len(l.input) {
		r := rune(l.input[l.pos])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		identifier.WriteRune(r)
		l.advance()
	}

	varName := identifier.String()
	l.declaredVariables[varName] = true

	return Token{
		Type:  TokenVariable,
		Value: varName,
		Pos:   startPos,
		Line:  l.line,
	}
}

func (l *Lexer) isDatePattern() bool {
	if l.pos+dateLengthYMD > len(l.input) {
		return false
	}
	for offset := range dateLengthYMD {
		char := l.input[l.pos+offset]
		if offset == dateDelim1 || offset == dateDelim2 {
			if char != '-' {
				return false
			}
			continue
		}
		if !isDigit(char) {
			return false
		}
	}
	return true
}

// avoid full asci check
func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

var tokenTypeNames = map[TokenType]string{
	TokenError:              "TokenError",
	TokenEOF:                "TokenEOF",
	TokenNumber:             "TokenNumber",
	TokenString:             "TokenString",
	TokenVariable:           "TokenVariable",
	TokenRightParen:         "TokenRightParen",
	TokenLeftParen:          "TokenLeftParen",
	TokenPlus:               "TokenPlus",
	TokenMinus:              "TokenMinus",
	TokenMultiply:           "TokenMultiply",
	TokenDivide:             "TokenDivide",
	TokenModulo:             "TokenModulo",
	TokenThen:               "TokenThen",
	TokenIf:                 "TokenIf",
	TokenElse:               "TokenElse",
	TokenAnd:                "TokenAnd",
	TokenOr:                 "TokenOr",
	TokenNot:                "TokenNot",
	TokenEqual:              "TokenEqual",
	TokenNotEqual:           "TokenNotEqual",
	TokenLessThan:           "TokenLessThan",
	TokenLessThanOrEqual:    "TokenLessThanOrEqual",
	TokenGreaterThan:        "TokenGreaterThan",
	TokenGreaterThanOrEqual: "TokenGreaterThanOrEqual",
	TokenTrue:               "TokenTrue",
	TokenFalse:              "TokenFalse",
	TokenArray:              "TokenArray",
	TokenDot:                "TokenDot",
	TokenComma:              "TokenComma",
	TokenRightBracket:       "TokenRightBracket",
	TokenLeftBracket:        "TokenLeftBracket",
	TokenWhiteSpace:         "TokenWhiteSpace",
	TokenFunctionCall:       "TokenFunctionCall",
	TokenDate:               "TokenDate",
	TokenMap:                "TokenMap",
	TokenLeftBrace:          "TokenLeftBrace",
	TokenRightBrace:         "TokenRightBrace",
	TokenColon:              "TokenColon",
	TokenSemicolon:          "TokenSemicolon",
	TokenVarKeyword:         "TokenVarKeyword",
	TokenFnKeyword:          "TokenFnKeyword",
	TokenAssignment:         "TokenAssignment",
}

func (t TokenType) String() string {
	if name, ok := tokenTypeNames[t]; ok {
		return name
	}
	return "UnknownToken"
}

var operatorSymbols = map[TokenType]string{
	TokenPlus:               "+",
	TokenMinus:              "-",
	TokenMultiply:           "*",
	TokenDivide:             "/",
	TokenModulo:             "%",
	TokenEqual:              "==",
	TokenNotEqual:           "!=",
	TokenLessThan:           "<",
	TokenLessThanOrEqual:    "<=",
	TokenGreaterThan:        ">",
	TokenGreaterThanOrEqual: ">=",
	TokenAnd:                "AND",
	TokenOr:                 "OR",
}

func getOperatorSymbol(tp TokenType) string {
	if symbol, ok := operatorSymbols[tp]; ok {
		return symbol
	}
	return "invalid operator type"
}
