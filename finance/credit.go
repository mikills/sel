package finance

import (
	"fmt"

	"github.com/mikills/sel"
	calc "github.com/mikills/sel/finance/calc"
)

func creditFunctions() []sel.FunctionSpec {
	return []sel.FunctionSpec{
		{
			Name:    FunctionDTI,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  sel.ValueTypeDecimal,
			Eval:    ratioBinding("monthly debt", "monthly income"),
		},
		{
			Name:    FunctionLTV,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  sel.ValueTypeDecimal,
			Eval:    ratioBinding("loan amount", "collateral value"),
		},
		{
			Name:    FunctionUtilization,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  sel.ValueTypeDecimal,
			Eval:    ratioBinding("balance", "credit limit"),
		},
		{Name: FunctionExpectedLoss, MinArgs: argsThree, MaxArgs: argsThree, Result: "", Eval: evalExpectedLoss},
		{Name: FunctionRiskGrade, MinArgs: argsOne, MaxArgs: argsOne, Result: sel.ValueTypeString, Eval: evalRiskGrade},
		{
			Name:    FunctionPercent,
			MinArgs: argsOne,
			MaxArgs: argsOne,
			Result:  sel.ValueTypeDecimal,
			Eval:    scaleBinding(100),
		},
		{
			Name:    FunctionBPS,
			MinArgs: argsOne,
			MaxArgs: argsOne,
			Result:  sel.ValueTypeDecimal,
			Eval:    scaleBinding(10_000),
		},
		{Name: FunctionRate, MinArgs: argsOne, MaxArgs: argsTwo, Result: sel.ValueTypeDecimal, Eval: evalRate},
	}
}

func scaleBinding(basis int64) func([]sel.Value) (sel.Value, error) {
	return func(args []sel.Value) (sel.Value, error) {
		value, err := sel.DecimalArg(args, 0, "value")
		if err != nil {
			return sel.Value{}, err
		}
		return sel.NewDecimalValue(sel.NewDecimalFromRat(calc.ScaleByBasis(value.Rat(), basis))), nil
	}
}

func evalRate(args []sel.Value) (sel.Value, error) {
	value, err := sel.DecimalArg(args, 0, "rate value")
	if err != nil {
		return sel.Value{}, err
	}
	if len(args) == 1 {
		return sel.NewDecimalValue(value), nil
	}
	unit, err := sel.StringArg(args, 1, "rate unit")
	if err != nil {
		return sel.Value{}, err
	}
	switch unit {
	case "decimal", "ratio":
		return sel.NewDecimalValue(value), nil
	case "percent", "%":
		return sel.NewDecimalValue(sel.NewDecimalFromRat(calc.ScaleByBasis(value.Rat(), 100))), nil
	case "bps", "basisPoints":
		return sel.NewDecimalValue(sel.NewDecimalFromRat(calc.ScaleByBasis(value.Rat(), 10_000))), nil
	default:
		return sel.Value{}, sel.InvalidArgument(fmt.Sprintf("unsupported rate unit %q", unit))
	}
}

func ratioBinding(numeratorName, denominatorName string) func([]sel.Value) (sel.Value, error) {
	return func(args []sel.Value) (sel.Value, error) {
		numerator, err := sel.DecimalArg(args, 0, numeratorName)
		if err != nil {
			return sel.Value{}, err
		}
		denominator, err := sel.DecimalArg(args, 1, denominatorName)
		if err != nil {
			return sel.Value{}, err
		}
		value, err := calc.Ratio(numerator.Rat(), denominator.Rat())
		if err != nil {
			return sel.Value{}, sel.InvalidArgument(err.Error())
		}
		return sel.NewDecimalValue(sel.NewDecimalFromRat(value)), nil
	}
}

func evalExpectedLoss(args []sel.Value) (sel.Value, error) {
	pd, err := sel.DecimalArg(args, 0, "probability of default")
	if err != nil {
		return sel.Value{}, err
	}
	lgd, err := sel.DecimalArg(args, 1, "loss given default")
	if err != nil {
		return sel.Value{}, err
	}
	ead, money, isMoney, err := exposureDecimal(args, 2)
	if err != nil {
		return sel.Value{}, err
	}
	loss := sel.NewDecimalFromRat(calc.ExpectedLoss(pd.Rat(), lgd.Rat(), ead.Rat()))
	if isMoney {
		money.Amount = loss
		return sel.Value{Type: sel.ValueTypeMoney, Value: money}, nil
	}
	return sel.NewDecimalValue(loss), nil
}

func exposureDecimal(args []sel.Value, index int) (sel.Decimal, sel.Money, bool, error) {
	arg, err := sel.ArgAt(args, index, "exposure at default")
	if err != nil {
		return sel.Decimal{}, sel.Money{}, false, err
	}
	if money, ok := sel.AsMoney(arg); ok {
		return money.Amount, money, true, nil
	}
	decimal, err := sel.DecimalArg(args, index, "exposure at default")
	if err != nil {
		return sel.Decimal{}, sel.Money{}, false, err
	}
	return decimal, sel.Money{}, false, nil
}

func evalRiskGrade(args []sel.Value) (sel.Value, error) {
	score, err := sel.IntArg(args, 0, "score")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.Value{Type: sel.ValueTypeString, Value: calc.RiskGrade(score)}, nil
}
