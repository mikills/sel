package sel

import (
	"errors"
	"go/token"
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
	case int(token.EQL), int(token.NEQ), int(token.LSS), int(token.LEQ), int(token.GTR), int(token.GEQ):
		return COMPARISON
	case int(token.ADD), int(token.SUB):
		return SUM
	case int(token.MUL), int(token.QUO), int(token.REM):
		return PRODUCT
	case int(token.LPAREN):
		return PAREN

	default:
		return LOWEST
	}
}
