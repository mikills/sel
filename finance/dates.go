package finance

import (
	"github.com/mikills/sel"
	calc "github.com/mikills/sel/finance/calc"
)

func dateFunctions() []sel.FunctionSpec {
	return []sel.FunctionSpec{
		{
			Name:    FunctionMonthsBetween,
			MinArgs: argsTwo,
			MaxArgs: argsTwo,
			Result:  sel.ValueTypeInteger,
			Eval:    evalMonthsBetween,
		},
		{Name: FunctionAddMonths, MinArgs: argsTwo, MaxArgs: argsTwo, Result: sel.ValueTypeDate, Eval: evalAddMonths},
		{
			Name:    FunctionDayCount,
			MinArgs: argsTwo,
			MaxArgs: argsThree,
			Result:  sel.ValueTypeDecimal,
			Eval:    evalDayCount,
		},
	}
}

func evalMonthsBetween(args []sel.Value) (sel.Value, error) {
	start, err := sel.DateArg(args, 0, "start date")
	if err != nil {
		return sel.Value{}, err
	}
	end, err := sel.DateArg(args, 1, "end date")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.Value{Type: sel.ValueTypeInteger, Value: calc.MonthsBetween(start, end)}, nil
}

func evalAddMonths(args []sel.Value) (sel.Value, error) {
	date, err := sel.DateArg(args, 0, "date")
	if err != nil {
		return sel.Value{}, err
	}
	months, err := sel.IntArg(args, 1, "months")
	if err != nil {
		return sel.Value{}, err
	}
	return sel.Value{Type: sel.ValueTypeDate, Value: calc.AddMonths(date, months)}, nil
}

func evalDayCount(args []sel.Value) (sel.Value, error) {
	start, err := sel.DateArg(args, 0, "start date")
	if err != nil {
		return sel.Value{}, err
	}
	end, err := sel.DateArg(args, 1, "end date")
	if err != nil {
		return sel.Value{}, err
	}
	convention := "ACT/365"
	if len(args) == argsThree {
		convention, err = sel.StringArg(args, thirdArg, "day count convention")
		if err != nil {
			return sel.Value{}, err
		}
	}
	days, err := calc.DayCountByConvention(start, end, convention)
	if err != nil {
		return sel.Value{}, sel.InvalidArgument(err.Error())
	}
	return sel.NewDecimalValueFromFloat(days)
}
