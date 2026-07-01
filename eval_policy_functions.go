package sel

import "fmt"

const (
	minimumGradeArguments = argCountFour
	gradePairWidth        = argCountTwo
	decisionReasonIndex   = argCountOne
	decisionMetricsIndex  = argCountTwo
	decisionActionsIndex  = argCountThree
)

func evaluateDecisionFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionDecision, argCountOne, argCountFour); err != nil {
		return nil, err
	}
	status, err := stringFunctionArgument(node, context, 0, "decision")
	if err != nil {
		return nil, err
	}
	payload := map[string]any{"decision": status}
	if err := addOptionalDecisionField(payload, node, context, decisionReasonIndex, "reasons"); err != nil {
		return nil, err
	}
	if err := addOptionalDecisionField(payload, node, context, decisionMetricsIndex, "metrics"); err != nil {
		return nil, err
	}
	if err := addOptionalDecisionField(payload, node, context, decisionActionsIndex, "actions"); err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeMap, payload), nil
}

func addOptionalDecisionField(
	payload map[string]any,
	node *FunctionCallNode,
	context map[string]Value,
	index int,
	field string,
) error {
	if len(node.Arguments) <= index {
		return nil
	}
	result, err := evaluatedArgument(node, context, index)
	if err != nil {
		return err
	}
	payload[field] = result.Value
	return nil
}

func evaluateReasonFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionReason, argCountTwo, argCountThree); err != nil {
		return nil, err
	}
	condition, err := boolFunctionArgument(node, context, 0, "condition")
	if err != nil {
		return nil, err
	}
	code, err := stringFunctionArgument(node, context, 1, "reason code")
	if err != nil {
		return nil, err
	}
	message := code
	if len(node.Arguments) == argCountThree {
		message, err = stringFunctionArgument(node, context, 2, "reason message")
		if err != nil {
			return nil, err
		}
	}
	return newEvaluationResult(ValueTypeMap, map[string]any{
		"triggered": condition,
		"code":      code,
		"message":   message,
	}), nil
}

func evaluateFailIfFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if err := requireArgumentRange(node, FunctionFailIf, argCountTwo, argCountThree); err != nil {
		return nil, err
	}
	condition, err := boolFunctionArgument(node, context, 0, "condition")
	if err != nil {
		return nil, err
	}
	code, err := stringFunctionArgument(node, context, 1, "failure code")
	if err != nil {
		return nil, err
	}
	message := code
	if len(node.Arguments) == argCountThree {
		message, err = stringFunctionArgument(node, context, 2, "failure message")
		if err != nil {
			return nil, err
		}
	}
	return newEvaluationResult(ValueTypeMap, map[string]any{
		"failed":  condition,
		"code":    code,
		"message": message,
	}), nil
}

func evaluateGradeFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if len(node.Arguments) < minimumGradeArguments || len(node.Arguments)%gradePairWidth != 0 {
		return nil, fmt.Errorf("grade function requires value, threshold/grade pairs, and default grade")
	}
	value, err := decimalArgument(node, context, 0, "grade value")
	if err != nil {
		return nil, err
	}
	for index := 1; index < len(node.Arguments)-1; index += gradePairWidth {
		threshold, err := decimalArgument(node, context, index, "grade threshold")
		if err != nil {
			return nil, err
		}
		if value.Cmp(threshold) >= 0 {
			return evaluatedArgument(node, context, index+1)
		}
	}
	return evaluatedArgument(node, context, len(node.Arguments)-1)
}
