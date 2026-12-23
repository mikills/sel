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
	validator := newSchemaValidator(schema, program.registered)
	validator.validateNode(program.expr)
	if len(validator.errors) > 0 {
		return ValidationErrors(validator.errors)
	}
	return nil
}

type schemaValidator struct {
	schema     *Schema
	scope      validationScope
	functions  map[string]userFunctionSignature
	registered map[string]FunctionSpec
	errors     []ValidationError
	optional   bool
}

type validationScope struct {
	locals map[string]string
}

type userFunctionSignature struct {
	parameters []string
	returnType string
}

func newSchemaValidator(schema *Schema, registered map[string]FunctionSpec) *schemaValidator {
	return &schemaValidator{
		schema:     schema,
		scope:      validationScope{locals: make(map[string]string)},
		functions:  make(map[string]userFunctionSignature),
		registered: registered,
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

// Defer arithmetic and length checks on paths that may never execute.
func (v *schemaValidator) validateBranch(node ExpressionNode, required bool) {
	previous := v.optional
	v.optional = previous || !required
	v.validateNode(node)
	v.optional = previous
}

func (v *schemaValidator) validateOperatorNode(node ExpressionNode) bool {
	switch n := node.(type) {
	case *BinaryOpNode:
		v.validateNode(n.Left)
		if isLogicalOperator(n.Op) {
			left, known := n.Left.(*BoolNode)
			required := false
			if known {
				_, skip := shortCircuitValue(left.Value, n.Op)
				required = !skip
			}
			v.validateBranch(n.Right, required)
			return true
		}
		v.validateNode(n.Right)
		if !v.optional {
			v.validateArithmetic(n)
		}
	case *PrefixOpNode:
		v.validateNode(n.Right)
		if n.Op == TokenMinus && !v.optional {
			if typ, ok := v.inferType(n.Right); ok && !isNumericType(typ) {
				v.addError(CodeTypeMismatch, "unary - expects a number, got "+typ, "-", n.Pos)
			}
		}
	case *ConditionalNode:
		v.validateNode(n.Condition)
		condition, known := n.Condition.(*BoolNode)
		v.validateBranch(n.ThenBranch, known && condition.Value)
		v.validateBranch(n.ElseBranch, known && !condition.Value)
	default:
		return false
	}
	return true
}

func (v *schemaValidator) validateArithmetic(n *BinaryOpNode) {
	switch n.Op {
	case TokenPlus, TokenMinus, TokenMultiply, TokenDivide, TokenModulo:
	default:
		return
	}
	left, lok := v.inferType(n.Left)
	right, rok := v.inferType(n.Right)
	op := getOperatorSymbol(n.Op)
	if n.Op == TokenModulo {
		// A number declared as decimal can hold an integer value at runtime.
		for _, typ := range []string{left, right} {
			if typ != "" && !isNumericType(typ) {
				v.addError(CodeTypeMismatch, "% expects integers, got "+typ, op, n.Pos)
				return
			}
		}
		return
	}
	if !lok || !rok {
		return
	}
	if arithmeticTypesCompatible(n.Op, left, right) {
		return
	}
	v.addError(CodeTypeMismatch, fmt.Sprintf("cannot apply %s to %s and %s", op, left, right), op, n.Pos)
}

func arithmeticTypesCompatible(op TokenType, left, right string) bool {
	if op == TokenPlus && (left == ValueTypeString || right == ValueTypeString) {
		return left == right
	}
	// Decimal and money operations can parse numeric strings at runtime.
	if left == ValueTypeMoney || right == ValueTypeMoney {
		switch op {
		case TokenPlus, TokenMinus:
			return left == right
		case TokenMultiply:
			return left != right && (expectedTypeAccepts(expectedDecimalInput, left) || expectedTypeAccepts(expectedDecimalInput, right))
		case TokenDivide:
			return left == ValueTypeMoney && (right == ValueTypeMoney || expectedTypeAccepts(expectedDecimalInput, right))
		}
	}
	if left == ValueTypeDecimal || right == ValueTypeDecimal {
		return expectedTypeAccepts(expectedDecimalInput, left) && expectedTypeAccepts(expectedDecimalInput, right)
	}
	return isNumericType(left) && isNumericType(right)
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
	if actual == "" || expectedTypeAccepts(node.TypeName, actual) ||
		node.TypeName == ValueTypeDecimal && actual == ValueTypeInteger || node.TypeName == ValueTypeDate && actual == ValueTypeString {
		return
	}
	v.addError(
		CodeTypeMismatch,
		fmt.Sprintf("variable %s expects %s, got %s", node.Name, node.TypeName, actual),
		node.Name,
		node.Pos,
	)
}

func (v *schemaValidator) isBuiltinFunction(name string) bool {
	if _, ok := coreFunctionEvaluators[name]; ok {
		return true
	}
	_, ok := v.registered[name]
	return ok
}

func (v *schemaValidator) validateFunctionDefinition(node *FunctionDefinitionNode) {
	if v.isBuiltinFunction(node.Name) {
		v.addError(
			CodeInvalidFunction,
			fmt.Sprintf("cannot redefine built-in function %q", node.Name),
			node.Name,
			node.Pos,
		)
		return
	}
	bodyScope := v.scope.withLocals(node.Parameters)
	previous := v.scope
	v.scope = bodyScope
	// A function may never be called.
	v.validateBranch(node.Body, false)
	returnType, _ := v.inferType(node.Body)
	v.scope = previous
	v.functions[node.Name] = userFunctionSignature{
		parameters: append([]string(nil), node.Parameters...),
		returnType: returnType,
	}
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
	if spec, ok := v.registered[name]; ok {
		v.validateRegisteredFunctionCall(node, spec)
		return
	}
	v.addError(CodeUnknownFunction, fmt.Sprintf("unknown function %q", name), name, node.Pos)
}

// validateRegisteredFunctionCall enforces arity for plugin functions using the
// spec's MinArgs/MaxArgs. Registered functions carry no per-argument type
// contracts; their return type feeds inference through Result.
func (v *schemaValidator) validateRegisteredFunctionCall(node *FunctionCallNode, spec FunctionSpec) {
	if !spec.contract().accepts(len(node.Arguments)) {
		v.addError(
			CodeInvalidArgument,
			fmt.Sprintf("%s expects %s, got %d", node.FunctionName, spec.contract().describe(), len(node.Arguments)),
			node.FunctionName,
			node.Pos,
		)
	}
	for _, argument := range node.Arguments {
		v.validateNode(argument)
	}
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
	for i, argument := range node.Arguments {
		v.validateBranch(argument, node.lookupKey() != FunctionGet || i != 2)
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
			fmt.Sprintf(
				"%s expects %d arguments, got %d",
				node.FunctionName,
				len(signature.parameters),
				len(node.Arguments),
			),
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
	if s.hasChildren(path) {
		return true
	}
	for i := strings.LastIndexByte(path, '.'); i >= 0; i = strings.LastIndexByte(path[:i], '.') {
		parent := path[:i]
		if typ, ok := s.fieldType(parent); ok {
			if s.hasChildren(parent) {
				return false
			}
			return typ == ValueTypeMap || (typ == ValueTypeArray && isNumericPathSegment(pathRoot(path[i+1:])))
		}
	}
	return false
}

func (s *Schema) hasChildren(path string) bool {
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

type functionContract struct {
	min int
	max int
}

var (
	exactlyOneArg    = functionContract{min: argCountOne, max: argCountOne}
	exactlyTwoArgs   = functionContract{min: argCountTwo, max: argCountTwo}
	exactlyThreeArgs = functionContract{min: argCountThree, max: argCountThree}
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
	FunctionFilter:      exactlyTwoArgs,
	FunctionLen:         exactlyOneArg,
	FunctionSum:         exactlyOneArg,
	FunctionSort:        exactlyOneArg,
	FunctionDate:        exactlyOneArg,
	FunctionDateDiff:    exactlyTwoArgs,
	FunctionYear:        exactlyOneArg,
	FunctionMonth:       exactlyOneArg,
	FunctionDay:         exactlyOneArg,
	FunctionMin:         exactlyOneArg,
	FunctionMax:         exactlyOneArg,
	FunctionAvg:         exactlyOneArg,
	FunctionGet:         exactlyThreeArgs,
	FunctionDecimal:     exactlyOneArg,
	FunctionMoney:       exactlyTwoArgs,
	FunctionAmount:      exactlyOneArg,
	FunctionCurrency:    exactlyOneArg,
	FunctionRound:       exactlyTwoArgs,
	FunctionFloor:       exactlyTwoArgs,
	FunctionCeil:        exactlyTwoArgs,
	FunctionBankers:     exactlyTwoArgs,
	FunctionRoundUp:     exactlyTwoArgs,
	FunctionRoundDown:   exactlyTwoArgs,
	FunctionIntDiv:      exactlyTwoArgs,
	FunctionMap:         exactlyTwoArgs,
	FunctionReduce:      exactlyThreeArgs,
	FunctionCount:       exactlyTwoArgs,
	FunctionAny:         exactlyTwoArgs,
	FunctionAll:         exactlyTwoArgs,
	FunctionWeightedSum: exactlyTwoArgs,
	FunctionDot:         exactlyTwoArgs,
}

func validateItemPredicateCall(v *schemaValidator, node *FunctionCallNode) {
	if len(node.Arguments) > 0 {
		v.validateNode(node.Arguments[0])
	}
	if len(node.Arguments) > 1 {
		v.withTemporaryLocals([]string{"item", "index"}, func() { v.validateBranch(node.Arguments[1], false) })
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
		v.withTemporaryLocals([]string{"item", "index", "acc"}, func() { v.validateBranch(node.Arguments[2], false) })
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
	expectedDate           = "date"
	expectedDecimalInput   = "decimal-input"
	expectedMap            = "map"
	expectedMoney          = "money"
	expectedNumber         = "number"
	expectedNumberOrMoney  = "number-or-money"
	expectedString         = "string"
	expectedStringOrArray  = "string-or-array"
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
	if expected == expectedAny || (expected == expectedStringOrArray && v.optional) {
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
	expectedNumber:        isNumericType,
	expectedStringOrArray: func(actual string) bool { return actual == ValueTypeString || actual == ValueTypeArray },
	expectedDate:          func(actual string) bool { return actual == ValueTypeString },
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
	case *DecimalNode:
		return ValueTypeDecimal, true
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
		if path != pathRoot(path) {
			return "", false
		}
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
	if spec, ok := v.registered[name]; ok && spec.Result != "" {
		return canonicalValueType(spec.Result)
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
		return canonicalValueType(field.Type)
	}
	if field, ok := s.Fields[wildcardNumericPath(path)]; ok {
		return canonicalValueType(field.Type)
	}
	return "", false
}

var builtinFunctionTypeContracts = map[string]functionTypeContract{
	FunctionLen:         {args: []string{expectedStringOrArray}, returnType: ValueTypeInteger},
	FunctionSum:         {args: []string{expectedArray}},
	FunctionSort:        {args: []string{expectedArray}, returnType: ValueTypeArray},
	FunctionDate:        {args: []string{expectedString}, returnType: ValueTypeDate},
	FunctionDateDiff:    {args: []string{expectedDate, expectedDate}, returnType: ValueTypeInteger},
	FunctionYear:        {args: []string{expectedDate}, returnType: ValueTypeInteger},
	FunctionMonth:       {args: []string{expectedDate}, returnType: ValueTypeInteger},
	FunctionDay:         {args: []string{expectedDate}, returnType: ValueTypeInteger},
	FunctionMin:         {args: []string{expectedArray}},
	FunctionMax:         {args: []string{expectedArray}},
	FunctionAvg:         {args: []string{expectedArray}},
	FunctionGet:         {args: []string{expectedMap, expectedString, expectedAny}},
	FunctionDecimal:     {args: []string{expectedDecimalInput}, returnType: ValueTypeDecimal},
	FunctionMoney:       {args: []string{expectedDecimalInput, expectedString}, returnType: ValueTypeMoney},
	FunctionAmount:      {args: []string{expectedMoney}, returnType: ValueTypeDecimal},
	FunctionCurrency:    {args: []string{expectedMoney}, returnType: ValueTypeString},
	FunctionRound:       {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionFloor:       {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionCeil:        {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionBankers:     {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionRoundUp:     {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionRoundDown:   {args: []string{expectedNumberOrMoney, ValueTypeInteger}},
	FunctionIntDiv:      {args: []string{ValueTypeInteger, ValueTypeInteger}, returnType: ValueTypeInteger},
	FunctionFilter:      {args: []string{expectedArray}, returnType: ValueTypeArray},
	FunctionMap:         {args: []string{expectedArray}, returnType: ValueTypeArray},
	FunctionReduce:      {args: []string{expectedArray, expectedAny, expectedAny}},
	FunctionCount:       {args: []string{expectedArray}, returnType: ValueTypeInteger},
	FunctionAny:         {args: []string{expectedArray}, returnType: ValueTypeBool},
	FunctionAll:         {args: []string{expectedArray}, returnType: ValueTypeBool},
	FunctionWeightedSum: {args: []string{expectedArray, expectedArray}, returnType: ValueTypeDecimal},
	FunctionDot:         {args: []string{expectedArray, expectedArray}, returnType: ValueTypeDecimal},
}
