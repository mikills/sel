package sel

import (
	"fmt"
	"strings"
	"time"
)

type (
	ExpressionNode interface {
		Evaluate(context map[string]Value) (*EvaluationResult, error)
		String() string
	}

	Value struct {
		Type  string
		Value any
	}
)

type IntegerNode struct {
	Value int64
}

func (n *IntegerNode) String() string {
	return fmt.Sprintf("%d", n.Value)
}

func (n *IntegerNode) Evaluate(_ map[string]Value) (*EvaluationResult, error) {
	return &EvaluationResult{
		Type:  ValueTypeInteger,
		Value: n.Value,
	}, nil
}

type FloatNode struct {
	Value float64
}

func (f *FloatNode) String() string {
	return fmt.Sprintf("%f", f.Value)
}

func (f *FloatNode) Evaluate(_ map[string]Value) (*EvaluationResult, error) {
	return &EvaluationResult{
		Type:  ValueTypeFloat,
		Value: f.Value,
	}, nil
}

type BoolNode struct {
	Value bool
	Pos   int
	Line  int
}

func (b *BoolNode) String() string {
	return fmt.Sprintf("%t", b.Value)
}

func (b *BoolNode) Evaluate(_ map[string]Value) (*EvaluationResult, error) {
	return &EvaluationResult{
		Type:  ValueTypeBool,
		Value: b.Value,
	}, nil
}

type VariableNode struct {
	Name string
	Path string
}

func (v *VariableNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	value, err := getNestedValueFromContext(context, v.lookupPath())
	if err != nil {
		return nil, diagnosticPathError(CodeUnknownVariable, err.Error(), v.lookupPath(), 0)
	}

	convertedValue, err := evaluationValueFromAny(value)
	if err != nil {
		return nil, fmt.Errorf("failed to process variable '%s': %w", v.Name, err)
	}
	return newEvaluationResult(convertedValue.Type, convertedValue.Value), nil
}

func (v *VariableNode) lookupPath() string {
	if v.Path != "" {
		return v.Path
	}
	return v.Name
}

func (v *VariableNode) String() string {
	return v.Name
}

type StatementListNode struct {
	Statements []ExpressionNode
	Pos        int
	Line       int
}

func (s *StatementListNode) String() string {
	var builder strings.Builder
	for i, stmt := range s.Statements {
		if i > 0 {
			builder.WriteString("; ")
		}
		builder.WriteString(stmt.String())
	}
	return builder.String()
}

func (s *StatementListNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	var result *EvaluationResult
	var err error

	// Evaluate each statement in order
	for _, stmt := range s.Statements {
		result, err = stmt.Evaluate(context)
		if err != nil {
			return nil, err
		}
	}

	// Return the result of the last statement
	return result, nil
}

type VariableAssignmentNode struct {
	Name       string
	TypeName   string
	Expression ExpressionNode
	Pos        int
	Line       int
}

func (v *VariableAssignmentNode) String() string {
	if v.TypeName != "" {
		return fmt.Sprintf("var %s: %s = %s", v.Name, v.TypeName, v.Expression.String())
	}
	return fmt.Sprintf("var %s = %s", v.Name, v.Expression.String())
}

func (v *VariableAssignmentNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	// Evaluate the expression on the right side of the assignment
	result, err := v.Expression.Evaluate(context)
	if err != nil {
		return nil, err
	}
	if v.TypeName != "" && result.Type != v.TypeName {
		return nil, diagnosticError(
			CodeTypeMismatch,
			fmt.Sprintf("variable %s expects %s, got %s", v.Name, v.TypeName, result.Type),
		)
	}

	// Store the variable in the context
	context[v.Name] = Value{
		Type:  result.Type,
		Value: result.Value,
	}

	return result, nil
}

type StringNode struct {
	Value string
}

func (s *StringNode) Evaluate(_ map[string]Value) (*EvaluationResult, error) {
	return &EvaluationResult{
		Type:  ValueTypeString,
		Value: s.Value,
	}, nil
}

func (s *StringNode) String() string {
	return fmt.Sprintf("\"%s\"", s.Value)
}

type BinaryOpNode struct {
	Left  ExpressionNode
	Op    TokenType
	Right ExpressionNode
	Pos   int
	Line  int
}

func (b *BinaryOpNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	left, err := b.Left.Evaluate(context)
	if err != nil {
		return nil, err
	}

	if isLogicalOperator(b.Op) {
		return evaluateLazyLogicalOp(left, b.Right, context, b.Op, b.Pos)
	}

	right, err := b.Right.Evaluate(context)
	if err != nil {
		return nil, err
	}

	return evaluateBinaryOperator(b.Op, left, right, b.Pos)
}

func (b *BinaryOpNode) String() string {
	if b.Left == nil || b.Right == nil {
		return ""
	}
	return fmt.Sprintf("(%s %s %s)", b.Left, getOperatorSymbol(b.Op), b.Right)
}

type DateNode struct {
	Value time.Time
	Raw   string // date string
}

func (d *DateNode) String() string {
	return d.Raw
}

func (d *DateNode) Evaluate(_ map[string]Value) (*EvaluationResult, error) {
	return &EvaluationResult{
		Type:  ValueTypeDate,
		Value: d.Value,
	}, nil
}

type ConditionalNode struct {
	Condition  ExpressionNode
	ThenBranch ExpressionNode
	ElseBranch ExpressionNode
	Pos        int
	Line       int
}

func (c *ConditionalNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	condition, err := c.Condition.Evaluate(context)
	if err != nil {
		return nil, err
	}

	condBool, err := toBool(condition)
	if err != nil {
		return nil, fmt.Errorf("condition in IF statement is not a boolean expression: %v at position %d", err, c.Pos)
	}

	if condBool {
		return c.ThenBranch.Evaluate(context)
	} else {
		return c.ElseBranch.Evaluate(context)
	}
}

func (c *ConditionalNode) String() string {
	return fmt.Sprintf("(IF %s THEN %s ELSE %s)", c.Condition, c.ThenBranch, c.ElseBranch)
}

type ArrayNode struct {
	Elements []ExpressionNode
	Pos      int
	Line     int
}

func (a *ArrayNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	values := make([]any, 0, len(a.Elements))

	for _, element := range a.Elements {
		result, err := element.Evaluate(context)
		if err != nil {
			return nil, fmt.Errorf("error evaluating array element: %w", err)
		}
		values = append(values, result.Value)
	}

	return &EvaluationResult{
		Type:  ValueTypeArray,
		Value: values,
	}, nil
}

func (a *ArrayNode) String() string {
	elementStrings := make([]string, len(a.Elements))
	for i, element := range a.Elements {
		elementStrings[i] = element.String()
	}
	return "[" + strings.Join(elementStrings, ", ") + "]"
}

type PrefixOpNode struct {
	Op    TokenType
	Right ExpressionNode
	Pos   int
	Line  int
}

func (p *PrefixOpNode) String() string {
	opStr := ""
	switch p.Op {
	case TokenMinus:
		opStr = "-"
	case TokenNot:
		opStr = "NOT"
	}
	return fmt.Sprintf("(%s %s)", opStr, p.Right.String())
}

func (p *PrefixOpNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	right, err := p.Right.Evaluate(context)
	if err != nil {
		return nil, err
	}

	evaluator, ok := prefixEvaluators[p.Op]
	if !ok {
		return nil, fmt.Errorf("unknown prefix operator %d at position %d", p.Op, p.Pos)
	}

	return evaluator(right, p.Pos)
}

type GroupNode struct {
	Expr ExpressionNode
	Pos  int
	Line int
}

func (g *GroupNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	return g.Expr.Evaluate(context) // call inner expression
}

func (g *GroupNode) String() string {
	return g.Expr.String()
}

type FunctionCallNode struct {
	FunctionName string
	FunctionKey  string
	Arguments    []ExpressionNode
	Pos          int
	Line         int
}

func (f *FunctionCallNode) String() string {
	args := make([]string, len(f.Arguments))
	for i, arg := range f.Arguments {
		args[i] = arg.String()
	}
	return fmt.Sprintf("%s(%s)", f.FunctionName, strings.Join(args, ", "))
}

func (f *FunctionCallNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	if evaluator, ok := functionEvaluators[f.lookupKey()]; ok {
		return evaluator(f, context)
	}
	function, ok, err := lookupUserFunction(context, f.lookupKey())
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("unknown function: %s", f.FunctionName)
	}
	return evaluateUserFunctionCall(function, f, context)
}

func (f *FunctionCallNode) lookupKey() string {
	if f.FunctionKey != "" {
		return f.FunctionKey
	}
	return f.FunctionName
}

type MapNode struct {
	Pairs map[string]ExpressionNode
	Pos   int
	Line  int
}

func (m *MapNode) String() string {
	var w strings.Builder
	w.WriteString("{")

	first := true
	for k, v := range m.Pairs {
		if !first {
			w.WriteString(", ")
		}
		first = false

		fmt.Fprintf(&w, "%q: %s", k, v.String())
	}

	w.WriteString("}")
	return w.String()
}

func (m *MapNode) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	resultMap := make(map[string]any, len(m.Pairs))

	for key, expr := range m.Pairs {
		result, err := expr.Evaluate(context)
		if err != nil {
			return nil, fmt.Errorf("error evaluating map value for key %q: %w", key, err)
		}
		resultMap[key] = result.Value
	}

	return &EvaluationResult{
		Type:  ValueTypeMap,
		Value: resultMap,
	}, nil
}
