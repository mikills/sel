package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollectionModelingFunctions(t *testing.T) {
	tests := []struct {
		expression string
		wantType   string
		wantValue  any
	}{
		{`count([1, 2, 3, 4], item > 2)`, ValueTypeInteger, int64(2)},
		{`any([1, 2, 3], item > 2)`, ValueTypeBool, true},
		{`all([1, 2, 3], item > 0)`, ValueTypeBool, true},
		{`reduce([1, 2, 3], 0, acc + item)`, ValueTypeInteger, int64(6)},
		{`len(map([1, 2, 3], item * 2))`, ValueTypeInteger, int64(3)},
		{`round(dot([1, 2, 3], [4, 5, 6]), 0)`, ValueTypeDecimal, nil},
	}

	for _, tt := range tests {
		t.Run(tt.expression, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, nil)
			require.NoError(t, err)
			require.Equal(t, tt.wantType, result.Type)
			if tt.wantValue != nil {
				require.Equal(t, tt.wantValue, result.Value)
			}
		})
	}
}
