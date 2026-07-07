package sel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserDefinedFunctionErrors(t *testing.T) {
	tests := []string{
		`fn round(x) { x }; round(1)`,
		`fn add(x) { x + 1 }; add()`,
		`fn f(x, x) { x }`,
	}

	for _, expression := range tests {
		t.Run(expression, func(t *testing.T) {
			_, err := Evaluate(nil, expression, nil)
			require.Error(t, err)
		})
	}
}
