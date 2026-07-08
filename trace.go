package sel

import (
	"context"
	"errors"
	"fmt"
)

type EvaluationTrace struct {
	Expression string
	Steps      []TraceStep
	Result     *EvaluationResult
	MaxSteps   int
	Metadata   ReproducibilityMetadata
}

type TraceStep struct {
	Expression string
	Kind       string
	Name       string
	Detail     string
	Type       string
	Value      any
}

func EvaluateWithTrace(expression string, vars map[string]Value) (*EvaluationResult, *EvaluationTrace, error) {
	program, err := Compile(expression)
	if err != nil {
		return nil, nil, err
	}
	return program.EvaluateWithTrace(vars)
}

// EvaluateWithTrace records a step-by-step trace while enforcing the same
// runtime limits and immutability guarantees as Evaluate. It delegates to
// EvaluateWithTraceContext with a background context.
func (p *Program) EvaluateWithTrace(vars map[string]Value) (*EvaluationResult, *EvaluationTrace, error) {
	return p.EvaluateWithTraceContext(context.Background(), vars)
}

// EvaluateWithTraceContext is the cancellable trace entry point. The trace
// walker meters steps and call depth and observes ctx cancellation through the
// same evalState as the normal walker.
func (p *Program) EvaluateWithTraceContext(
	ctx context.Context,
	vars map[string]Value,
) (*EvaluationResult, *EvaluationTrace, error) {
	if p == nil || p.expr == nil {
		return nil, nil, errors.New("nil program")
	}
	state := newEvalState(copyEvaluationContext(vars), p.limits, ctx, p.functions)
	trace := &EvaluationTrace{
		Expression: p.expression,
		Steps:      make([]TraceStep, 0, 16),
		MaxSteps:   p.limits.MaxTraceSteps,
		Metadata:   p.metadata,
	}
	result, err := traceEvaluate(p.expr, state, trace)
	if err != nil {
		return nil, trace, err
	}
	trace.Result = result
	return result, trace, nil
}

func traceEvaluate(node ExpressionNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	if err := context.tick(); err != nil {
		return nil, err
	}
	result, err := traceEvaluateNode(node, context, trace)
	if err != nil {
		return nil, err
	}
	trace.record(node, result)
	return result, nil
}

func traceEvaluateNode(node ExpressionNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	if result, ok, err := traceDeclarationNode(node, context, trace); ok || err != nil {
		return result, err
	}
	if result, ok, err := traceOperatorNode(node, context, trace); ok || err != nil {
		return result, err
	}
	if result, ok, err := traceValueNode(node, context, trace); ok || err != nil {
		return result, err
	}
	return node.Evaluate(context)
}

func traceDeclarationNode(
	node ExpressionNode,
	context *evalState,
	trace *EvaluationTrace,
) (*EvaluationResult, bool, error) {
	switch n := node.(type) {
	case *StatementListNode:
		result, err := traceStatementList(n, context, trace)
		return result, true, err
	case *VariableAssignmentNode:
		result, err := traceVariableAssignment(n, context, trace)
		return result, true, err
	default:
		return nil, false, nil
	}
}

func traceOperatorNode(
	node ExpressionNode,
	context *evalState,
	trace *EvaluationTrace,
) (*EvaluationResult, bool, error) {
	switch n := node.(type) {
	case *BinaryOpNode:
		result, err := traceBinaryOp(n, context, trace)
		return result, true, err
	case *PrefixOpNode:
		result, err := tracePrefixOp(n, context, trace)
		return result, true, err
	case *ConditionalNode:
		result, err := traceConditional(n, context, trace)
		return result, true, err
	default:
		return nil, false, nil
	}
}

func traceValueNode(
	node ExpressionNode,
	context *evalState,
	trace *EvaluationTrace,
) (*EvaluationResult, bool, error) {
	switch n := node.(type) {
	case *ArrayNode:
		result, err := traceArray(n, context, trace)
		return result, true, err
	case *MapNode:
		result, err := traceMap(n, context, trace)
		return result, true, err
	case *VariableNode:
		result, err := traceVariableRead(n, context, trace)
		return result, true, err
	case *FunctionCallNode:
		result, err := traceFunctionCall(n, context, trace)
		return result, true, err
	default:
		return nil, false, nil
	}
}

func traceStatementList(
	node *StatementListNode,
	context *evalState,
	trace *EvaluationTrace,
) (*EvaluationResult, error) {
	var result *EvaluationResult
	for _, statement := range node.Statements {
		statementResult, err := traceEvaluate(statement, context, trace)
		if err != nil {
			return nil, err
		}
		result = statementResult
	}
	return result, nil
}

func traceVariableAssignment(
	node *VariableAssignmentNode,
	context *evalState,
	trace *EvaluationTrace,
) (*EvaluationResult, error) {
	result, err := traceEvaluate(node.Expression, context, trace)
	if err != nil {
		return nil, err
	}
	context.scope[node.Name] = Value{Type: result.Type, Value: result.Value}
	return result, nil
}

func traceBinaryOp(node *BinaryOpNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	left, err := traceEvaluate(node.Left, context, trace)
	if err != nil {
		return nil, err
	}
	if isLogicalOperator(node.Op) {
		return evaluateLazyLogicalOp(left, node.Right, context, node.Op, node.Pos)
	}
	right, err := traceEvaluate(node.Right, context, trace)
	if err != nil {
		return nil, err
	}
	return evaluateBinaryOperator(context, node.Op, left, right, node.Pos)
}

func tracePrefixOp(node *PrefixOpNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	right, err := traceEvaluate(node.Right, context, trace)
	if err != nil {
		return nil, err
	}
	evaluator, ok := prefixEvaluators[node.Op]
	if !ok {
		return nil, fmt.Errorf("unknown prefix operator %d at position %d", node.Op, node.Pos)
	}
	return evaluator(right, node.Pos)
}

func traceConditional(node *ConditionalNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	condition, err := traceEvaluate(node.Condition, context, trace)
	if err != nil {
		return nil, err
	}
	condBool, err := toBool(condition)
	if err != nil {
		return nil, fmt.Errorf(
			"condition in IF statement is not a boolean expression: %v at position %d",
			err,
			node.Pos,
		)
	}
	branch := "else"
	selected := node.ElseBranch
	if condBool {
		branch = "then"
		selected = node.ThenBranch
	}
	trace.recordStep(
		TraceStep{
			Expression: node.Condition.String(),
			Kind:       "branch",
			Name:       branch,
			Type:       ValueTypeBool,
			Value:      condBool,
		},
	)
	return traceEvaluate(selected, context, trace)
}

func traceVariableRead(node *VariableNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	result, err := node.Evaluate(context)
	if err != nil {
		return nil, err
	}
	trace.recordStep(
		TraceStep{
			Expression: node.String(),
			Kind:       "variable",
			Name:       node.lookupPath(),
			Type:       result.Type,
			Value:      result.Value,
		},
	)
	return result, nil
}

func traceFunctionCall(node *FunctionCallNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	for _, argument := range node.Arguments {
		if _, err := traceEvaluate(argument, context, trace); err != nil {
			return nil, err
		}
	}
	result, err := node.Evaluate(context)
	if err != nil {
		return nil, err
	}
	trace.recordStep(
		TraceStep{
			Expression: node.String(),
			Kind:       "function",
			Name:       node.lookupKey(),
			Type:       result.Type,
			Value:      result.Value,
		},
	)
	return result, nil
}

func traceArray(node *ArrayNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	values := make([]any, 0, len(node.Elements))
	for _, element := range node.Elements {
		result, err := traceEvaluate(element, context, trace)
		if err != nil {
			return nil, fmt.Errorf("error evaluating array element: %w", err)
		}
		values = append(values, result.Value)
	}
	return newEvaluationResult(ValueTypeArray, values), nil
}

func traceMap(node *MapNode, context *evalState, trace *EvaluationTrace) (*EvaluationResult, error) {
	values := make(map[string]any, len(node.Pairs))
	for key, expression := range node.Pairs {
		result, err := traceEvaluate(expression, context, trace)
		if err != nil {
			return nil, fmt.Errorf("error evaluating map value for key %q: %w", key, err)
		}
		values[key] = result.Value
	}
	return newEvaluationResult(ValueTypeMap, values), nil
}

func (t *EvaluationTrace) record(node ExpressionNode, result *EvaluationResult) {
	if t == nil || result == nil {
		return
	}
	t.recordStep(TraceStep{Expression: node.String(), Kind: "expression", Type: result.Type, Value: result.Value})
}

func (t *EvaluationTrace) recordStep(step TraceStep) {
	if t == nil || t.stepLimitExceeded() {
		return
	}
	t.Steps = append(t.Steps, step)
}

func (t *EvaluationTrace) stepLimitExceeded() bool {
	return t.MaxSteps > 0 && len(t.Steps) >= t.MaxSteps
}
