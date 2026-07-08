package sel

import (
	"context"
	"errors"
)

// Evaluate parses and evaluates expression under DefaultLimits. The caller's
// variable map is never mutated.
func Evaluate(parser *Parser, expression string, vars map[string]Value) (*EvaluationResult, error) {
	if expression == "" {
		return nil, errors.New("empty expression provided")
	}

	expr, err := expressionFor(parser, expression)
	if err != nil {
		return nil, err
	}
	return evaluateExpressionNode(expr, vars)
}

func expressionFor(parser *Parser, expression string) (ExpressionNode, error) {
	if parser == nil {
		newParser, err := NewParser(NewLexer(expression))
		if err != nil {
			return nil, err
		}
		return newParser.Parse()
	}
	return parser.expressionForEvaluation()
}

func evaluateExpressionNode(expr ExpressionNode, vars map[string]Value) (*EvaluationResult, error) {
	return evaluateExpressionNodeWithLimits(expr, vars, DefaultLimits())
}

func evaluateExpressionNodeWithLimits(
	expr ExpressionNode,
	vars map[string]Value,
	limits Limits,
) (*EvaluationResult, error) {
	state := newEvalState(copyEvaluationContext(vars), resolveLimits(limits), context.Background(), nil)
	return expr.Evaluate(state)
}
