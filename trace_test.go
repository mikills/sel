package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTraceMatchesEvaluation(t *testing.T) {
	for _, expr := range []string{
		"filter([1,2,3], item > 1 AND index < 2)", "map([1,2],item + index)",
		"reduce([2,4], 1, acc + item * index)", "count([1,2],item > index)",
		"any([1,0],item == 1 OR 1 / item > 0)", "all([0,1],item > 0)",
		"map([[1],[2]], reduce(item, index, acc + item))", "map([], 1 / 0)",
		"var item = 0; map([1,2], 1 / item)", "var index = 99; filter([1],index == 0)",
		"var acc = 0; reduce([1],2,item / acc)", "fn twice(x) { x * 2 }; map([2], twice(item))",
		`get({"x": 2}, "x", 1 / 0)`, "FALSE AND 1 / 0", "IF TRUE THEN -2 ELSE missing",
		"sum([1,2,3])", "len(map([1],item))", "var x: string = 1; x", "missing",
		"map([1,0],1 / item)", "round(1.25,1)", "year(date(\"2020-01-01\"))",
		`{"amount": money(10, "USD")}`, "3 % 2", "NOT (2 == 1)", "1 / 0",
	} {
		t.Run(expr, func(t *testing.T) {
			p, err := Compile(expr)
			require.NoError(t, err)
			want, wantErr := p.Evaluate(nil)
			got, trace, err := p.EvaluateWithTrace(nil)
			if wantErr != nil {
				require.EqualError(t, err, wantErr.Error())
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, want, got)
			require.Equal(t, got, trace.Result)
		})
	}
}

func TestTraceRecordsArgumentsOnce(t *testing.T) {
	calls := 0
	engine := NewEngine(WithFunctionSpecs(FunctionSpec{Name: "sample", Eval: func([]Value) (Value, error) {
		calls++
		return Value{Type: ValueTypeString, Value: "abc"}, nil
	}}))
	p, err := engine.Compile("len(sample())")
	require.NoError(t, err)
	_, trace, err := p.EvaluateWithTrace(nil)
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	var names []string
	for _, step := range trace.Steps {
		if step.Kind == "function" {
			names = append(names, step.Name)
		}
	}
	require.Equal(t, []string{"sample", "len"}, names)
}
