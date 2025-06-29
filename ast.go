package sel

import (
	"go/ast"
	"go/token"
)

// Custom tokens (TokenPower, TokenVariable, etc.) are defined in token.go for consistency.

// VariableIdent wraps an ast.Ident to represent $-prefixed variables.
type VariableIdent struct {
	*ast.Ident
	IsVariable bool // true if this is a $-prefixed variable
}

// NewBasicLit creates a new *ast.BasicLit for integer, float, or string literals.
func NewBasicLit(kind token.Token, value string, pos token.Pos) *ast.BasicLit {
	return &ast.BasicLit{
		ValuePos: pos,
		Kind:     kind,
		Value:    value,
	}
}

// NewIdent creates a new *ast.Ident for identifiers (non-$ variables).
func NewIdent(name string, pos token.Pos) *ast.Ident {
	return &ast.Ident{
		NamePos: pos,
		Name:    name,
	}
}

// NewVariableIdent creates a new VariableIdent for $-prefixed variables.
func NewVariableIdent(name string, pos token.Pos) *VariableIdent {
	return &VariableIdent{
		Ident: &ast.Ident{
			NamePos: pos,
			Name:    name,
		},
		IsVariable: true,
	}
}

// NewBinaryExpr creates a new *ast.BinaryExpr for binary operations.
// For the power operator (**), use TokenPower as op.
func NewBinaryExpr(op token.Token, x, y ast.Expr, pos token.Pos) *ast.BinaryExpr {
	return &ast.BinaryExpr{
		X:     x,
		OpPos: pos,
		Op:    op,
		Y:     y,
	}
}

// NewUnaryExpr creates a new *ast.UnaryExpr for unary operations (e.g., -x, !x).
func NewUnaryExpr(op token.Token, x ast.Expr, pos token.Pos) *ast.UnaryExpr {
	return &ast.UnaryExpr{
		OpPos: pos,
		Op:    op,
		X:     x,
	}
}

// NewParenExpr creates a new *ast.ParenExpr for parenthesized expressions.
func NewParenExpr(x ast.Expr, lparen, rparen token.Pos) *ast.ParenExpr {
	return &ast.ParenExpr{
		Lparen: lparen,
		X:      x,
		Rparen: rparen,
	}
}
