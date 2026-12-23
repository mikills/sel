package sel

import (
	"fmt"
	"time"
)

func evaluateDateFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	if len(node.Arguments) != 1 {
		return nil, fmt.Errorf("date function requires exactly 1 argument (a string in YYYY-MM-DD format)")
	}

	argResult, err := context.evaluate(node.Arguments[0])
	if err != nil {
		return nil, err
	}
	if argResult.Type != ValueTypeString {
		return nil, fmt.Errorf("date function requires a string argument, got %s", argResult.Type)
	}

	dateStr, ok := argResult.Value.(string)
	if !ok {
		return nil, fmt.Errorf("type assertion failed for string")
	}
	date, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %s", err)
	}

	return newEvaluationResult(ValueTypeDate, date), nil
}

func evaluateDateDiffFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	if len(node.Arguments) != 2 {
		return nil, fmt.Errorf("dateDiff function requires exactly 2 arguments (two dates)")
	}

	firstDate, err := evaluatedDateArgument(node.Arguments[0], context, FunctionDateDiff)
	if err != nil {
		return nil, err
	}
	secondDate, err := evaluatedDateArgument(node.Arguments[1], context, FunctionDateDiff)
	if err != nil {
		return nil, err
	}

	diff := int64(firstDate.Sub(secondDate).Hours() / 24)
	return newEvaluationResult(ValueTypeInteger, diff), nil
}

func evaluateDateYearFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	date, err := singleDateArgument(node, context, FunctionYear)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeInteger, int64(date.Year())), nil
}

func evaluateDateMonthFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	date, err := singleDateArgument(node, context, FunctionMonth)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeInteger, int64(date.Month())), nil
}

func evaluateDateDayFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	date, err := singleDateArgument(node, context, FunctionDay)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeInteger, int64(date.Day())), nil
}

func singleDateArgument(node *FunctionCallNode, context *evalState, functionName string) (time.Time, error) {
	if len(node.Arguments) != 1 {
		return time.Time{}, fmt.Errorf("%s function requires exactly 1 argument (a date)", functionName)
	}
	return evaluatedDateArgument(node.Arguments[0], context, functionName)
}

func evaluatedDateArgument(argument ExpressionNode, context *evalState, functionName string) (time.Time, error) {
	result, err := context.evaluate(argument)
	if err != nil {
		return time.Time{}, err
	}
	// A host passes a date as ISO text.
	if result, err = annotatedResult(ValueTypeDate, result); err != nil {
		return time.Time{}, err
	}
	if result.Type != ValueTypeDate {
		return time.Time{}, diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s function requires date arguments, got %s", functionName, result.Type))
	}

	date, ok := result.Value.(time.Time)
	if !ok {
		return time.Time{}, fmt.Errorf(errTypeAssertionDate)
	}
	return date, nil
}
