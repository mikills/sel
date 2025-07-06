package sel

import (
	"fmt"
	"go/token"
	"strings"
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

// Custom tokens start at a reserved range to avoid collision with go/token.Token
const CustomTokenStart = 1000

const (
	TokenPower    = CustomTokenStart + iota // '**'
	TokenVariable                           // variable starting with '$'
	// Add more custom tokens here as needed
)

type Token struct {
	// Type is either a go/token.Token or a CustomToken (cast to int)
	Type     int
	Value    string
	Position Position
}

func (t Token) String() string {
	switch t.Type {
	case int(token.ILLEGAL):
		// Use red color for error with a pointer to show where the error is
		errorPointer := strings.Repeat(" ", t.Position.Start) + "^" + strings.Repeat("~", max(0, t.Position.End-t.Position.Start-1))
		return fmt.Sprintf("\033[31mError: %s\nLine %d, Position %d-%d:\n%s\n%s\033[0m",
			t.Value,
			t.Position.Line+1, t.Position.Start, t.Position.End,
			errorPointer,
			t.Value)
	case int(token.EOF):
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

// TokenTypeStringer returns a string for both go/token.Token and custom tokens.
func TokenTypeStringer(typ int) string {
	switch typ {
	case int(token.ILLEGAL):
		return "ERROR"
	case int(token.EOF):
		return "EOF"
	case int(token.INT):
		return "INTEGER"
	case int(token.FLOAT):
		return "FLOAT"
	case int(token.STRING):
		return "STRING"
	case int(token.IDENT):
		return "IDENT"
	case int(token.RPAREN):
		return "RIGHTPAREN"
	case int(token.LPAREN):
		return "LEFTPAREN"
	case int(token.ADD):
		return "PLUS"
	case int(token.SUB):
		return "MINUS"
	case int(token.MUL):
		return "MULTIPLY"
	case int(token.QUO):
		return "DIVIDE"
	case int(token.REM):
		return "MODULO"
	case int(token.SEMICOLON):
		return "SEMICOLON"
	case int(token.EQL):
		return "EQUAL"
	case int(token.NEQ):
		return "NOTEQUAL"
	case int(token.LSS):
		return "LESSTHAN"
	case int(token.LEQ):
		return "LESSTHANOREQUAL"
	case int(token.GTR):
		return "GREATERTHAN"
	case int(token.GEQ):
		return "GREATERTHANOREQUAL"
	case TokenPower:
		return "POWER"
	case TokenVariable:
		return "VARIABLE"
	default:
		return fmt.Sprintf("UNKNOWN(%d)", typ)
	}
}
