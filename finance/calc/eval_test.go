package calc

import (
	"math"
	"math/big"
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

	// The interest and principal portions of a period must sum to the payment,
	// and interest must fall as the balance amortizes.
	firstInterest := LoanInterestPayment(0.01, 12, 1, 1200)
	firstPrincipal := LoanPrincipalPayment(0.01, 12, 1, 1200)
	near(t, firstInterest+firstPrincipal, payment)
	if secondInterest := LoanInterestPayment(0.01, 12, 2, 1200); secondInterest >= firstInterest {
		t.Fatalf("expected interest to decrease across periods, got %v then %v", firstInterest, secondInterest)
	}

	if apr := AnnualPercentageRate(1200, payment, 12, 12); apr <= 0 {
		t.Fatalf("expected positive apr, got %v", apr)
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
	if got := AddMonths(start, 3); !got.Equal(time.Date(2024, 4, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected add months result %v", got)
	}
	count, err := DayCountByConvention(start, end, "ACT/365")
	if err != nil || count <= 0 {
		t.Fatalf("unexpected day count %v %v", count, err)
	}
	if RiskGrade(735) != "B" {
		t.Fatalf("unexpected risk grade")
	}
}

func TestScaleByBasis(t *testing.T) {
	rat := func(s string) *big.Rat {
		r, _ := new(big.Rat).SetString(s)
		return r
	}
	if got := ScaleByBasis(rat("5"), 100); got.Cmp(rat("1/20")) != 0 {
		t.Fatalf("percent scale: got %v", got)
	}
	if got := ScaleByBasis(rat("250"), 10000); got.Cmp(rat("1/40")) != 0 {
		t.Fatalf("bps scale: got %v", got)
	}
	if got := ScaleByBasis(rat("1/3"), 100); got.Cmp(rat("1/300")) != 0 {
		t.Fatalf("exact fraction scale: got %v", got)
	}
}

func TestRatio(t *testing.T) {
	rat := func(s string) *big.Rat {
		r, _ := new(big.Rat).SetString(s)
		return r
	}
	got, err := Ratio(rat("1500"), rat("5000"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Cmp(rat("3/10")) != 0 {
		t.Fatalf("ratio: got %v", got)
	}
	if _, err := Ratio(rat("1"), rat("0")); err == nil {
		t.Fatalf("expected zero-denominator error")
	}
	if _, err := Ratio(rat("1"), nil); err == nil {
		t.Fatalf("expected nil-denominator error")
	}
}

func TestExpectedLoss(t *testing.T) {
	rat := func(s string) *big.Rat {
		r, _ := new(big.Rat).SetString(s)
		return r
	}
	got := ExpectedLoss(rat("1/100"), rat("1/2"), rat("200000"))
	if got.Cmp(rat("1000")) != 0 {
		t.Fatalf("expected loss: got %v", got)
	}
}

func TestBetaBinomialPredictive(t *testing.T) {
	near(t, BetaBinomialPredictive(12, 188, 100), 6)
}

func near(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v want %v", got, want)
	}
}
