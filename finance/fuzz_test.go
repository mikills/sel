package finance_test

import (
	"testing"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

func FuzzEvaluateDeterministic(f *testing.F) {
	seeds := []string{
		`1 + 2`,
		`round(decimal("1.005"), 2)`,
		`decision("APPROVE", [], {"score": score})`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	context := map[string]sel.Value{"score": {Type: sel.ValueTypeInteger, Value: int64(720)}}
	limits := sel.Limits{MaxExpressionLength: 512, MaxDepth: 64, MaxCollectionItems: 64, MaxEvaluationSteps: 256}
	for _, seed := range seeds {
		program, err := finance.NewEngine(sel.WithLimits(limits)).Compile(seed)
		if err != nil {
			f.Fatalf("seed failed to compile: %v", err)
		}
		first, err := program.Evaluate(context)
		if err != nil {
			f.Fatalf("seed failed to evaluate: %v", err)
		}
		second, err := program.Evaluate(context)
		if err != nil {
			f.Fatalf("seed failed second evaluation: %v", err)
		}
		if first.Type != second.Type {
			f.Fatalf("non-deterministic type")
		}
	}
	f.Fuzz(func(t *testing.T, expression string) {
		if len(expression) > 512 {
			t.Skip()
		}
		program, err := finance.NewEngine(sel.WithLimits(limits)).Compile(expression)
		if err != nil {
			return
		}
		_, _ = program.Evaluate(context)
	})
}
