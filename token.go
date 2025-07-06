package sel

import (
	"fmt"
	"strings"
)

// TokenType represents the type of a token
type TokenType int

const (
	// Special tokens
	ILLEGAL TokenType = iota
	EOF

	// Literals
	INT    // 123
	FLOAT  // 3.14
	STRING // "hello"
	IDENT  // identifier

	// Operators
	ADD // +
	SUB // -
	MUL // *
	QUO // /
	REM // %

	// Comparison operators
	EQL // ==
	NEQ // !=
	LSS // <
	LEQ // <=
	GTR // >
	GEQ // >=

	// Delimiters
	LPAREN    // (
	RPAREN    // )
	SEMICOLON // ;

	// Custom operators
	POWER    // **
	VARIABLE // $variable
)

// Position represents the position of a token in the source code
type Position struct {
	Start int // starting position of token in relation to input
	End   int // ending position of token in relation to input
	Line  int // line number where token is found
}

func defaultPosition() Position {
	return Position{
		Start: 0,
		End:   0,
		Line:  0,
	}
}

// Pos represents a position in the source code
type Pos int

// Token represents a lexical token
type Token struct {
	Type     TokenType
	Value    string
	Position Position
}

func (t Token) String() string {
	switch t.Type {
	case ILLEGAL:
		// Use red color for error with a pointer to show where the error is
		errorPointer := strings.Repeat(" ", t.Position.Start) + "^" + strings.Repeat("~", max(0, t.Position.End-t.Position.Start-1))
		return fmt.Sprintf("\033[31mError: %s\nLine %d, Position %d-%d:\n%s\n%s\033[0m",
			t.Value,
			t.Position.Line+1, t.Position.Start, t.Position.End,
			errorPointer,
			t.Value)
	case EOF:
		return "EOF"
	}

	// Format token details for normal tokens
	return fmt.Sprintf("Token{\n\tType: %s\n\tValue: %q\n\tStartPosition: %d\n\tEndPosition: %d\n\tLineNumber: %d\n}",
		TokenTypeStringer(t.Type),
		t.Value,
		t.Position.Start,
		t.Position.End,
		t.Position.Line+1)
}

// TokenTypeStringer returns a string representation of a token type
func TokenTypeStringer(typ TokenType) string {
	switch typ {
	case ILLEGAL:
		return "ERROR"
	case EOF:
		return "EOF"
	case INT:
		return "INTEGER"
	case FLOAT:
		return "FLOAT"
	case STRING:
		return "STRING"
	case IDENT:
		return "IDENT"
	case RPAREN:
		return "RIGHTPAREN"
	case LPAREN:
		return "LEFTPAREN"
	case ADD:
		return "PLUS"
	case SUB:
		return "MINUS"
	case MUL:
		return "MULTIPLY"
	case QUO:
		return "DIVIDE"
	case REM:
		return "MODULO"
	case SEMICOLON:
		return "SEMICOLON"
	case EQL:
		return "EQUAL"
	case NEQ:
		return "NOTEQUAL"
	case LSS:
		return "LESSTHAN"
	case LEQ:
		return "LESSTHANOREQUAL"
	case GTR:
		return "GREATERTHAN"
	case GEQ:
		return "GREATERTHANOREQUAL"
	case POWER:
		return "POWER"
	case VARIABLE:
		return "VARIABLE"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", typ)
	}
}
