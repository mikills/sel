package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollectionShadowing(t *testing.T) {
	for _, tt := range []struct {
		expr string
		want any
	}{
		{`var item = 99; var index = 99; var acc = 99; reduce([2,3],0,acc + item + index) + item + index + acc`, int64(303)},
		{`var item = 99; var index = 99; filter([1,2], item == index + 1)`, []any{int64(1), int64(2)}},
		{`var item = {"x": 99}; map([{"x": 2}], item.x)`, []any{int64(2)}},
		{`var acc = {"x": 99}; reduce([2], {"x": 3}, acc.x + item)`, int64(5)},
	} {
		t.Run(tt.expr, func(t *testing.T) {
			p, err := Compile(tt.expr)
			require.NoError(t, err)
			result, err := p.Evaluate(map[string]Value{"item.x": {Type: ValueTypeInteger, Value: int64(100)}, "acc.x": {Type: ValueTypeInteger, Value: int64(100)}})
			require.NoError(t, err)
			require.Equal(t, tt.want, result.Value)
		})
	}
}
