package sel

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type LexingError struct {
	Token
	Err error
}

func (e *LexingError) Error() string {
	return fmt.Sprintf("Error: %s at line %d, position %d: %s", e.Err.Error(), e.Position.Line+1, e.Position.Start, e.Value)
}

type Lexer struct {
	input          string
	position       Position // current position in input
	currTokenStart int      // start position of current token
	atEOF          bool
	width          int // width of last rune read

	expectIdentifier  bool
	declaredVariables map[string]Token // set of declared variables
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:             input,
		position:          Position{Start: 0, End: 0, Line: 0},
		currTokenStart:    0,
		atEOF:             len(input) == 0,
		expectIdentifier:  false,
		declaredVariables: make(map[string]Token),
	}
}

func (l *Lexer) Lex() ([]Token, error) {
	l.reset()
	tokens := make([]Token, 0, 64)

	for {
		tok := l.GetNextToken()
		if tok.Type == ILLEGAL {
			return tokens, fmt.Errorf(`lexing error: %s at position [%d]`, tok.Value, tok.Position.Start)
		}

		tokens = append(tokens, tok)
		if tok.Type == EOF {
			return tokens, nil
		}
	}
}

func (l *Lexer) advance() rune {
	if l.position.Start >= len(l.input) {
		l.atEOF = true
		l.width = 0
		return rune(EOF)
	}

	r, width := utf8.DecodeRuneInString(l.input[l.position.Start:])
	l.width = width
	l.position.Start += width
	l.position.End = l.position.Start

	if r == '\n' {
		l.position.Line++
	}

	return r
}

func (l *Lexer) backup() {
	if l.width == 0 || l.position.Start < l.width {
		return
	}

	l.position.Start -= l.width
	l.position.End = l.position.Start

	if r, _ := utf8.DecodeRuneInString(l.input[l.position.Start:]); r == '\n' {
		l.position.Line--
	}
}

func (l *Lexer) accept(input string) bool {
	if l.position.Start+len(input) > len(l.input) {
		return false
	}

	if strings.IndexRune(input, l.advance()) >= 0 {
		return true
	}

	for i := 0; i < len(input); i++ {
		if l.input[l.position.Start+i] != input[i] {
			return false
		}
	}

	l.position.Start += len(input)
	l.position.End = l.position.Start
	return true
}

func (l *Lexer) skipWhiteSpace() {
	for l.position.Start < len(l.input) {
		r := rune(l.input[l.position.Start])
		if !unicode.IsSpace(r) {
			return
		}
		if r == '\n' {
			l.position.Line++
		}
		l.position.Start++
	}
	l.position.End = l.position.Start
	l.atEOF = true
}

func (l *Lexer) reset() {
	l.position = Position{Start: 0, End: 0, Line: 0}
	l.currTokenStart = 0
	l.width = 0
	l.atEOF = len(l.input) == 0
	l.expectIdentifier = false
	l.declaredVariables = make(map[string]Token, 4)
}

func (l *Lexer) GetNextToken() Token {
	l.skipWhiteSpace()

	l.currTokenStart = l.position.Start

	if l.atEOF || l.position.Start >= len(l.input) {
		l.expectIdentifier = false
		return Token{
			Type: EOF,
			Position: Position{
				Start: l.currTokenStart,
				End:   l.position.Start,
				Line:  l.position.Line,
			},
		}
	}

	c := l.input[l.position.Start]

	if c == '"' {
		return scanString(l)
	}

	if unicode.IsDigit(rune(c)) {
		return scanNumber(l)
	}

	if c == '$' || unicode.IsLetter(rune(c)) || c == '_' {
		return l.scanIdent()
	}

	switch c {
	case '(', ')', '+', '-', '*', '/', '%', '!', '<', '>', ',', ';':
		return scanOperators(l, c)
	case '=':
		l.advance()
		if l.position.Start < len(l.input) && l.input[l.position.Start] == '=' {
			l.advance()
			return Token{Type: EQL, Value: `==`, Position: Position{Start: l.currTokenStart, End: l.position.Start, Line: l.position.Line}}
		}
	}

	l.advance()
	return Token{
		Type:  ILLEGAL,
		Value: fmt.Sprintf(`invalid character: %c`, c),
		Position: Position{
			Start: l.currTokenStart,
			End:   l.position.Start,
			Line:  l.position.Line,
		},
	}
}

// String implements [fmt.Stringer] interface
func (l *Lexer) String() string {
	tokens, err := l.Lex()
	if err != nil {
		return fmt.Sprintf("[Error: %s]", err)
	}

	var sb strings.Builder
	sb.WriteString("[\n")

	for i, token := range tokens {
		if i > 0 {
			sb.WriteString(",\n")
		}
		sb.WriteString(
			fmt.Sprintf(
				`		{"Type": "%s", "Value": "%s", "Position": %d, "Line": %d}`,
				TokenTypeStringer(token.Type), token.Value, token.Position.Start, token.Position.Line),
		)
	}

	sb.WriteString("\n]")
	return sb.String()
}
