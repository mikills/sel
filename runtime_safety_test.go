package sel

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// Composition amplifies runtime steps far beyond the static node count (~27
// nodes, ~400 steps), the canonical case the static estimate cannot catch.
const compositionExpression = `fn f(x){x+x}; fn g(x){f(f(f(x)))}; fn h(x){g(g(g(x)))}; fn i(x){h(h(h(x)))}; fn j(x){i(i(i(x)))}; j(1)`

func TestStepLimit(t *testing.T) {
	// A limit above the static node count but below the true step count must
	// compile cleanly yet fail during evaluation.
	program, err := NewEngine(WithLimits(Limits{MaxEvaluationSteps: 200})).Compile(compositionExpression)
	require.NoError(t, err, "static estimate should accept this program")

	_, err = program.Evaluate(nil)
	require.Error(t, err)

	var limitErr LimitError
	require.True(t, errors.As(err, &limitErr))
	require.Equal(t, CodeLimitExceeded, limitErr.Code)
	require.Equal(t, 200, limitErr.Limit)
}

func TestCallDepth(t *testing.T) {
	program, err := NewEngine(WithLimits(Limits{MaxCallDepth: 3})).Compile(compositionExpression)
	require.NoError(t, err)

	_, err = program.Evaluate(nil)
	require.Error(t, err)

	var limitErr LimitError
	require.True(t, errors.As(err, &limitErr))
	require.Equal(t, CodeLimitExceeded, limitErr.Code)
	require.Equal(t, 3, limitErr.Limit)
	require.Contains(t, limitErr.Message, "call depth")
}

func TestCancellation(t *testing.T) {
	program, err := Compile(`sum(numbers)`)
	require.NoError(t, err)

	numbers := make([]any, 2048)
	for i := range numbers {
		numbers[i] = int64(1)
	}
	vars := map[string]Value{"numbers": {Type: ValueTypeArray, Value: numbers}}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = program.EvaluateContext(ctx, vars)
	require.Error(t, err)

	var diagnostic DiagnosticError
	require.True(t, errors.As(err, &diagnostic))
	require.Equal(t, CodeCancelled, diagnostic.Code)
}

func TestContextIsolation(t *testing.T) {
	program, err := Compile(`var y = x + 1; fn addY(a) { a + y }; addY(x)`)
	require.NoError(t, err)

	input := map[string]Value{"x": {Type: ValueTypeInteger, Value: int64(41)}}

	result, err := program.Evaluate(input)
	require.NoError(t, err)
	require.Equal(t, int64(83), result.Value)

	// The caller's map must be untouched: no var/fn writes, no sentinel keys.
	require.Len(t, input, 1)
	_, hasX := input["x"]
	require.True(t, hasX)
	_, hasY := input["y"]
	require.False(t, hasY)
	_, hasFn := input["addY"]
	require.False(t, hasFn)
	for key := range input {
		require.NotContains(t, key, "\x00", "no sentinel keys must leak into caller map")
	}
}

func TestConcurrency(t *testing.T) {
	program, err := Compile(`var y = x * 2; fn triple(a) { a * 3 }; triple(y)`)
	require.NoError(t, err)

	// One shared input map is read by every goroutine; it must never be mutated.
	shared := map[string]Value{"x": {Type: ValueTypeInteger, Value: int64(7)}}

	const workers = 16
	var wg sync.WaitGroup
	results := make([]any, workers)
	errs := make([]error, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			result, err := program.Evaluate(shared)
			if err != nil {
				errs[idx] = err
				return
			}
			results[idx] = result.Value
		}(w)
	}
	wg.Wait()

	for w := 0; w < workers; w++ {
		require.NoError(t, errs[w])
		require.Equal(t, int64(42), results[w])
	}
	require.Len(t, shared, 1)
}

func TestRecursion(t *testing.T) {
	// A closure is snapshotted before self-registration, so a function cannot see
	// itself: direct recursion is deterministically impossible.
	_, err := Evaluate(nil, `fn fact(n) { IF n <= 1 THEN 1 ELSE n * fact(n - 1) }; fact(5)`, nil)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknown function")
}

func TestLimitDefaults(t *testing.T) {
	resolved := resolveLimits(Limits{})
	require.Equal(t, DefaultLimits(), resolved, "zero value resolves to defaults")

	// Negative means explicitly unlimited (0 in the resolved form).
	unlimited := resolveLimits(Limits{MaxEvaluationSteps: -1, MaxCallDepth: -1})
	require.Equal(t, 0, unlimited.MaxEvaluationSteps)
	require.Equal(t, 0, unlimited.MaxCallDepth)
	require.Equal(t, DefaultLimits().MaxDepth, unlimited.MaxDepth, "unset fields still default")

	explicit := resolveLimits(Limits{MaxEvaluationSteps: 5})
	require.Equal(t, 5, explicit.MaxEvaluationSteps)
}
