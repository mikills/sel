package finance

import (
	"fmt"

	"github.com/mikills/sel"
	calc "github.com/mikills/sel/finance/calc"
)

// maxScheduleRows bounds amortization output; rows are allocated before the
// engine's collection limit can inspect the result.
const maxScheduleRows = 10_000

func loanFunctions() []sel.FunctionSpec {
	return []sel.FunctionSpec{
		{Name: FunctionPMT, MinArgs: argsThree, MaxArgs: argsThree, Result: sel.ValueTypeDecimal, Eval: evalPMT},
		{
			Name:    FunctionRemainingBalance,
			MinArgs: argsFour,
			MaxArgs: argsFour,
			Result:  sel.ValueTypeDecimal,
			Eval:    evalRemainingBalance,
		},
		{
			Name:    FunctionInterestPayment,
			MinArgs: argsFour,
			MaxArgs: argsFour,
			Result:  sel.ValueTypeDecimal,
			Eval:    evalInterestPayment,
		},
		{
			Name:    FunctionPrincipalPayment,
			MinArgs: argsFour,
			MaxArgs: argsFour,
			Result:  sel.ValueTypeDecimal,
			Eval:    evalPrincipalPayment,
		},
		{
			Name:    FunctionAmortizationSchedule,
			MinArgs: argsThree,
			MaxArgs: argsFour,
			Result:  sel.ValueTypeArray,
			Eval:    evalAmortizationSchedule,
		},
		{Name: FunctionAPR, MinArgs: argsThree, MaxArgs: argsFour, Result: sel.ValueTypeDecimal, Eval: evalAPR},
		{Name: FunctionNPV, MinArgs: argsTwo, MaxArgs: argsTwo, Result: sel.ValueTypeDecimal, Eval: evalNPV},
		{Name: FunctionIRR, MinArgs: argsOne, MaxArgs: argsOne, Result: sel.ValueTypeDecimal, Eval: evalIRR},
		{
			Name:    FunctionEffectiveAnnualRate,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  sel.ValueTypeDecimal,
			Eval:    evalEffectiveAnnualRate,
		},
	}
}

func loanRatePeriodsPrincipal(args []sel.Value) (float64, int64, float64, error) {
	rate, err := sel.FloatArg(args, 0, "periodic rate")
	if err != nil {
		return 0, 0, 0, err
	}
	periods, err := positiveIntArg(args, 1, "periods")
	if err != nil {
		return 0, 0, 0, err
	}
	principal, err := positiveFloatArg(args, 2, "principal")
	if err != nil {
		return 0, 0, 0, err
	}
	return rate, periods, principal, nil
}

func evalPMT(args []sel.Value) (sel.Value, error) {
	rate, periods, principal, err := loanRatePeriodsPrincipal(args)
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.LoanPayment(rate, periods, principal))
}

func evalRemainingBalance(args []sel.Value) (sel.Value, error) {
	rate, periods, principal, err := loanRatePeriodsPrincipal(args)
	if err != nil {
		return sel.Value{}, err
	}
	paidPeriods, err := nonNegativeIntArg(args, fourthArg, "paid periods")
	if err != nil {
		return sel.Value{}, err
	}
	payment := calc.LoanPayment(rate, periods, principal)
	return sel.NewDecimalValueFromFloat(calc.RemainingLoanBalance(rate, paidPeriods, principal, payment))
}

func evalInterestPayment(args []sel.Value) (sel.Value, error) {
	rate, periods, principal, err := loanRatePeriodsPrincipal(args)
	if err != nil {
		return sel.Value{}, err
	}
	period, err := positiveIntArg(args, fourthArg, "period")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.LoanInterestPayment(rate, periods, period, principal))
}

func evalPrincipalPayment(args []sel.Value) (sel.Value, error) {
	rate, periods, principal, err := loanRatePeriodsPrincipal(args)
	if err != nil {
		return sel.Value{}, err
	}
	period, err := positiveIntArg(args, fourthArg, "period")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.LoanPrincipalPayment(rate, periods, period, principal))
}

func evalAmortizationSchedule(args []sel.Value) (sel.Value, error) {
	rate, periods, principal, err := loanRatePeriodsPrincipal(args)
	if err != nil {
		return sel.Value{}, err
	}
	maxRows := periods
	if len(args) == argsFour {
		maxRows, err = positiveIntArg(args, fourthArg, "max rows")
		if err != nil {
			return sel.Value{}, err
		}
		if maxRows > periods {
			maxRows = periods
		}
	}
	// Each row is allocated before the engine's collection limit can see the
	// result, so the row count needs its own hard bound.
	if maxRows > maxScheduleRows {
		return sel.Value{}, sel.InvalidArgument(
			fmt.Sprintf(
				"amortization schedule is capped at %d rows; pass an explicit max rows argument",
				maxScheduleRows,
			),
		)
	}
	return sel.Value{
		Type:  sel.ValueTypeArray,
		Value: calc.BuildAmortizationRows(rate, periods, principal, maxRows),
	}, nil
}

func evalAPR(args []sel.Value) (sel.Value, error) {
	principal, err := positiveFloatArg(args, 0, "principal")
	if err != nil {
		return sel.Value{}, err
	}
	payment, err := positiveFloatArg(args, 1, "payment")
	if err != nil {
		return sel.Value{}, err
	}
	periods, err := positiveIntArg(args, 2, "periods")
	if err != nil {
		return sel.Value{}, err
	}
	paymentsPerYear := int64(12)
	if len(args) == argsFour {
		paymentsPerYear, err = positiveIntArg(args, fourthArg, "payments per year")
		if err != nil {
			return sel.Value{}, err
		}
	}
	return sel.NewDecimalValueFromFloat(calc.AnnualPercentageRate(principal, payment, periods, paymentsPerYear))
}

func evalNPV(args []sel.Value) (sel.Value, error) {
	rate, err := sel.FloatArg(args, 0, "discount rate")
	if err != nil {
		return sel.Value{}, err
	}
	amounts, err := cashflowFloats(args, 1)
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.NetPresentValue(rate, amounts))
}

func evalIRR(args []sel.Value) (sel.Value, error) {
	amounts, err := cashflowFloats(args, 0)
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.InternalRateOfReturn(amounts))
}

func evalEffectiveAnnualRate(args []sel.Value) (sel.Value, error) {
	nominalRate, err := sel.FloatArg(args, 0, "nominal rate")
	if err != nil {
		return sel.Value{}, err
	}
	compounds, err := positiveFloatArg(args, 1, "compounds per year")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.NewDecimalValueFromFloat(calc.EffectiveAnnualRate(nominalRate, compounds))
}

func cashflowFloats(args []sel.Value, index int) ([]float64, error) {
	values, err := sel.ArrayArg(args, index, "cashflows")
	if err != nil {
		return nil, err
	}
	cashflows := make([]float64, len(values))
	for i, value := range values {
		cashflow, err := sel.NumericFloat(value, "cashflow")
		if err != nil {
			return nil, err
		}
		cashflows[i] = cashflow
	}
	return cashflows, nil
}
