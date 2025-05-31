package sel

import (
	"fmt"
	"strings"
)

type TokenType int

const (
	TokenTypeError TokenType = iota
	TokenTypeEOF

	TokenTypeInteger
	TokenTypeFloat
	TokenTypeString     // string literal enclosed in double quotes
	TokenTypeVariable   // variable starting with '$', such as '$start_date' or  '$age'
	TokenTypeRightParen // right paranthesis ')'
	TokenTypeLeftParen  // left paranthesis '('

	// Operators
	TokenTypePlus     // '+'
	TokenTypeMinus    // '-'
	TokenTypeMultiply // '*'
	TokenTypePower    // '**'
	TokenTypeDivide   // '/'
	TokenTypeModulo   // '%'

	// Terminators
	TokenTypeSemicolon // ';'

	TokenTypeEqual              // '=='
	TokenTypeNotEqual           // '!='
	TokenTypeLessThan           // '<'
	TokenTypeLessThanOrEqual    // '<='
	TokenTypeGreaterThan        // '>'
	TokenTypeGreaterThanOrEqual // '>='
)

// Position represents the position of a token in the source code
type Position struct {
	Start int // starting position of token in relation to input
	End   int // ending position of token in relation to input
	Line  int // line number where token is found
}

type Token struct {
	Type     TokenType
	Value    string
	Position Position
}

func (t Token) String() string {
	switch t.Type {
	case TokenTypeError:
		// Use red color for error with a pointer to show where the error is
		errorPointer := strings.Repeat(" ", t.Position.Start) + "^" + strings.Repeat("~", max(0, t.Position.End-t.Position.Start-1))
		return fmt.Sprintf("\033[31mError: %s\nLine %d, Position %d-%d:\n%s\n%s\033[0m",
			t.Value,
			t.Position.Line+1, t.Position.Start, t.Position.End,
			errorPointer,
			t.Value)
	case TokenTypeEOF:
		return "EOF"
	}

	// Format token details for normal tokens
	return fmt.Sprintf("Token{\n\tType: %s\n\tValue: %q\n\tStartPosition: %d\n\tEndPosition: %d\n\tLineNumber: %d\n}",
		t.Type,
		t.Value,
		t.Position.Start,
		t.Position.End,
		t.Position.Line+1)
}

func (t TokenType) String() string {
	switch t {
	case TokenTypeError:
		return "ERROR"
	case TokenTypeEOF:
		return "EOF"
	case TokenTypeInteger:
		return "INTEGER"
	case TokenTypeFloat:
		return "FLOAT"
	case TokenTypeString:
		return "STRING"
	case TokenTypeVariable:
		return "VARIABLE"
	case TokenTypeRightParen:
		return "RIGHTPAREN"
	case TokenTypeLeftParen:
		return "LEFTPAREN"
	case TokenTypePlus:
		return "PLUS"
	case TokenTypeMinus:
		return "MINUS"
	case TokenTypeMultiply:
		return "MULTIPLY"
	case TokenTypePower:
		return "POWER"
	case TokenTypeDivide:
		return "DIVIDE"
	case TokenTypeModulo:
		return "MODULO"
	case TokenTypeSemicolon:
		return "SEMICOLON"
	case TokenTypeEqual:
		return "EQUAL"
	case TokenTypeNotEqual:
		return "NOTEQUAL"
	case TokenTypeLessThan:
		return "LESSTHAN"
	case TokenTypeLessThanOrEqual:
		return "LESSTHANOREQUAL"
	case TokenTypeGreaterThan:
		return "GREATERTHAN"
	case TokenTypeGreaterThanOrEqual:
		return "GREATERTHANOREQUAL"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", t)
	}
}
