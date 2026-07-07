package finance_test

import (
	"errors"
	"testing"
	"time"

	"github.com/mikills/sel"
	"github.com/mikills/sel/finance"
)

// evalBounded compiles and evaluates with tight limits, failing the test if it
// takes longer than a second: these expressions previously hung the process.
func evalBounded(t *testing.T, expression string) error {
	t.Helper()
	start := time.Now()
	program, err := finance.NewEngine(sel.WithLimits(sel.Limits{MaxCollectionItems: 64})).Compile(expression)
	if err != nil {
		return err
	}
	_, err = program.Evaluate(nil)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("evaluation took %v; expected fast deterministic rejection", elapsed)
	}
	return err
}

func TestResourceBounds(t *testing.T) {
	t.Run("rounding places capped", func(t *testing.T) {
		err := evalBounded(t, `round(decimal("1.5"), 999999999)`)
		requireDiagnosticCode(t, err, "INVALID_ARGUMENT")
	})

	t.Run("schedule rows capped", func(t *testing.T) {
		err := evalBounded(t, `amortizationSchedule(percent("1"), 999999999, 1000)`)
		requireDiagnosticCode(t, err, "INVALID_ARGUMENT")
	})

	t.Run("plugin array results respect collection limit", func(t *testing.T) {
		err := evalBounded(t, `amortizationSchedule(percent("1"), 360, 1000)`)
		var limitErr sel.LimitError
		if !errors.As(err, &limitErr) {
			t.Fatalf("expected LimitError for 360 rows under MaxCollectionItems 64, got %v", err)
		}
	})

	t.Run("schedule within bounds still works", func(t *testing.T) {
		if err := evalBounded(t, `len(amortizationSchedule(percent("1"), 12, 1000))`); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func requireDiagnosticCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	var diag sel.DiagnosticError
	if !errors.As(err, &diag) {
		t.Fatalf("expected DiagnosticError, got %T: %v", err, err)
	}
	if diag.Code != code {
		t.Fatalf("expected %s, got %s: %v", code, diag.Code, err)
	}
}
