package sel

import (
	"errors"
)

// Precedence levels
const (
	LOWEST      = 0
	CONDITIONAL = 1 // IF-THEN-ELSE
	LOGICAL_OR  = 2 // OR
	LOGICAL_AND = 3 // AND
	COMPARISON  = 4 // ==, !=, <, >, <=, > =
	SUM         = 5 // +, -
	PRODUCT     = 6 // *, /, %
	PREFIX      = 7 // -X, NOT X
	PAREN       = 8 // ( valid expression* )
)

var (
	ErrNoTokens = errors.New("no tokens provided for parser")
)

type Parser struct {
	tokens       []Token
	currentToken Position
	errors       []error
}

// operator precedence (binding power)
func Precedence(tok Token) int {
	switch tok.Type {
	case EQL, NEQ, LSS, LEQ, GTR, GEQ:
		return COMPARISON
	case ADD, SUB:
		return SUM
	case MUL, QUO, REM:
		return PRODUCT
	case LPAREN:
		return PAREN

	default:
		return LOWEST
	}
}
