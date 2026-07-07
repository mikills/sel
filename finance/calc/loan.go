package calc

import "math"

func LoanPayment(rate float64, periods int64, principal float64) float64 {
	if rate == 0 {
		return principal / float64(periods)
	}
	factor := math.Pow(1+rate, float64(periods))
	return principal * rate * factor / (factor - 1)
}

func RemainingLoanBalance(rate float64, paidPeriods int64, principal, payment float64) float64 {
	if paidPeriods <= 0 {
		return principal
	}
	if rate == 0 {
		return math.Max(0, principal-payment*float64(paidPeriods))
	}
	factor := math.Pow(1+rate, float64(paidPeriods))
	return principal*factor - payment*(factor-1)/rate
}

func BuildAmortizationRows(rate float64, periods int64, principal float64, maxRows int64) []any {
	payment := LoanPayment(rate, periods, principal)
	rows := make([]any, 0, maxRows)
	balance := principal
	for period := int64(1); period <= maxRows; period++ {
		interest := balance * rate
		principalPaid := payment - interest
		balance = math.Max(0, balance-principalPaid)
		rows = append(rows, map[string]any{
			"period":    period,
			"payment":   payment,
			"interest":  interest,
			"principal": principalPaid,
			"balance":   balance,
		})
	}
	return rows
}

// LoanInterestPayment returns the interest portion of the level payment in the
// given 1-based period of a fully amortizing loan.
func LoanInterestPayment(rate float64, periods, period int64, principal float64) float64 {
	payment := LoanPayment(rate, periods, principal)
	priorBalance := RemainingLoanBalance(rate, period-1, principal, payment)
	return priorBalance * rate
}

// LoanPrincipalPayment returns the principal portion of the level payment in the
// given 1-based period.
func LoanPrincipalPayment(rate float64, periods, period int64, principal float64) float64 {
	payment := LoanPayment(rate, periods, principal)
	return payment - LoanInterestPayment(rate, periods, period, principal)
}

// AnnualPercentageRate solves for the periodic rate implied by a loan's payment
// and annualizes it over the given number of payments per year.
func AnnualPercentageRate(principal, payment float64, periods, paymentsPerYear int64) float64 {
	return SolvePeriodicRate(principal, payment, periods) * float64(paymentsPerYear)
}

func SolvePeriodicRate(principal, payment float64, periods int64) float64 {
	low := 0.0
	high := 1.0
	for range 100 {
		mid := (low + high) / 2
		if LoanPayment(mid, periods, principal) > payment {
			high = mid
		} else {
			low = mid
		}
	}
	return (low + high) / 2
}

func NetPresentValue(rate float64, cashflows []float64) float64 {
	value := 0.0
	for index, cashflow := range cashflows {
		value += cashflow / math.Pow(1+rate, float64(index))
	}
	return value
}

func InternalRateOfReturn(cashflows []float64) float64 {
	low := -0.999999
	high := 10.0
	for range 200 {
		mid := (low + high) / 2
		if NetPresentValue(mid, cashflows) > 0 {
			low = mid
		} else {
			high = mid
		}
	}
	return (low + high) / 2
}

func EffectiveAnnualRate(nominalRate, compounds float64) float64 {
	return math.Pow(1+nominalRate/compounds, compounds) - 1
}
