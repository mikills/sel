package sel

import (
	"context"
	"maps"
)

// evalState threads per-evaluation runtime state through the tree-walker.
// Child scopes share counters via withScope, so metering covers the whole
// evaluation; a state is never shared across goroutines.
type evalState struct {
	scope  map[string]Value
	shared *evalShared
}

// evalShared is the runtime state visible to every scope of one evaluation.
type evalShared struct {
	trace     *EvaluationTrace
	limits    Limits
	ctx       context.Context
	functions map[string]functionEvaluator
	steps     int64
	depth     int
}

// Polling ctx.Err() every step would dominate cost; 1024 keeps latency bounded.
const cancellationCheckInterval = 1024

func newEvalState(
	scope map[string]Value,
	limits Limits,
	ctx context.Context,
	functions map[string]functionEvaluator,
) *evalState {
	if scope == nil {
		scope = make(map[string]Value)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if functions == nil {
		functions = coreFunctionEvaluators
	}
	return &evalState{scope: scope, shared: &evalShared{limits: limits, ctx: ctx, functions: functions}}
}

// functions returns the function set resolved for this evaluation, falling back
// to the core builtins when none was captured (the low-level Evaluate path).
func (s *evalState) functions() map[string]functionEvaluator {
	if s.shared.functions == nil {
		return coreFunctionEvaluators
	}
	return s.shared.functions
}

// withScope returns a child state that evaluates in a different variable scope
// while sharing the same runtime counters and limits.
func (s *evalState) withScope(scope map[string]Value) *evalState {
	return &evalState{scope: scope, shared: s.shared}
}

// tick meters one unit of work against MaxEvaluationSteps and periodically
// observes context cancellation.
func (s *evalState) tick() error {
	s.shared.steps++
	if limit := s.shared.limits.MaxEvaluationSteps; limit > 0 && s.shared.steps > int64(limit) {
		return limitExceeded("evaluation step limit exceeded", limit, int(s.shared.steps))
	}
	if s.shared.steps%cancellationCheckInterval == 0 {
		if err := s.shared.ctx.Err(); err != nil {
			return cancellationError(err)
		}
	}
	return nil
}

// tickN meters n units at once for builtins that scan a materialized
// collection without evaluating a node per element.
func (s *evalState) tickN(n int) error {
	if n <= 0 {
		return nil
	}
	s.shared.steps += int64(n)
	if limit := s.shared.limits.MaxEvaluationSteps; limit > 0 && s.shared.steps > int64(limit) {
		return limitExceeded("evaluation step limit exceeded", limit, int(s.shared.steps))
	}
	if err := s.shared.ctx.Err(); err != nil {
		return cancellationError(err)
	}
	return nil
}

// enterCall increments the user-function call depth and enforces MaxCallDepth.
// Every enterCall that returns nil must be paired with a leaveCall.
func (s *evalState) enterCall() error {
	s.shared.depth++
	if limit := s.shared.limits.MaxCallDepth; limit > 0 && s.shared.depth > limit {
		return limitExceeded("call depth limit exceeded", limit, s.shared.depth)
	}
	return nil
}

func (s *evalState) leaveCall() {
	s.shared.depth--
}

// enforceCollection bounds the number of items a collection builtin may iterate
// over at runtime, independent of the compile-time literal check.
func (s *evalState) enforceCollection(count int) error {
	if limit := s.shared.limits.MaxCollectionItems; limit > 0 && count > limit {
		return limitExceeded("collection iteration limit exceeded", limit, count)
	}
	return nil
}

func cancellationError(err error) error {
	return DiagnosticError{Code: CodeCancelled, Message: "evaluation cancelled: " + err.Error()}
}

func copyEvaluationContext(context map[string]Value) map[string]Value {
	copy := make(map[string]Value, len(context))
	maps.Copy(copy, context)
	return copy
}
