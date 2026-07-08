package sel

import (
	"fmt"
	"strings"
)

type FunctionDefinitionNode struct {
	Name       string
	Parameters []string
	Body       ExpressionNode
	Pos        int
	Line       int
}

func (f *FunctionDefinitionNode) String() string {
	return fmt.Sprintf("fn %s(%s) { %s }", f.Name, strings.Join(f.Parameters, ", "), f.Body.String())
}

func (f *FunctionDefinitionNode) Evaluate(context *evalState) (*EvaluationResult, error) {
	if err := context.tick(); err != nil {
		return nil, err
	}
	if _, exists := context.functions()[f.Name]; exists {
		return nil, fmt.Errorf("cannot redefine built-in function: %s", f.Name)
	}
	function := &UserFunction{
		Name:       f.Name,
		Parameters: append([]string(nil), f.Parameters...),
		Body:       f.Body,
		Closure:    copyEvaluationContext(context.scope),
	}
	value := Value{Type: ValueTypeFunction, Value: function}
	context.scope[f.Name] = value
	return newEvaluationResult(ValueTypeFunction, function), nil
}

type UserFunction struct {
	Name       string
	Parameters []string
	Body       ExpressionNode
	Closure    map[string]Value
}

func evaluateUserFunctionCall(
	function *UserFunction,
	call *FunctionCallNode,
	context *evalState,
) (*EvaluationResult, error) {
	if len(call.Arguments) != len(function.Parameters) {
		return nil, fmt.Errorf(
			"function %s requires exactly %d arguments, got %d",
			function.Name,
			len(function.Parameters),
			len(call.Arguments),
		)
	}
	callScope := copyEvaluationContext(function.Closure)
	for index, parameter := range function.Parameters {
		argument, err := call.Arguments[index].Evaluate(context)
		if err != nil {
			return nil, fmt.Errorf("error evaluating argument %s for function %s: %w", parameter, function.Name, err)
		}
		callScope[parameter] = Value{Type: argument.Type, Value: argument.Value}
	}
	if err := context.enterCall(); err != nil {
		return nil, err
	}
	defer context.leaveCall()
	return function.Body.Evaluate(context.withScope(callScope))
}

func lookupUserFunction(context map[string]Value, name string) (*UserFunction, bool, error) {
	if strings.Contains(name, ".") {
		return nil, false, nil
	}
	value, ok := context[name]
	if !ok || value.Type != ValueTypeFunction {
		return nil, false, nil
	}
	function, ok := value.Value.(*UserFunction)
	if !ok {
		return nil, false, fmt.Errorf("function %s has unsupported runtime value %T", name, value.Value)
	}
	return function, true, nil
}
