package sel

import "errors"

func Evaluate(parser *Parser, expression string, context map[string]Value) (*EvaluationResult, error) {
	if expression == "" {
		return nil, errors.New("empty expression provided")
	}

	if parser == nil {
		lexer := NewLexer(expression)
		var err error
		parser, err = NewParser(lexer)
		if err != nil {
			return nil, err
		}
		return evaluateParsedExpression(parser, context)
	}

	expr, err := parser.expressionForEvaluation()
	if err != nil {
		return nil, err
	}

	return evaluateExpressionNode(expr, context)
}

func evaluateParsedExpression(parser *Parser, context map[string]Value) (*EvaluationResult, error) {
	expr, err := parser.Parse()
	if err != nil {
		return nil, err
	}
	return evaluateExpressionNode(expr, context)
}

func evaluateExpressionNode(expr ExpressionNode, context map[string]Value) (*EvaluationResult, error) {
	return evaluateExpressionNodeWithLimits(expr, context, Limits{})
}

func evaluateExpressionNodeWithLimits(expr ExpressionNode, context map[string]Value, limits Limits) (*EvaluationResult, error) {
	context = attachRuntimeState(context, limits)
	result, err := expr.Evaluate(context)
	if err != nil {
		return nil, err
	}
	return result, nil
}
