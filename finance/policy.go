package finance

import "github.com/mikills/sel"

func policyFunctions() []sel.FunctionSpec {
	return []sel.FunctionSpec{
		{Name: FunctionDecision, MinArgs: argsOne, MaxArgs: argsFour, Result: sel.ValueTypeMap, Eval: evalDecision},
		{
			Name:    FunctionReason,
			MinArgs: argsTwo,
			MaxArgs: argsThree,
			Result:  sel.ValueTypeMap,
			Eval:    signalBinding("triggered"),
		},
		{
			Name:    FunctionFailIf,
			MinArgs: argsTwo,
			MaxArgs: argsThree,
			Result:  sel.ValueTypeMap,
			Eval:    signalBinding("failed"),
		},
		{Name: FunctionGrade, MinArgs: argsFour, MaxArgs: argsVariadic, Result: "", Eval: evalGrade},
	}
}

func evalDecision(args []sel.Value) (sel.Value, error) {
	status, err := sel.StringArg(args, 0, "decision")
	if err != nil {
		return sel.Value{}, err
	}
	payload := map[string]any{"decision": status}
	for _, field := range []struct {
		index int
		name  string
	}{{secondArg, "reasons"}, {thirdArg, "metrics"}, {fourthArg, "actions"}} {
		if len(args) > field.index {
			payload[field.name] = args[field.index].Value
		}
	}
	return sel.Value{Type: sel.ValueTypeMap, Value: payload}, nil
}

// signalBinding builds reason/failIf, which share the shape (condition, code,
// optional message) and differ only in the boolean field name.
func signalBinding(conditionField string) func([]sel.Value) (sel.Value, error) {
	return func(args []sel.Value) (sel.Value, error) {
		condition, err := sel.BoolArg(args, 0, "condition")
		if err != nil {
			return sel.Value{}, err
		}
		code, err := sel.StringArg(args, 1, "code")
		if err != nil {
			return sel.Value{}, err
		}
		message := code
		if len(args) == argsThree {
			message, err = sel.StringArg(args, 2, "message")
			if err != nil {
				return sel.Value{}, err
			}
		}
		return sel.Value{Type: sel.ValueTypeMap, Value: map[string]any{
			conditionField: condition,
			"code":         code,
			"message":      message,
		}}, nil
	}
}

func evalGrade(args []sel.Value) (sel.Value, error) {
	if len(args)%2 != 0 {
		return sel.Value{}, sel.InvalidArgument(
			"grade function requires value, threshold/grade pairs, and default grade",
		)
	}
	value, err := sel.DecimalArg(args, 0, "grade value")
	if err != nil {
		return sel.Value{}, err
	}
	for index := 1; index < len(args)-1; index += 2 {
		threshold, err := sel.DecimalArg(args, index, "grade threshold")
		if err != nil {
			return sel.Value{}, err
		}
		if value.Cmp(threshold) >= 0 {
			return args[index+1], nil
		}
	}
	return args[len(args)-1], nil
}
