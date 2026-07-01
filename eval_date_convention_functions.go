package sel

import (
	"time"

	seleval "github.com/mikills/sel/eval"
)

func evaluateMonthsBetweenFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionMonthsBetween, 2); err != nil {
		return nil, err
	}
	start, end, err := twoDateArguments(node, context, FunctionMonthsBetween)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeInteger, seleval.MonthsBetween(start, end)), nil
}

func evaluateAddMonthsFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentCount(node, FunctionAddMonths, 2); err != nil {
		return nil, err
	}
	date, err := evaluatedDateArgument(node.Arguments[0], context, FunctionAddMonths)
	if err != nil {
		return nil, err
	}
	months, err := integerFunctionArgument(node, context, 1, "months")
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeDate, date.AddDate(0, int(months), 0)), nil
}

func evaluateDayCountFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionDayCount, argCountTwo, argCountThree); err != nil {
		return nil, err
	}
	start, end, err := twoDateArguments(node, context, FunctionDayCount)
	if err != nil {
		return nil, err
	}
	convention := "ACT/365"
	if len(node.Arguments) == argCountThree {
		convention, err = stringFunctionArgument(node, context, 2, "day count convention")
		if err != nil {
			return nil, err
		}
	}
	days, err := seleval.DayCountByConvention(start, end, convention)
	if err != nil {
		return nil, err
	}
	return decimalResultFromFloat(days)
}

func twoDateArguments(node *FunctionCallNode, context map[string]Value, functionName string) (time.Time, time.Time, error) {
	start, err := evaluatedDateArgument(node.Arguments[0], context, functionName)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := evaluatedDateArgument(node.Arguments[1], context, functionName)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, end, nil
}
