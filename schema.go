package sel

import (
	"fmt"
	"maps"
	"strings"
)

type Schema struct {
	ID     string
	Fields map[string]SchemaField
}

type SchemaField struct {
	Type        string
	Nullable    bool
	Unit        string
	Currency    string
	Description string
}

type ValidationError struct {
	Code    string
	Message string
	Path    string
	Pos     int
}

func (e ValidationError) Error() string {
	if e.Path == "" {
		return fmt.Sprintf("%s: %s at position %d", e.Code, e.Message, e.Pos)
	}
	return fmt.Sprintf("%s: %s (%s) at position %d", e.Code, e.Message, e.Path, e.Pos)
}

type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
	if len(e) == 0 {
		return "validation failed"
	}
	if len(e) == 1 {
		return e[0].Error()
	}
	return fmt.Sprintf("validation failed with %d errors: %s", len(e), e[0].Error())
}

func Validate(expression string, schema *Schema) error {
	program, err := Compile(expression)
	if err != nil {
		return err
	}
	return ValidateProgram(program, schema)
}

func ValidateProgram(program *Program, schema *Schema) error {
	if program == nil || program.expr == nil {
		return fmt.Errorf("nil program")
	}
	validator := newSchemaValidator(schema)
	validator.validateNode(program.expr)
	if len(validator.errors) > 0 {
		return ValidationErrors(validator.errors)
	}
	return nil
}

type schemaValidator struct {
	schema    *Schema
	scope     validationScope
	functions map[string]userFunctionSignature
	errors    []ValidationError
}

type validationScope struct {
	locals map[string]string
}

type userFunctionSignature struct {
	parameters []string
	returnType string
}

func newSchemaValidator(schema *Schema) *schemaValidator {
	return &schemaValidator{
		schema:    schema,
		scope:     validationScope{locals: make(map[string]string)},
		functions: make(map[string]userFunctionSignature),
	}
}

func (v *schemaValidator) validateNode(node ExpressionNode) {
	if v.validateDeclarationNode(node) {
		return
	}
	if v.validateOperatorNode(node) {
		return
	}
	v.validateValueNode(node)
}

func (v *schemaValidator) validateDeclarationNode(node ExpressionNode) bool {
	switch n := node.(type) {
	case *StatementListNode:
		v.validateStatementList(n)
	case *VariableAssignmentNode:
		v.validateVariableAssignment(n)
	case *FunctionDefinitionNode:
		v.validateFunctionDefinition(n)
	default:
		return false
	}
	return true
}

func (v *schemaValidator) validateOperatorNode(node ExpressionNode) bool {
	switch n := node.(type) {
	case *BinaryOpNode:
		v.validateNode(n.Left)
		v.validateNode(n.Right)
	case *PrefixOpNode:
		v.validateNode(n.Right)
	case *ConditionalNode:
		v.validateNode(n.Condition)
		v.validateNode(n.ThenBranch)
		v.validateNode(n.ElseBranch)
	default:
		return false
	}
	return true
}

func (v *schemaValidator) validateValueNode(node ExpressionNode) {
	switch n := node.(type) {
	case *VariableNode:
		v.validateVariable(n)
	case *ArrayNode:
		v.validateArray(n)
	case *MapNode:
		v.validateMap(n)
	case *FunctionCallNode:
		v.validateFunctionCall(n)
	case *GroupNode:
		v.validateNode(n.Expr)
	}
}

func (v *schemaValidator) validateStatementList(node *StatementListNode) {
	for _, statement := range node.Statements {
		v.validateNode(statement)
	}
}

func (v *schemaValidator) validateVariableAssignment(node *VariableAssignmentNode) {
	v.validateNode(node.Expression)
	typeName, _ := v.inferType(node.Expression)
	if node.TypeName != "" {
		v.validateAnnotatedVariableType(node, typeName)
		v.scope.locals[node.Name] = node.TypeName
		return
	}
	v.scope.locals[node.Name] = typeName
}

func (v *schemaValidator) validateAnnotatedVariableType(node *VariableAssignmentNode, actual string) {
	if actual == "" || expectedTypeAccepts(node.TypeName, actual) {
		return
	}
	v.addError(
		CodeTypeMismatch,
		fmt.Sprintf("variable %s expects %s, got %s", node.Name, node.TypeName, actual),
		node.Name,
		node.Pos,
	)
}

func (v *schemaValidator) validateFunctionDefinition(node *FunctionDefinitionNode) {
	if _, exists := functionEvaluators[node.Name]; exists {
		v.addError(CodeInvalidFunction, fmt.Sprintf("cannot redefine built-in function %q", node.Name), node.Name, node.Pos)
		return
	}
	bodyScope := v.scope.withLocals(node.Parameters)
	previous := v.scope
	v.scope = bodyScope
	v.validateNode(node.Body)
	returnType, _ := v.inferType(node.Body)
	v.scope = previous
	v.functions[node.Name] = userFunctionSignature{parameters: append([]string(nil), node.Parameters...), returnType: returnType}
	v.scope.locals[node.Name] = ValueTypeFunction
}

func (v *schemaValidator) validateVariable(node *VariableNode) {
	path := node.lookupPath()
	root := pathRoot(path)
	if v.scope.contains(root) {
		return
	}
	if v.schema == nil {
		return
	}
	if v.schema.hasPath(path) {
		return
	}
	v.addError(CodeUnknownVariable, fmt.Sprintf("unknown variable path %q", path), path, 0)
}

func (v *schemaValidator) validateArray(node *ArrayNode) {
	for _, element := range node.Elements {
		v.validateNode(element)
	}
}

func (v *schemaValidator) validateMap(node *MapNode) {
	for _, expression := range node.Pairs {
		v.validateNode(expression)
	}
}

func (v *schemaValidator) validateFunctionCall(node *FunctionCallNode) {
	name := node.lookupKey()
	if builtin, ok := builtinFunctionContracts[name]; ok {
		v.validateBuiltinFunctionCall(node, builtin)
		return
	}
	if signature, ok := v.functions[name]; ok {
		v.validateUserFunctionCall(node, signature)
		return
	}
	v.addError(CodeUnknownFunction, fmt.Sprintf("unknown function %q", name), name, node.Pos)
}

func (v *schemaValidator) validateBuiltinFunctionCall(node *FunctionCallNode, contract functionContract) {
	if !contract.accepts(len(node.Arguments)) {
		v.addError(
			CodeInvalidArgument,
			fmt.Sprintf("%s expects %s, got %d", node.FunctionName, contract.describe(), len(node.Arguments)),
			node.FunctionName,
			node.Pos,
		)
	}
	v.validateBuiltinArgumentTypes(node)
	if v.validateCollectionFunctionCall(node) {
		return
	}
	for _, argument := range node.Arguments {
		v.validateNode(argument)
	}
}

func (v *schemaValidator) validateCollectionFunctionCall(node *FunctionCallNode) bool {
	switch node.lookupKey() {
	case FunctionFilter, FunctionMap, FunctionCount, FunctionAny, FunctionAll:
		validateItemPredicateCall(v, node)
		return true
	case FunctionReduce:
		validateReduceCall(v, node)
		return true
	default:
		return false
	}
}

func (v *schemaValidator) validateUserFunctionCall(node *FunctionCallNode, signature userFunctionSignature) {
	if len(node.Arguments) != len(signature.parameters) {
		v.addError(
			CodeInvalidArgument,
			fmt.Sprintf("%s expects %d arguments, got %d", node.FunctionName, len(signature.parameters), len(node.Arguments)),
			node.FunctionName,
			node.Pos,
		)
	}
	for _, argument := range node.Arguments {
		v.validateNode(argument)
	}
}

func (v *schemaValidator) addError(code, message, path string, pos int) {
	v.errors = append(v.errors, ValidationError{Code: code, Message: message, Path: path, Pos: pos})
}

func (s validationScope) contains(name string) bool {
	_, ok := s.locals[name]
	return ok
}

func (s validationScope) typeOf(name string) (string, bool) {
	typeName, ok := s.locals[name]
	return typeName, ok
}

func (s validationScope) withLocals(names []string) validationScope {
	locals := make(map[string]string, len(s.locals)+len(names))
	maps.Copy(locals, s.locals)
	for _, name := range names {
		locals[name] = ""
	}
	return validationScope{locals: locals}
}

func (s *Schema) hasPath(path string) bool {
	if s == nil {
		return true
	}
	if _, ok := s.Fields[path]; ok {
		return true
	}
	if _, ok := s.Fields[wildcardNumericPath(path)]; ok {
		return true
	}
	prefix := path + "."
	wildPrefix := wildcardNumericPath(path) + "."
	for field := range s.Fields {
		if strings.HasPrefix(field, prefix) || strings.HasPrefix(field, wildPrefix) {
			return true
		}
	}
	return false
}

func pathRoot(path string) string {
	root, _, _ := strings.Cut(path, ".")
	return root
}

func wildcardNumericPath(path string) string {
	parts := strings.Split(path, ".")
	for index, part := range parts {
		if isNumericPathSegment(part) {
			parts[index] = "*"
		}
	}
	return strings.Join(parts, ".")
}

func isNumericPathSegment(segment string) bool {
	if segment == "" {
		return false
	}
	for _, char := range segment {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

const unboundedMaxArgs = -1

type functionContract struct {
	min int
	max int
}

var (
	exactlyOneArg    = functionContract{min: argCountOne, max: argCountOne}
	exactlyTwoArgs   = functionContract{min: argCountTwo, max: argCountTwo}
	exactlyThreeArgs = functionContract{min: argCountThree, max: argCountThree}
	exactlyFourArgs  = functionContract{min: argCountFour, max: argCountFour}
	oneToTwoArgs     = functionContract{min: argCountOne, max: argCountTwo}
	oneToThreeArgs   = functionContract{min: argCountOne, max: argCountThree}
	oneToFourArgs    = functionContract{min: argCountOne, max: argCountFour}
	twoToThreeArgs   = functionContract{min: argCountTwo, max: argCountThree}
	threeToFourArgs  = functionContract{min: argCountThree, max: argCountFour}
	atLeastFourArgs  = functionContract{min: argCountFour, max: unboundedMaxArgs}
)

func (c functionContract) accepts(count int) bool {
	return count >= c.min && (c.max < 0 || count <= c.max)
}

func (c functionContract) describe() string {
	if c.min == c.max {
		return fmt.Sprintf("%d arguments", c.min)
	}
	if c.max < 0 {
		return fmt.Sprintf("at least %d arguments", c.min)
	}
	return fmt.Sprintf("between %d and %d arguments", c.min, c.max)
}

var builtinFunctionContracts = map[string]functionContract{
	FunctionFilter:                 exactlyTwoArgs,
	FunctionLen:                    exactlyOneArg,
	FunctionSum:                    exactlyOneArg,
	FunctionSort:                   exactlyOneArg,
	FunctionDate:                   exactlyOneArg,
	FunctionDateDiff:               exactlyTwoArgs,
	FunctionYear:                   exactlyOneArg,
	FunctionMonth:                  exactlyOneArg,
	FunctionDay:                    exactlyOneArg,
	FunctionMin:                    exactlyOneArg,
	FunctionMax:                    exactlyOneArg,
	FunctionAvg:                    exactlyOneArg,
	FunctionGet:                    exactlyThreeArgs,
	FunctionDecimal:                exactlyOneArg,
	FunctionMoney:                  exactlyTwoArgs,
	FunctionAmount:                 exactlyOneArg,
	FunctionCurrency:               exactlyOneArg,
	FunctionRound:                  exactlyTwoArgs,
	FunctionFloor:                  exactlyTwoArgs,
	FunctionCeil:                   exactlyTwoArgs,
	FunctionBankers:                exactlyTwoArgs,
	FunctionRoundUp:                exactlyTwoArgs,
	FunctionRoundDown:              exactlyTwoArgs,
	FunctionPMT:                    exactlyThreeArgs,
	FunctionRemainingBalance:       exactlyFourArgs,
	FunctionInterestPayment:        exactlyFourArgs,
	FunctionPrincipalPayment:       exactlyFourArgs,
	FunctionAmortizationSchedule:   threeToFourArgs,
	FunctionAPR:                    threeToFourArgs,
	FunctionNPV:                    exactlyTwoArgs,
	FunctionIRR:                    exactlyOneArg,
	FunctionEffectiveAnnualRate:    exactlyTwoArgs,
	FunctionDTI:                    exactlyTwoArgs,
	FunctionLTV:                    exactlyTwoArgs,
	FunctionUtilization:            exactlyTwoArgs,
	FunctionExpectedLoss:           exactlyThreeArgs,
	FunctionRiskGrade:              exactlyOneArg,
	FunctionSigmoid:                exactlyOneArg,
	FunctionLogit:                  exactlyOneArg,
	FunctionOdds:                   exactlyOneArg,
	FunctionProbabilityFromOdds:    exactlyOneArg,
	FunctionBayesUpdate:            exactlyTwoArgs,
	FunctionBetaMean:               exactlyTwoArgs,
	FunctionBetaPosteriorAlpha:     exactlyTwoArgs,
	FunctionBetaPosteriorBeta:      exactlyTwoArgs,
	FunctionBetaBinomialPredictive: exactlyThreeArgs,
	FunctionNormalCDF:              oneToThreeArgs,
	FunctionZScore:                 exactlyThreeArgs,
	FunctionLog:                    exactlyOneArg,
	FunctionExp:                    exactlyOneArg,
	FunctionPow:                    exactlyTwoArgs,
	FunctionMap:                    exactlyTwoArgs,
	FunctionReduce:                 exactlyThreeArgs,
	FunctionCount:                  exactlyTwoArgs,
	FunctionAny:                    exactlyTwoArgs,
	FunctionAll:                    exactlyTwoArgs,
	FunctionWeightedSum:            exactlyTwoArgs,
	FunctionDot:                    exactlyTwoArgs,
	FunctionPercent:                exactlyOneArg,
	FunctionBPS:                    exactlyOneArg,
	FunctionRate:                   oneToTwoArgs,
	FunctionMonthsBetween:          exactlyTwoArgs,
	FunctionAddMonths:              exactlyTwoArgs,
	FunctionDayCount:               twoToThreeArgs,
	FunctionDecision:               oneToFourArgs,
	FunctionReason:                 twoToThreeArgs,
	FunctionFailIf:                 twoToThreeArgs,
	FunctionGrade:                  atLeastFourArgs,
}

func validateItemPredicateCall(v *schemaValidator, node *FunctionCallNode) {
	if len(node.Arguments) > 0 {
		v.validateNode(node.Arguments[0])
	}
	if len(node.Arguments) > 1 {
		v.withTemporaryLocals([]string{"item", "index"}, func() { v.validateNode(node.Arguments[1]) })
	}
}

func validateReduceCall(v *schemaValidator, node *FunctionCallNode) {
	if len(node.Arguments) > 0 {
		v.validateNode(node.Arguments[0])
	}
	if len(node.Arguments) > 1 {
		v.validateNode(node.Arguments[1])
	}
	if len(node.Arguments) > 2 {
		v.withTemporaryLocals([]string{"item", "index", "acc"}, func() { v.validateNode(node.Arguments[2]) })
	}
}

func (v *schemaValidator) withTemporaryLocals(names []string, fn func()) {
	previous := v.scope
	v.scope = v.scope.withLocals(names)
	fn()
	v.scope = previous
}

const (
	expectedAny            = "any"
	expectedArray          = "array"
	expectedBool           = "bool"
	expectedDate           = "date"
	expectedDecimalInput   = "decimal-input"
	expectedMap            = "map"
	expectedMoney          = "money"
	expectedNumber         = "number"
	expectedNumberOrMoney  = "number-or-money"
	expectedString         = "string"
	expectedStringOrNumber = "string-or-number"
)

type functionTypeContract struct {
	args       []string
	returnType string
}

func (v *schemaValidator) validateBuiltinArgumentTypes(node *FunctionCallNode) {
	contract, ok := builtinFunctionTypeContracts[node.lookupKey()]
	if !ok {
		return
	}
	for index, expected := range contract.args {
		if index >= len(node.Arguments) {
			return
		}
		v.validateArgumentType(node, index, expected)
	}
}

func (v *schemaValidator) validateArgumentType(node *FunctionCallNode, index int, expected string) {
	if expected == expectedAny {
		return
	}
	actual, ok := v.inferType(node.Arguments[index])
	if !ok || actual == "" {
		return
	}
	if expectedTypeAccepts(expected, actual) {
		return
	}
	v.addError(
		CodeTypeMismatch,
		fmt.Sprintf("%s argument %d expects %s, got %s", node.FunctionName, index+1, expected, actual),
		node.FunctionName,
		node.Pos,
	)
}

type typeAcceptor func(actual string) bool

var expectedTypeAcceptors = map[string]typeAcceptor{
	expectedNumber: isNumericType,
	expectedDecimalInput: func(actual string) bool {
		return isNumericType(actual) || actual == ValueTypeString
	},
	expectedStringOrNumber: func(actual string) bool {
		return isNumericType(actual) || actual == ValueTypeString
	},
	expectedNumberOrMoney: func(actual string) bool {
		return isNumericType(actual) || actual == ValueTypeMoney
	},
}

func expectedTypeAccepts(expected, actual string) bool {
	if expected == expectedAny || expected == actual {
		return true
	}
	acceptor, ok := expectedTypeAcceptors[expected]
	return ok && acceptor(actual)
}

func isNumericType(typeName string) bool {
	return typeName == ValueTypeInteger || typeName == ValueTypeFloat || typeName == ValueTypeDecimal
}

func (v *schemaValidator) inferType(node ExpressionNode) (string, bool) {
	if typeName, ok := v.inferLiteralType(node); ok {
		return typeName, true
	}
	if typeName, ok := v.inferReferenceType(node); ok {
		return typeName, true
	}
	return v.inferExpressionType(node)
}

func (v *schemaValidator) inferLiteralType(node ExpressionNode) (string, bool) {
	switch node.(type) {
	case *IntegerNode:
		return ValueTypeInteger, true
	case *FloatNode:
		return ValueTypeFloat, true
	case *StringNode:
		return ValueTypeString, true
	case *BoolNode:
		return ValueTypeBool, true
	case *DateNode:
		return ValueTypeDate, true
	case *ArrayNode:
		return ValueTypeArray, true
	case *MapNode:
		return ValueTypeMap, true
	default:
		return "", false
	}
}

func (v *schemaValidator) inferReferenceType(node ExpressionNode) (string, bool) {
	switch n := node.(type) {
	case *VariableNode:
		return v.inferVariableType(n)
	case *VariableAssignmentNode:
		return v.inferType(n.Expression)
	case *FunctionDefinitionNode:
		return ValueTypeFunction, true
	case *FunctionCallNode:
		return v.inferFunctionCallType(n)
	default:
		return "", false
	}
}

func (v *schemaValidator) inferExpressionType(node ExpressionNode) (string, bool) {
	switch n := node.(type) {
	case *BinaryOpNode:
		return inferBinaryType(n.Op)
	case *ConditionalNode:
		return v.inferConditionalType(n)
	case *GroupNode:
		return v.inferType(n.Expr)
	case *PrefixOpNode:
		return v.inferPrefixType(n)
	default:
		return "", false
	}
}

func (v *schemaValidator) inferVariableType(node *VariableNode) (string, bool) {
	path := node.lookupPath()
	if typeName, ok := v.scope.typeOf(pathRoot(path)); ok {
		return typeName, typeName != ""
	}
	if v.schema == nil {
		return "", false
	}
	return v.schema.fieldType(path)
}

func (v *schemaValidator) inferFunctionCallType(node *FunctionCallNode) (string, bool) {
	name := node.lookupKey()
	if contract, ok := builtinFunctionTypeContracts[name]; ok && contract.returnType != "" {
		return contract.returnType, true
	}
	if signature, ok := v.functions[name]; ok && signature.returnType != "" {
		return signature.returnType, true
	}
	return "", false
}

func inferBinaryType(op TokenType) (string, bool) {
	switch op {
	case TokenEqual, TokenNotEqual, TokenLessThan, TokenLessThanOrEqual, TokenGreaterThan, TokenGreaterThanOrEqual,
		TokenAnd, TokenOr:
		return ValueTypeBool, true
	case TokenModulo:
		return ValueTypeInteger, true
	default:
		return "", false
	}
}

func (v *schemaValidator) inferConditionalType(node *ConditionalNode) (string, bool) {
	thenType, thenOK := v.inferType(node.ThenBranch)
	elseType, elseOK := v.inferType(node.ElseBranch)
	if thenOK && elseOK && thenType == elseType {
		return thenType, true
	}
	return "", false
}

func (v *schemaValidator) inferPrefixType(node *PrefixOpNode) (string, bool) {
	if node.Op == TokenNot {
		return ValueTypeBool, true
	}
	return v.inferType(node.Right)
}

func (s *Schema) fieldType(path string) (string, bool) {
	if s == nil {
		return "", false
	}
	if field, ok := s.Fields[path]; ok {
		return field.Type, field.Type != ""
	}
	if field, ok := s.Fields[wildcardNumericPath(path)]; ok {
		return field.Type, field.Type != ""
	}
	return "", false
}

var builtinFunctionTypeContracts = map[string]functionTypeContract{
	FunctionLen:                    {args: []string{expectedAny}, returnType: ValueTypeInteger},
	FunctionSum:                    {args: []string{expectedArray}},
	FunctionSort:                   {args: []string{expectedArray}, returnType: ValueTypeArray},
	FunctionDate:                   {args: []string{expectedString}, returnType: ValueTypeDate},
	FunctionDateDiff:               {args: []string{expectedDate, expectedDate}, returnType: ValueTypeInteger},
	FunctionYear:                   {args: []string{expectedDate}, returnType: ValueTypeInteger},
	FunctionMonth:                  {args: []string{expectedDate}, returnType: ValueTypeInteger},
	FunctionDay:                    {args: []string{expectedDate}, returnType: ValueTypeInteger},
	FunctionMin:                    {args: []string{expectedArray}},
	FunctionMax:                    {args: []string{expectedArray}},
	FunctionAvg:                    {args: []string{expectedArray}},
	FunctionGet:                    {args: []string{expectedMap, expectedString, expectedAny}},
	FunctionDecimal:                {args: []string{expectedDecimalInput}, returnType: ValueTypeDecimal},
	FunctionMoney:                  {args: []string{expectedDecimalInput, expectedString}, returnType: ValueTypeMoney},
	FunctionAmount:                 {args: []string{expectedMoney}, returnType: ValueTypeDecimal},
	FunctionCurrency:               {args: []string{expectedMoney}, returnType: ValueTypeString},
	FunctionRound:                  {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionFloor:                  {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionCeil:                   {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionBankers:                {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionRoundUp:                {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionRoundDown:              {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionPMT:                    {args: []string{expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionRemainingBalance:       {args: []string{expectedNumber, expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionInterestPayment:        {args: []string{expectedNumber, expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionPrincipalPayment:       {args: []string{expectedNumber, expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionAmortizationSchedule:   {args: []string{expectedNumber, expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeArray},
	FunctionAPR:                    {args: []string{expectedNumber, expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionNPV:                    {args: []string{expectedNumber, expectedArray}, returnType: ValueTypeDecimal},
	FunctionIRR:                    {args: []string{expectedArray}, returnType: ValueTypeDecimal},
	FunctionEffectiveAnnualRate:    {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionDTI:                    {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionLTV:                    {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionUtilization:            {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionExpectedLoss:           {args: []string{expectedNumber, expectedNumber, expectedNumberOrMoney}},
	FunctionRiskGrade:              {args: []string{ValueTypeInteger}, returnType: ValueTypeString},
	FunctionSigmoid:                {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionLogit:                  {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionOdds:                   {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionProbabilityFromOdds:    {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionBayesUpdate:            {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionBetaMean:               {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionBetaPosteriorAlpha:     {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionBetaPosteriorBeta:      {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionBetaBinomialPredictive: {args: []string{expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionNormalCDF:              {args: []string{expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionZScore:                 {args: []string{expectedNumber, expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionLog:                    {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionExp:                    {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionPow:                    {args: []string{expectedNumber, expectedNumber}, returnType: ValueTypeDecimal},
	FunctionFilter:                 {args: []string{expectedArray}, returnType: ValueTypeArray},
	FunctionMap:                    {args: []string{expectedArray}, returnType: ValueTypeArray},
	FunctionReduce:                 {args: []string{expectedArray, expectedAny, expectedAny}},
	FunctionCount:                  {args: []string{expectedArray}, returnType: ValueTypeInteger},
	FunctionAny:                    {args: []string{expectedArray}, returnType: ValueTypeBool},
	FunctionAll:                    {args: []string{expectedArray}, returnType: ValueTypeBool},
	FunctionWeightedSum:            {args: []string{expectedArray, expectedArray}, returnType: ValueTypeDecimal},
	FunctionDot:                    {args: []string{expectedArray, expectedArray}, returnType: ValueTypeDecimal},
	FunctionPercent:                {args: []string{expectedStringOrNumber}, returnType: ValueTypeDecimal},
	FunctionBPS:                    {args: []string{expectedNumber}, returnType: ValueTypeDecimal},
	FunctionRate:                   {args: []string{expectedNumber, expectedString}, returnType: ValueTypeDecimal},
	FunctionMonthsBetween:          {args: []string{expectedDate, expectedDate}, returnType: ValueTypeInteger},
	FunctionAddMonths:              {args: []string{expectedDate, ValueTypeInteger}, returnType: ValueTypeDate},
	FunctionDayCount:               {args: []string{expectedDate, expectedDate, expectedString}, returnType: ValueTypeDecimal},
	FunctionDecision:               {args: []string{expectedString, expectedArray, expectedMap, expectedAny}, returnType: ValueTypeMap},
	FunctionReason:                 {args: []string{expectedBool, expectedString, expectedString}, returnType: ValueTypeMap},
	FunctionFailIf:                 {args: []string{expectedBool, expectedString, expectedString}, returnType: ValueTypeMap},
}
