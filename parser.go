package sel

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

const (
	expectedExpression = "expression"

	// Precedence levels
	LOWEST      = iota
	CONDITIONAL // IF-THEN-ELSE
	LOGICAL_OR  // OR
	LOGICAL_AND // AND
	COMPARISON  // ==, !=, <, >, <=, >=
	SUM         // +, -
	PRODUCT     // *, /, %
	PREFIX      // -X, NOT X
	PAREN       // ( valid expression* )
)

const (
	// value types
	ValueTypeInteger  = "integer"
	ValueTypeFloat    = "float"
	ValueTypeString   = "string"
	ValueTypeBool     = "bool"
	ValueTypeArray    = "array"
	ValueTypeDate     = "date"
	ValueTypeFunction = "function"
	ValueTypeMap      = "map"
	ValueTypeDecimal  = "decimal"
	ValueTypeMoney    = "money"
)

var valueTypeAliases = map[string]string{
	ValueTypeInteger:  ValueTypeInteger,
	"int":             ValueTypeInteger,
	ValueTypeFloat:    ValueTypeFloat,
	ValueTypeString:   ValueTypeString,
	ValueTypeBool:     ValueTypeBool,
	"boolean":         ValueTypeBool,
	ValueTypeArray:    ValueTypeArray,
	ValueTypeDate:     ValueTypeDate,
	ValueTypeFunction: ValueTypeFunction,
	ValueTypeMap:      ValueTypeMap,
	ValueTypeDecimal:  ValueTypeDecimal,
	ValueTypeMoney:    ValueTypeMoney,
}

func canonicalValueType(typeName string) (string, bool) {
	canonical, ok := valueTypeAliases[strings.ToLower(typeName)]
	return canonical, ok
}

const (
	// allowed functions
	FunctionFilter    = "filter"   // filter(array, expression)
	FunctionLen       = "len"      // len(array)
	FunctionSum       = "sum"      // sum(array)
	FunctionSort      = "sort"     // sort(array)
	FunctionDate      = "date"     // date("2006-01-02")
	FunctionDateDiff  = "dateDiff" // dateDiff("2006-01-02", "2006-01-02")
	FunctionYear      = "year"     // year("2006-01-02")
	FunctionMonth     = "month"    // month("2006-01-02")
	FunctionDay       = "day"      // day("2006-01-02")
	FunctionMin       = "min"      // min(array)
	FunctionMax       = "max"      // max(array)
	FunctionAvg       = "avg"      // avg(array)
	FunctionGet       = "get"      // get(map, key, default)
	FunctionDecimal   = "decimal"  // decimal(string|number)
	FunctionMoney     = "money"    // money(amount, currency)
	FunctionAmount    = "amount"   // amount(money)
	FunctionCurrency  = "currency" // currency(money)
	FunctionRound     = "round"    // round(decimal|money, places)
	FunctionFloor     = "floor"    // floor(decimal|money, places)
	FunctionCeil      = "ceil"     // ceil(decimal|money, places)
	FunctionBankers   = "bankersRound"
	FunctionRoundUp   = "roundUp"
	FunctionRoundDown = "roundDown"

	FunctionPMT                  = "pmt"
	FunctionRemainingBalance     = "remainingBalance"
	FunctionInterestPayment      = "interestPayment"
	FunctionPrincipalPayment     = "principalPayment"
	FunctionAmortizationSchedule = "amortizationSchedule"
	FunctionAPR                  = "apr"
	FunctionNPV                  = "npv"
	FunctionIRR                  = "irr"
	FunctionEffectiveAnnualRate  = "effectiveAnnualRate"

	FunctionDTI          = "dti"
	FunctionLTV          = "ltv"
	FunctionUtilization  = "utilization"
	FunctionExpectedLoss = "expectedLoss"
	FunctionRiskGrade    = "riskGrade"

	FunctionSigmoid                = "sigmoid"
	FunctionLogit                  = "logit"
	FunctionOdds                   = "odds"
	FunctionProbabilityFromOdds    = "probabilityFromOdds"
	FunctionBayesUpdate            = "bayesUpdate"
	FunctionBetaMean               = "betaMean"
	FunctionBetaPosteriorAlpha     = "betaPosteriorAlpha"
	FunctionBetaPosteriorBeta      = "betaPosteriorBeta"
	FunctionBetaBinomialPredictive = "betaBinomialPredictive"
	FunctionNormalCDF              = "normalCDF"
	FunctionZScore                 = "zScore"
	FunctionLog                    = "log"
	FunctionExp                    = "exp"
	FunctionPow                    = "pow"

	FunctionMap         = "map"
	FunctionReduce      = "reduce"
	FunctionCount       = "count"
	FunctionAny         = "any"
	FunctionAll         = "all"
	FunctionWeightedSum = "weightedSum"
	FunctionDot         = "dot"

	FunctionPercent = "percent"
	FunctionBPS     = "bps"
	FunctionRate    = "rate"

	FunctionMonthsBetween = "monthsBetween"
	FunctionAddMonths     = "addMonths"
	FunctionDayCount      = "dayCount"

	FunctionDecision = "decision"
	FunctionReason   = "reason"
	FunctionFailIf   = "failIf"
	FunctionGrade    = "grade"
)

var (
	dateFormat         = "2006-01-02"
	emptyElementsSlice = make([]ExpressionNode, 0)
)

var tokenPrecedence = map[TokenType]int{
	TokenIf:                 CONDITIONAL,
	TokenOr:                 LOGICAL_OR,
	TokenAnd:                LOGICAL_AND,
	TokenEqual:              COMPARISON,
	TokenNotEqual:           COMPARISON,
	TokenLessThan:           COMPARISON,
	TokenLessThanOrEqual:    COMPARISON,
	TokenGreaterThan:        COMPARISON,
	TokenGreaterThanOrEqual: COMPARISON,
	TokenPlus:               SUM,
	TokenMinus:              SUM,
	TokenMultiply:           PRODUCT,
	TokenDivide:             PRODUCT,
	TokenModulo:             PRODUCT,
	TokenNot:                PREFIX,
	TokenLeftParen:          PAREN,
}

func getTokenPrecedence(token Token) int {
	if precedence, ok := tokenPrecedence[token.Type]; ok {
		return precedence
	}
	return LOWEST
}

// Parser is based on the Pratt parssing technique
// https://en.wikipedia.org/wiki/Operator-precedence_parser#Pratt_parsing
type Parser struct {
	tokens       []Token
	currentToken int // current token index
	errors       []ExpressionError
	source       string

	evaluationExpression ExpressionNode
}

func NewParser(lexer *Lexer) (*Parser, error) {
	tokens, err := lexer.Lex()
	if err != nil {
		return nil, err
	}

	return &Parser{
		tokens:       tokens,
		currentToken: 0,
		errors:       []ExpressionError{},
		source:       lexer.input,
	}, nil
}

func (p *Parser) ParseStatements() (ExpressionNode, error) {
	statements := []ExpressionNode{}
	pos := p.getCurrentToken().Pos
	line := p.getCurrentToken().Line

	for p.getCurrentToken().Type != TokenEOF {
		expr, err := p.parseNextStatement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, expr)
		p.consumeStatementSeparator()
	}

	if len(statements) == 1 {
		return statements[0], nil
	}

	return &StatementListNode{
		Statements: statements,
		Pos:        pos,
		Line:       line,
	}, nil
}

func (p *Parser) parseNextStatement() (ExpressionNode, error) {
	switch p.getCurrentToken().Type {
	case TokenVarKeyword:
		return p.parseVariableAssignment()
	case TokenFnKeyword:
		return p.parseFunctionDefinition()
	default:
		return p.parseExpressionStatement()
	}
}

func (p *Parser) parseExpressionStatement() (ExpressionNode, error) {
	expr := ParseExpression(p, LOWEST)
	if expr != nil {
		return expr, nil
	}
	if p.HasErrors() {
		return nil, p.firstSyntaxError()
	}
	return nil, p.addExpectedError("failed to parse expression", p.getCurrentToken(), expectedExpression)
}

func (p *Parser) consumeStatementSeparator() {
	if p.getCurrentToken().Type == TokenSemicolon {
		p.advance()
	}
}

func (p *Parser) parseVariableAssignment() (ExpressionNode, error) {
	pos := p.getCurrentToken().Pos
	line := p.getCurrentToken().Line

	p.advance() // Consume 'var' token

	// Next token should be a variable name
	if p.getCurrentToken().Type != TokenVariable {
		return nil, p.addExpectedError("expected variable name after var", p.getCurrentToken(), "variable name")
	}

	varName := p.getCurrentToken().Value

	p.advance() // Consume variable name
	typeName, err := p.parseOptionalVariableType()
	if err != nil {
		return nil, err
	}

	// Next token should be =
	if p.getCurrentToken().Type != TokenAssignment {
		return nil, p.addExpectedError("expected = after variable name", p.getCurrentToken(), "=")
	}

	p.advance() // Consume =

	// Parse the expression on the right side
	expr := ParseExpression(p, LOWEST)
	if expr == nil {
		if p.HasErrors() {
			return nil, p.firstSyntaxError()
		}
		return nil, p.addExpectedError("expected expression after =", p.getCurrentToken(), expectedExpression)
	}

	return &VariableAssignmentNode{
		Name:       varName,
		TypeName:   typeName,
		Expression: expr,
		Pos:        pos,
		Line:       line,
	}, nil
}

func (p *Parser) parseOptionalVariableType() (string, error) {
	if p.getCurrentToken().Type != TokenColon {
		return "", nil
	}
	p.advance()
	if p.getCurrentToken().Type != TokenVariable {
		return "", p.addExpectedError("expected type name after :", p.getCurrentToken(), "type name")
	}
	typeName, ok := canonicalValueType(p.getCurrentToken().Value)
	if !ok {
		return "", p.addExpectedError(fmt.Sprintf("unknown variable type %q", p.getCurrentToken().Value), p.getCurrentToken(), "known value type")
	}
	p.advance()
	return typeName, nil
}

func (p *Parser) parseFunctionDefinition() (ExpressionNode, error) {
	pos := p.getCurrentToken().Pos
	line := p.getCurrentToken().Line
	p.advance() // consume 'fn'

	if p.getCurrentToken().Type != TokenVariable {
		return nil, p.addExpectedError("expected function name after fn", p.getCurrentToken(), "function name")
	}
	name := p.getCurrentToken().Value
	if strings.Contains(name, ".") {
		return nil, p.addExpectedError("function name cannot contain dots", p.getCurrentToken(), "simple function name")
	}
	p.advance() // consume name

	params, err := p.parseFunctionParameters(line, pos)
	if err != nil {
		return nil, err
	}
	body, err := p.parseFunctionBody(line, pos)
	if err != nil {
		return nil, err
	}
	return &FunctionDefinitionNode{Name: name, Parameters: params, Body: body, Pos: pos, Line: line}, nil
}

func (p *Parser) parseFunctionBody(line, pos int) (ExpressionNode, error) {
	bodyToken := p.getCurrentToken()
	if bodyToken.Type != TokenMap {
		return nil, p.addExpectedError("expected function body after parameters", bodyToken, "{ expression }")
	}
	bodyStart, bodyEnd := delimitedContentRange(bodyToken.Value)
	bodyStart, bodyEnd = trimSpaceRange(bodyToken.Value, bodyStart, bodyEnd)
	if bodyStart >= bodyEnd {
		return nil, p.addExpectedError("function body cannot be empty", bodyToken, expectedExpression)
	}
	body, err := parseExpressionRange(bodyToken.Value, bodyStart, bodyEnd)
	if err != nil {
		var diagnostic DiagnosticError
		if errors.As(err, &diagnostic) {
			return nil, diagnostic
		}
		return nil, p.addExpectedError("error parsing function body: "+err.Error(), bodyToken, "valid function body expression")
	}
	p.advance()
	return body, nil
}

func (p *Parser) parseFunctionParameters(line, pos int) ([]string, error) {
	if p.getCurrentToken().Type != TokenLeftParen {
		return nil, p.addExpectedError("expected ( after function name", p.getCurrentToken(), "(")
	}
	p.advance() // consume '('
	params := make([]string, 0)
	seen := make(map[string]struct{})
	if p.getCurrentToken().Type == TokenRightParen {
		p.advance()
		return params, nil
	}
	for {
		if p.getCurrentToken().Type != TokenVariable {
			return nil, p.addExpectedError("expected parameter name", p.getCurrentToken(), "parameter name")
		}
		name := p.getCurrentToken().Value
		if strings.Contains(name, ".") {
			return nil, p.addExpectedError("parameter name cannot contain dots", p.getCurrentToken(), "simple parameter name")
		}
		if _, ok := seen[name]; ok {
			return nil, p.addExpectedError(fmt.Sprintf("duplicate parameter %s", name), p.getCurrentToken(), "unique parameter name")
		}
		seen[name] = struct{}{}
		params = append(params, name)
		p.advance()
		if p.getCurrentToken().Type == TokenRightParen {
			p.advance()
			return params, nil
		}
		if p.getCurrentToken().Type != TokenComma {
			return nil, p.addExpectedError("expected comma or ) after parameter", p.getCurrentToken(), ", or )")
		}
		p.advance()
	}
}

func (p *Parser) Parse() (ExpressionNode, error) {
	return p.ParseStatements()
}

func (p *Parser) expressionForEvaluation() (ExpressionNode, error) {
	if p.evaluationExpression != nil {
		return p.evaluationExpression, nil
	}
	p.resetForParse()
	expr, err := p.Parse()
	if err != nil {
		return nil, err
	}
	p.evaluationExpression = expr
	return expr, nil
}

func (p *Parser) resetForParse() {
	p.currentToken = 0
	p.errors = p.errors[:0]
}

func (p *Parser) advance() {
	if p.currentToken < len(p.tokens) {
		p.currentToken++
	}
}

func (p *Parser) getCurrentToken() Token {
	if p.currentToken >= len(p.tokens) {
		return Token{Type: TokenEOF}
	}
	return p.tokens[p.currentToken]
}

func (p *Parser) HasErrors() bool {
	return len(p.errors) > 0
}

func (p *Parser) GetErrors() []ExpressionError {
	return p.errors
}

func (p *Parser) addError(errorType string, message string, pos int) {
	p.addExpressionError(errorType, message, pos, p.getCurrentToken(), "")
}

type (
	prefixParseFn func(parser *Parser, token Token) ExpressionNode
	infixParseFn  func(parser *Parser, left ExpressionNode, token Token) ExpressionNode
)

func ParseExpression(parser *Parser, precedence int) ExpressionNode {
	token := parser.getCurrentToken()
	parser.advance()

	prefixFn := getPrefixParseFn(parser, token)
	if prefixFn == nil {
		parser.addExpectedError(fmt.Sprintf("no prefix parse function for %s found", tokenDisplay(token)), token, expectedExpression)
		return nil
	}

	leftExp := prefixFn(parser, token)
	if leftExp == nil {
		return nil
	}

	for precedence < getTokenPrecedence(parser.getCurrentToken()) {
		token := parser.getCurrentToken()

		infixFn := getInfixParseFn(parser, token)
		if infixFn == nil {
			break
		}

		parser.advance()
		leftExp = infixFn(parser, leftExp, token)
		if leftExp == nil {
			return nil
		}
	}

	return leftExp
}

// infixParseFns -> binary operators
func getInfixParseFn(parser *Parser, token Token) infixParseFn {
	switch token.Type {
	case TokenPlus, TokenMinus, TokenMultiply, TokenDivide, TokenModulo, TokenEqual, TokenNotEqual,
		TokenLessThan, TokenLessThanOrEqual, TokenGreaterThan, TokenGreaterThanOrEqual,
		TokenAnd, TokenOr:
		return func(parser *Parser, left ExpressionNode, token Token) ExpressionNode {
			precedence := getTokenPrecedence(token)
			right := ParseExpression(parser, precedence)
			if right == nil {
				return nil
			}
			return &BinaryOpNode{
				Left:  left,
				Op:    token.Type,
				Right: right,
				Pos:   token.Pos,
				Line:  token.Line,
			}

		}

	case TokenThen, TokenElse:
		return nil

	default:
		parser.addExpectedError(fmt.Sprintf("no infix parse function for %s found", tokenDisplay(token)), token, "operator")
		return nil
	}
}

const (
	dateLengthYMD = len("2006-01-02") // YYYY-MM-DD is exactly 10 chars
	dateDelim1    = len("2006")       // Position of first hyphen
	dateDelim2    = len("2006-01")    // Position of second hyphen
)

type StringRange struct {
	start, end int
}

// parserPool for reusing parser instances
var parserPool = sync.Pool{
	New: func() any {
		return &Parser{
			tokens:       make([]Token, 0, 32), // arbitrary initial size
			errors:       make([]ExpressionError, 0, 4),
			currentToken: 0,
		}
	},
}

// Get a parser from the pool
func getParserFromPool() *Parser {
	return parserPool.Get().(*Parser)
}

func returnParserToPool(p *Parser) {
	p.tokens = p.tokens[:0]
	p.errors = p.errors[:0]
	p.currentToken = 0
	p.source = ""
	p.evaluationExpression = nil
	parserPool.Put(p)
}

// parseExpressionRange parses an expression from a range within a string
func parseExpressionRange(source string, start, end int) (ExpressionNode, error) {
	if start >= end {
		return nil, nil
	}

	// get parser from pool
	subParser := getParserFromPool()
	defer returnParserToPool(subParser)

	// create lexer for this range
	content := source[start:end]
	lexer := NewLexer(content)
	tokens, err := lexer.Lex()
	if err != nil {
		return nil, err
	}

	// set up parser state
	subParser.tokens = tokens
	subParser.currentToken = 0
	subParser.source = content

	// parse and return result
	return subParser.Parse()
}

// isSimpleIntegerArray checks if the array contains only integers separated by commas
func isSimpleIntegerArray(s string, start, end int) bool {
	if start >= end {
		return false
	}

	for i := start; i < end; i++ {
		ch := s[i]
		// Allow only digits, commas, and whitespace
		if !((ch >= '0' && ch <= '9') || ch == ',' || ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r') {
			return false
		}
	}

	return true
}

// parseSimpleIntegerArray parses an array of integers with minimal allocations
func parseSimpleIntegerArray(token Token, start, end int) []ExpressionNode {
	s := token.Value

	// count commas to estimate array size
	commaCount := 0
	for i := start; i < end; i++ {
		if s[i] == ',' {
			commaCount++
		}
	}

	elements := make([]ExpressionNode, 0, commaCount+1)
	valueStart := start

	for i := start; i <= end; i++ {
		if i == end || s[i] == ',' {
			// found element boundary
			vs, ve := trimSpaceRange(s, valueStart, i)
			if vs < ve {
				// parse integer
				valStr := s[vs:ve]
				val, err := strconv.ParseInt(valStr, 10, 64)
				if err != nil {
					// not a valid integer, abandon fast path
					return nil
				}
				elements = append(elements, &IntegerNode{Value: val})
			}
			valueStart = i + 1
		}
	}

	return elements
}

func trimSpaceRange(s string, start, end int) (int, int) {
	newStart := trimLeftSpace(s, start, end)
	return newStart, trimRightSpace(s, newStart, end)
}

func trimLeftSpace(s string, start, end int) int {
	for start < end && isSpaceByte(s[start]) {
		start++
	}
	return start
}

func trimRightSpace(s string, start, end int) int {
	for end > start && isSpaceByte(s[end-1]) {
		end--
	}
	return end
}

func isSpaceByte(char byte) bool {
	return char == ' ' || char == '\t' || char == '\n' || char == '\r'
}

var errMsgCache = make(map[string]string)

func (p *Parser) addExpectedError(message string, token Token, expected string) error {
	p.addExpressionError(ErrSyntaxError, message, token.Pos, token, expected)
	return p.firstSyntaxError()
}

func (p *Parser) addExpressionError(errorType, message string, pos int, token Token, expected string) {
	cachedMsg, ok := errMsgCache[message]
	if !ok {
		errMsgCache[message] = message
		cachedMsg = message
	}
	line, column := lineColumnAt(p.source, pos)
	p.errors = append(p.errors, ExpressionError{
		Type:       errorType,
		Message:    cachedMsg,
		Pos:        pos,
		Line:       line,
		Column:     column,
		Unexpected: tokenDisplay(token),
		Expected:   expected,
	})
}

func (p *Parser) firstSyntaxError() error {
	if len(p.errors) == 0 {
		token := p.getCurrentToken()
		line, column := lineColumnAt(p.source, token.Pos)
		return DiagnosticError{
			Code:       CodeSyntaxError,
			Message:    "syntax error",
			Pos:        token.Pos,
			Line:       line,
			Column:     column,
			Unexpected: tokenDisplay(token),
			Expected:   expectedExpression,
		}
	}
	err := p.errors[0]
	return DiagnosticError{
		Code:       CodeSyntaxError,
		Message:    err.Message,
		Pos:        err.Pos,
		Line:       err.Line,
		Column:     err.Column,
		Unexpected: err.Unexpected,
		Expected:   err.Expected,
	}
}

func tokenDisplay(token Token) string {
	if token.Type == TokenEOF {
		return "EOF"
	}
	if token.Value != "" {
		return fmt.Sprintf("%q", token.Value)
	}
	if name, ok := tokenSyntaxNames[token.Type]; ok {
		return name
	}
	return fmt.Sprintf("token(%d)", token.Type)
}

var tokenSyntaxNames = map[TokenType]string{
	TokenError:              "error",
	TokenEOF:                "EOF",
	TokenNumber:             "number",
	TokenString:             "string",
	TokenVariable:           "variable",
	TokenRightParen:         ")",
	TokenLeftParen:          "(",
	TokenPlus:               "+",
	TokenMinus:              "-",
	TokenMultiply:           "*",
	TokenDivide:             "/",
	TokenModulo:             "%",
	TokenThen:               "THEN",
	TokenIf:                 "IF",
	TokenElse:               "ELSE",
	TokenAnd:                "AND",
	TokenOr:                 "OR",
	TokenNot:                "NOT",
	TokenEqual:              "==",
	TokenNotEqual:           "!=",
	TokenLessThan:           "<",
	TokenLessThanOrEqual:    "<=",
	TokenGreaterThan:        ">",
	TokenGreaterThanOrEqual: ">=",
	TokenTrue:               "TRUE",
	TokenFalse:              "FALSE",
	TokenArray:              "array",
	TokenComma:              ",",
	TokenRightBracket:       "]",
	TokenLeftBracket:        "[",
	TokenWhiteSpace:         "whitespace",
	TokenDot:                ".",
	TokenFunctionCall:       "function call",
	TokenDate:               "date",
	TokenMap:                "map",
	TokenColon:              ":",
	TokenLeftBrace:          "{",
	TokenRightBrace:         "}",
	TokenSemicolon:          ";",
	TokenVarKeyword:         "var",
	TokenFnKeyword:          "fn",
	TokenAssignment:         "=",
}
