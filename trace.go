package sel

import (
	"context"
	"errors"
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

// EvaluateWithTraceContext records the nodes visited by normal evaluation.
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
	state.shared.trace = trace
	result, err := state.evaluate(p.expr)
	if err != nil {
		return nil, trace, err
	}
	trace.Result = result
	return result, trace, nil
}

func (s *evalState) evaluate(node ExpressionNode) (*EvaluationResult, error) {
	result, err := node.Evaluate(s)
	if trace := s.shared.trace; trace != nil && err == nil && result != nil && !trace.stepLimitExceeded() {
		step := TraceStep{Expression: node.String(), Kind: "expression", Type: result.Type, Value: result.Value}
		switch n := node.(type) {
		case *VariableNode:
			step.Kind, step.Name = "variable", n.lookupPath()
			trace.recordStep(step)
		case *FunctionCallNode:
			step.Kind, step.Name = "function", n.lookupKey()
			trace.recordStep(step)
		}
		step.Kind, step.Name = "expression", ""
		trace.recordStep(step)
	}
	return result, err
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
