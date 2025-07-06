package sel

import (
	"testing"
)

func TestNewBasicLit(t *testing.T) {
	pos := Pos(10)
	lit := NewBasicLit(INT, "42", pos)
	if lit.Kind != INT || lit.Value != "42" || lit.ValuePos.Start != int(pos) {
		t.Errorf("NewBasicLit failed: got %+v", lit)
	}
}

func TestNewIdent(t *testing.T) {
	pos := Pos(20)
	id := NewIdent("foo", pos)
	if id.Name != "foo" || id.NamePos.Start != int(pos) {
		t.Errorf("NewIdent failed: got %+v", id)
	}
}

func TestNewVariableIdent(t *testing.T) {
	pos := Pos(30)
	vid := NewVariableIdent("$bar", pos)
	if vid.Name != "$bar" || vid.NamePos.Start != int(pos) || !vid.IsVariable {
		t.Errorf("NewVariableIdent failed: got %+v", vid)
	}
}

func TestNewBinaryExpr(t *testing.T) {
	pos := Pos(40)
	x := NewBasicLit(INT, "1", pos)
	y := NewBasicLit(INT, "2", pos+2)
	bin := NewBinaryExpr(ADD, x, y, pos+1)
	if bin.Op != ADD || bin.OpPos.Start != int(pos+1) || bin.X != x || bin.Y != y {
		t.Errorf("NewBinaryExpr failed: got %+v", bin)
	}
}

func TestNewBinaryExprPower(t *testing.T) {
	pos := Pos(50)
	x := NewBasicLit(INT, "2", pos)
	y := NewBasicLit(INT, "8", pos+2)
	bin := NewBinaryExpr(POWER, x, y, pos+1)
	if bin.Op != POWER || bin.OpPos.Start != int(pos+1) || bin.X != x || bin.Y != y {
		t.Errorf("NewBinaryExpr (power) failed: got %+v", bin)
	}
}

func TestNewUnaryExpr(t *testing.T) {
	pos := Pos(60)
	x := NewBasicLit(INT, "5", pos+1)
	un := NewUnaryExpr(SUB, x, pos)
	if un.Op != SUB || un.OpPos.Start != int(pos) || un.X != x {
		t.Errorf("NewUnaryExpr failed: got %+v", un)
	}
}

func TestNewParenExpr(t *testing.T) {
	lparen := Pos(70)
	rparen := Pos(80)
	x := NewBasicLit(INT, "9", lparen+1)
	paren := NewParenExpr(x, lparen, rparen)
	if paren.Lparen.Start != int(lparen) || paren.Rparen.Start != int(rparen) || paren.X != x {
		t.Errorf("NewParenExpr failed: got %+v", paren)
	}
}

// Test Position methods
func TestBasicLitPositions(t *testing.T) {
	lit := NewBasicLit(INT, "42", Pos(10))
	if lit.Pos().Start != 10 {
		t.Errorf("BasicLit.Pos() = %v, want Start: 10", lit.Pos())
	}
	if lit.End().Start != 12 { // 10 + len("42")
		t.Errorf("BasicLit.End() = %v, want Start: 12", lit.End())
	}
}

func TestIdentPositions(t *testing.T) {
	id := NewIdent("foo", Pos(20))
	if id.Pos().Start != 20 {
		t.Errorf("Ident.Pos() = %v, want Start: 20", id.Pos())
	}
	if id.End().Start != 23 { // 20 + len("foo")
		t.Errorf("Ident.End() = %v, want Start: 23", id.End())
	}
}

func TestBinaryExprPositions(t *testing.T) {
	x := NewBasicLit(INT, "1", Pos(0))
	y := NewBasicLit(INT, "2", Pos(4))
	bin := NewBinaryExpr(ADD, x, y, Pos(2))

	if bin.Pos().Start != x.Pos().Start {
		t.Errorf("BinaryExpr.Pos() = %v, want %v", bin.Pos(), x.Pos())
	}
	if bin.End().Start != y.End().Start {
		t.Errorf("BinaryExpr.End() = %v, want %v", bin.End(), y.End())
	}
}
