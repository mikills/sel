package sel

var _ Node = &BasicLit{}
var _ Node = &Ident{}
var _ Node = &VariableIdent{}
var _ Node = &BinaryExpr{}
var _ Node = &UnaryExpr{}
var _ Node = &ParenExpr{}

var _ Expr = &BasicLit{}
var _ Expr = &Ident{}
var _ Expr = &VariableIdent{}
var _ Expr = &BinaryExpr{}
var _ Expr = &UnaryExpr{}
var _ Expr = &ParenExpr{}

// Node represents the basic interface for all AST nodes
type Node interface {
	Pos() Position // position of first character belonging to the node
	End() Position // position of first character immediately after the node
}

// Expr represents an expression node
type Expr interface {
	Node
	exprNode()
}

// BasicLit represents a literal of basic type (integer, float, string)
type BasicLit struct {
	ValuePos Position  // literal position
	Kind     TokenType // token type (INT, FLOAT, STRING)
	Value    string    // literal string
}

func (x *BasicLit) Pos() Position { return x.ValuePos }
func (x *BasicLit) End() Position {
	return Position{Start: x.ValuePos.End, End: x.ValuePos.End, Line: x.ValuePos.Line}
}
func (x *BasicLit) exprNode() {}

// Ident represents an identifier
type Ident struct {
	NamePos Position // identifier position
	Name    string   // identifier name
}

func (x *Ident) Pos() Position { return x.NamePos }
func (x *Ident) End() Position {
	return Position{Start: x.NamePos.End, End: x.NamePos.End, Line: x.NamePos.Line}
}
func (x *Ident) exprNode() {}

// VariableIdent represents a variable identifier (starting with $)
type VariableIdent struct {
	*Ident
	IsVariable bool
}

func (x *VariableIdent) exprNode() {}

// BinaryExpr represents a binary expression
type BinaryExpr struct {
	X     Expr      // left operand
	OpPos Position  // operator position
	Op    TokenType // operator
	Y     Expr      // right operand
}

func (x *BinaryExpr) Pos() Position { return x.X.Pos() }
func (x *BinaryExpr) End() Position { return x.Y.End() }
func (x *BinaryExpr) exprNode()     {}

// UnaryExpr represents a unary expression
type UnaryExpr struct {
	OpPos Position  // operator position
	Op    TokenType // operator
	X     Expr      // operand
}

func (x *UnaryExpr) Pos() Position { return x.OpPos }
func (x *UnaryExpr) End() Position { return x.X.End() }
func (x *UnaryExpr) exprNode()     {}

// ParenExpr represents a parenthesized expression
type ParenExpr struct {
	Lparen Position // position of "("
	X      Expr     // parenthesized expression
	Rparen Position // position of ")"
}

func (x *ParenExpr) Pos() Position { return x.Lparen }
func (x *ParenExpr) End() Position { return x.Rparen }
func (x *ParenExpr) exprNode()     {}

// NewBasicLit creates a new *BasicLit for integer, float, or string literals
func NewBasicLit(kind TokenType, value string, pos Pos) *BasicLit {
	return &BasicLit{
		ValuePos: Position{Start: int(pos), End: int(pos) + len(value), Line: 0},
		Kind:     kind,
		Value:    value,
	}
}

// NewIdent creates a new *Ident for identifiers (non-$ variables)
func NewIdent(name string, pos Pos) *Ident {
	return &Ident{
		NamePos: Position{Start: int(pos), End: int(pos) + len(name), Line: 0},
		Name:    name,
	}
}

// NewVariableIdent creates a new VariableIdent for $-prefixed variables
func NewVariableIdent(name string, pos Pos) *VariableIdent {
	return &VariableIdent{
		Ident: &Ident{
			NamePos: Position{Start: int(pos), End: int(pos) + len(name), Line: 0},
			Name:    name,
		},
		IsVariable: true,
	}
}

// NewBinaryExpr creates a new *BinaryExpr for binary operations
// For the power operator (**), use POWER as op
func NewBinaryExpr(op TokenType, x, y Expr, pos Pos) *BinaryExpr {
	return &BinaryExpr{
		X:     x,
		OpPos: Position{Start: int(pos), End: int(pos) + 1, Line: 0},
		Op:    op,
		Y:     y,
	}
}

// NewUnaryExpr creates a new *UnaryExpr for unary operations (e.g., -x, !x)
func NewUnaryExpr(op TokenType, x Expr, pos Pos) *UnaryExpr {
	return &UnaryExpr{
		OpPos: Position{Start: int(pos), End: int(pos) + 1, Line: 0},
		Op:    op,
		X:     x,
	}
}

// NewParenExpr creates a new *ParenExpr for parenthesized expressions
func NewParenExpr(x Expr, lparen, rparen Pos) *ParenExpr {
	return &ParenExpr{
		Lparen: Position{Start: int(lparen), End: int(lparen) + 1, Line: 0},
		X:      x,
		Rparen: Position{Start: int(rparen), End: int(rparen) + 1, Line: 0},
	}
}
