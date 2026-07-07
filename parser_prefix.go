package sel

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var prefixParseFns map[TokenType]prefixParseFn

func init() {
	prefixParseFns = map[TokenType]prefixParseFn{
		TokenNumber:       parseNumberPrefix,
		TokenDate:         parseDatePrefix,
		TokenVariable:     parseVariablePrefix,
		TokenString:       parseStringPrefix,
		TokenMinus:        parseUnaryPrefix,
		TokenNot:          parseUnaryPrefix,
		TokenLeftParen:    parseGroupedPrefix,
		TokenMap:          parseMapPrefix,
		TokenIf:           parseConditionalPrefix,
		TokenTrue:         parseTruePrefix,
		TokenFalse:        parseFalsePrefix,
		TokenArray:        parseArrayPrefix,
		TokenFunctionCall: parseFunctionCallPrefix,
	}
}

func getPrefixParseFn(_ *Parser, token Token) prefixParseFn {
	if parseFn, ok := prefixParseFns[token.Type]; ok {
		return parseFn
	}
	return nil
}

func parseNumberPrefix(parser *Parser, token Token) ExpressionNode {
	if strings.Contains(token.Value, ".") {
		return parseDecimalNode(parser, token)
	}
	return parseIntegerNode(parser, token)
}

// parseDecimalNode builds an exact Decimal literal from the source text. A
// literal decimal point makes the value exact; the float type only enters SEL
// through host context data or float-returning builtins.
func parseDecimalNode(parser *Parser, token Token) ExpressionNode {
	value, err := NewDecimalFromString(token.Value)
	if err != nil {
		parser.addError(ErrSyntaxError, fmt.Sprintf("invalid decimal: %s", token.Value), token.Pos)
		return nil
	}
	return &DecimalNode{Value: value, Raw: token.Value}
}

func parseIntegerNode(parser *Parser, token Token) ExpressionNode {
	val, err := strconv.ParseInt(token.Value, 10, 64)
	if err != nil {
		parser.addError(ErrSyntaxError, fmt.Sprintf("invalid integer: %s", token.Value), token.Pos)
		return nil
	}
	return &IntegerNode{Value: val}
}

func parseDatePrefix(parser *Parser, token Token) ExpressionNode {
	date, err := time.Parse(dateFormat, token.Value)
	if err != nil {
		parser.addError(ErrSyntaxError, fmt.Sprintf("invalid date format: %s", err), token.Pos)
		return nil
	}
	return &DateNode{Value: date, Raw: token.Value}
}

func parseVariablePrefix(_ *Parser, token Token) ExpressionNode {
	return &VariableNode{Name: token.Value, Path: token.Value}
}

func parseStringPrefix(_ *Parser, token Token) ExpressionNode {
	return &StringNode{Value: token.Value}
}

func parseUnaryPrefix(parser *Parser, token Token) ExpressionNode {
	right := ParseExpression(parser, PREFIX)
	if right == nil {
		return nil
	}
	return &PrefixOpNode{Op: token.Type, Right: right, Pos: token.Pos, Line: token.Line}
}

func parseGroupedPrefix(parser *Parser, token Token) ExpressionNode {
	expr := ParseExpression(parser, LOWEST)
	if expr == nil {
		return nil
	}
	if parser.getCurrentToken().Type != TokenRightParen {
		parser.addExpectedError("expected closing parenthesis", parser.getCurrentToken(), ")")
		return nil
	}
	parser.advance()
	return &GroupNode{Expr: expr, Pos: token.Pos, Line: token.Line}
}

func parseMapPrefix(parser *Parser, token Token) ExpressionNode {
	return parseMapToken(parser, token)
}

func parseConditionalPrefix(parser *Parser, token Token) ExpressionNode {
	condition := ParseExpression(parser, LOWEST)
	if condition == nil {
		return nil
	}
	thenBranch := parseRequiredBranch(parser, TokenThen, "expected THEN after condition")
	if thenBranch == nil {
		return nil
	}
	elseBranch := parseRequiredBranch(parser, TokenElse, "expected ELSE after THEN branch")
	if elseBranch == nil {
		return nil
	}

	return &ConditionalNode{
		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
		Pos:        token.Pos,
		Line:       token.Line,
	}
}

func parseRequiredBranch(parser *Parser, tokenType TokenType, errorMessage string) ExpressionNode {
	if parser.getCurrentToken().Type != tokenType {
		parser.addExpectedError(errorMessage, parser.getCurrentToken(), tokenDisplay(Token{Type: tokenType}))
		return nil
	}
	parser.advance()
	return ParseExpression(parser, LOWEST)
}

func parseTruePrefix(_ *Parser, token Token) ExpressionNode {
	return &BoolNode{Value: true, Pos: token.Pos, Line: token.Line}
}

func parseFalsePrefix(_ *Parser, token Token) ExpressionNode {
	return &BoolNode{Value: false, Pos: token.Pos, Line: token.Line}
}

func parseArrayPrefix(parser *Parser, token Token) ExpressionNode {
	return parseArrayToken(parser, token)
}

func parseFunctionCallPrefix(parser *Parser, token Token) ExpressionNode {
	arguments, ok := parseFunctionArguments(parser)
	if !ok {
		return nil
	}
	return &FunctionCallNode{
		FunctionName: token.Value,
		FunctionKey:  token.Value,
		Arguments:    arguments,
		Pos:          token.Pos,
		Line:         token.Line,
	}
}

func parseFunctionArguments(parser *Parser) ([]ExpressionNode, bool) {
	if parser.getCurrentToken().Type != TokenLeftParen {
		parser.addExpectedError("expected '(' after function name", parser.getCurrentToken(), "(")
		return nil, false
	}
	parser.advance()

	arguments := make([]ExpressionNode, 0)
	if parser.getCurrentToken().Type != TokenRightParen {
		var ok bool
		arguments, ok = parseDelimitedArguments(parser)
		if !ok {
			return nil, false
		}
	}

	if parser.getCurrentToken().Type != TokenRightParen {
		parser.addExpectedError("expected ')' after function arguments", parser.getCurrentToken(), ")")
		return nil, false
	}
	parser.advance()
	return arguments, true
}

func parseDelimitedArguments(parser *Parser) ([]ExpressionNode, bool) {
	arguments := make([]ExpressionNode, 0)
	for {
		argument := ParseExpression(parser, LOWEST)
		if argument == nil {
			return nil, false
		}
		arguments = append(arguments, argument)
		if parser.getCurrentToken().Type != TokenComma {
			return arguments, true
		}
		parser.advance()
	}
}
