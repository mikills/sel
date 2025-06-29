package sel

import (
	"go/ast"
	"go/token"
	"testing"
)

func TestNewBasicLit(t *testing.T) {
	pos := token.Pos(10)
	lit := NewBasicLit(token.INT, "42", pos)
	if lit.Kind != token.INT || lit.Value != "42" || lit.ValuePos != pos {
		t.Errorf("NewBasicLit failed: got %+v", lit)
	}
}

func TestNewIdent(t *testing.T) {
	pos := token.Pos(20)
	id := NewIdent("foo", pos)
	if id.Name != "foo" || id.NamePos != pos {
		t.Errorf("NewIdent failed: got %+v", id)
	}
}

func TestNewVariableIdent(t *testing.T) {
	pos := token.Pos(30)
	vid := NewVariableIdent("$bar", pos)
	if vid.Name != "$bar" || vid.NamePos != pos || !vid.IsVariable {
		t.Errorf("NewVariableIdent failed: got %+v", vid)
	}
}

func TestNewBinaryExpr(t *testing.T) {
	pos := token.Pos(40)
	x := NewBasicLit(token.INT, "1", pos)
	y := NewBasicLit(token.INT, "2", pos+2)
	bin := NewBinaryExpr(token.ADD, x, y, pos+1)
	if bin.Op != token.ADD || bin.OpPos != pos+1 || bin.X != x || bin.Y != y {
		t.Errorf("NewBinaryExpr failed: got %+v", bin)
	}
}

func TestNewBinaryExprPower(t *testing.T) {
	pos := token.Pos(50)
	x := NewBasicLit(token.INT, "2", pos)
	y := NewBasicLit(token.INT, "8", pos+2)
	bin := NewBinaryExpr(TokenPower, x, y, pos+1)
	if bin.Op != TokenPower || bin.OpPos != pos+1 || bin.X != x || bin.Y != y {
		t.Errorf("NewBinaryExpr (power) failed: got %+v", bin)
	}
}

func TestNewUnaryExpr(t *testing.T) {
	pos := token.Pos(60)
	x := NewBasicLit(token.INT, "5", pos+1)
	un := NewUnaryExpr(token.SUB, x, pos)
	if un.Op != token.SUB || un.OpPos != pos || un.X != x {
		t.Errorf("NewUnaryExpr failed: got %+v", un)
	}
}

func TestNewParenExpr(t *testing.T) {
	lparen := token.Pos(70)
	rparen := token.Pos(80)
	x := NewBasicLit(token.INT, "9", lparen+1)
	paren := NewParenExpr(x, lparen, rparen)
	if paren.Lparen != lparen || paren.Rparen != rparen || paren.X != x {
		t.Errorf("NewParenExpr failed: got %+v", paren)
	}
}

// Additional test: ensure VariableIdent implements ast.Expr
func TestVariableIdentImplementsExpr(t *testing.T) {
	var _ ast.Expr = NewVariableIdent("$foo", token.Pos(1)).Ident // should compile
}
