package eval

import (
	"math"
	"testing"
	"time"
)

func TestLoanAlgorithms(t *testing.T) {
	payment := LoanPayment(0.01, 12, 1200)
	if payment <= 0 {
		t.Fatalf("expected positive payment, got %v", payment)
	}
	balance := RemainingLoanBalance(0.01, 6, 1200, payment)
	if balance <= 0 || balance >= 1200 {
		t.Fatalf("expected reduced positive balance, got %v", balance)
	}
	if len(BuildAmortizationRows(0.01, 12, 1200, 3)) != 3 {
		t.Fatalf("expected 3 amortization rows")
	}
	if NetPresentValue(0, []float64{-100, 60, 60}) != 20 {
		t.Fatalf("unexpected npv")
	}
}

func TestProbabilityAlgorithms(t *testing.T) {
	near(t, Sigmoid(0), 0.5)
	near(t, ProbabilityFromOdds(Odds(0.2)), 0.2)
	if BayesUpdate(0.1, 2) <= 0.1 {
		t.Fatalf("expected posterior to increase")
	}
	near(t, BetaMean(12, 188), 0.06)
	near(t, NormalCDF(0, 0, 1), 0.5)
	near(t, ZScore(720, 680, 40), 1)
}

func TestDateAndCreditAlgorithms(t *testing.T) {
	start := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 4, 14, 0, 0, 0, 0, time.UTC)
	if MonthsBetween(start, end) != 2 {
		t.Fatalf("unexpected months between")
	}
	count, err := DayCountByConvention(start, end, "ACT/365")
	if err != nil || count <= 0 {
		t.Fatalf("unexpected day count %v %v", count, err)
	}
	if RiskGrade(735) != "B" {
		t.Fatalf("unexpected risk grade")
	}
}

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v want %v", got, want)
	}
}
