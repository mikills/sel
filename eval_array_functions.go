package sel

import (
	"fmt"
	"maps"
	"reflect"
	"sort"
)

func evaluateFilterFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	if len(node.Arguments) != 2 {
		return nil, fmt.Errorf("filter function requires exactly 2 arguments: array and expression")
	}

	arrayValue, err := evaluatedArrayArgument(node, context, 0, "first argument to filter must be an array")
	if err != nil {
		return nil, err
	}

	filteredArray := make([]any, 0, len(arrayValue))
	itemScope := make(map[string]Value, len(context.scope)+1)
	itemState := context.withScope(itemScope)
	for _, item := range arrayValue {
		clear(itemScope)
		maps.Copy(itemScope, context.scope)
		itemScope["item"] = Value{Type: getValueType(item), Value: item}

		keep, err := evaluateFilterPredicate(node.Arguments[1], itemState)
		if err != nil {
			return nil, err
		}
		if keep {
			filteredArray = append(filteredArray, item)
		}
	}

	return newEvaluationResult(ValueTypeArray, filteredArray), nil
}

func evaluateFilterPredicate(predicate ExpressionNode, context *evalState) (bool, error) {
	result, err := predicate.Evaluate(context)
	if err != nil {
		return false, err
	}
	return toBool(result)
}

func evaluateLenFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	if len(node.Arguments) != 1 {
		return nil, fmt.Errorf("len function requires exactly 1 argument")
	}

	argResult, err := node.Arguments[0].Evaluate(context)
	if err != nil {
		return nil, err
	}

	length, err := valueLength(argResult)
	if err != nil {
		return nil, err
	}
	return newEvaluationResult(ValueTypeInteger, int64(length)), nil
}

func valueLength(result *EvaluationResult) (int, error) {
	switch result.Type {
	case ValueTypeString:
		strVal, ok := result.Value.(string)
		if !ok {
			return 0, fmt.Errorf("type assertion failed for string")
		}
		return len(strVal), nil
	case ValueTypeArray:
		arrayVal, ok := asAnySlice(result.Value)
		if !ok {
			return 0, fmt.Errorf(errTypeAssertionArray)
		}
		return len(arrayVal), nil
	default:
		return 0, fmt.Errorf("len function only works with strings and arrays, got %s", result.Type)
	}
}

func evaluateSumFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	arrayValue, err := singleNumericArrayArgument(node, context, FunctionSum)
	if err != nil {
		return nil, err
	}
	if len(arrayValue) == 0 {
		return newEvaluationResult(ValueTypeInteger, int64(0)), nil
	}

	stats, err := collectNumericStats(arrayValue, FunctionSum)
	if err != nil {
		return nil, err
	}
	return finalizeReduction(context, stats.sumResult())
}

// finalizeReduction meters a numeric reduction result, enforcing MaxDecimalBits
// on decimal outputs so array reductions stay bounded like the operator path.
func finalizeReduction(context *evalState, result *EvaluationResult) (*EvaluationResult, error) {
	return result, enforceResultDecimalBits(context, result)
}

func evaluateSortFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	if len(node.Arguments) != 1 {
		return nil, fmt.Errorf("sort function requires exactly 1 argument (an array)")
	}

	arrayValue, err := evaluatedArrayArgument(node, context, 0, "sort function requires an array argument")
	if err != nil {
		return nil, err
	}
	if len(arrayValue) == 0 {
		return newEvaluationResult(ValueTypeArray, []any{}), nil
	}

	result := make([]any, len(arrayValue))
	copy(result, arrayValue)

	kind, err := classifySortableArray(result)
	if err != nil {
		return nil, err
	}
	sortArray(result, kind)
	return newEvaluationResult(ValueTypeArray, result), nil
}

func evaluateMinFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	stats, err := numericStatsForRequiredArray(node, context, FunctionMin)
	if err != nil {
		return nil, err
	}
	return finalizeReduction(context, stats.minResult())
}

func evaluateMaxFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	stats, err := numericStatsForRequiredArray(node, context, FunctionMax)
	if err != nil {
		return nil, err
	}
	return finalizeReduction(context, stats.maxResult())
}

func evaluateAvgFunction(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
	stats, err := numericStatsForRequiredArray(node, context, FunctionAvg)
	if err != nil {
		return nil, err
	}
	return finalizeReduction(context, stats.averageResult())
}

var numericArrayArgumentPrefixes = map[string]string{
	FunctionSum: "sum function requires an array argument",
	FunctionMin: "min function requires an array argument",
	FunctionMax: "max function requires an array argument",
	FunctionAvg: "avg function requires an array argument",
}

func singleNumericArrayArgument(node *FunctionCallNode, context *evalState, functionName string) ([]any, error) {
	if len(node.Arguments) != 1 {
		return nil, fmt.Errorf("%s function requires exactly 1 argument (an array of numbers)", functionName)
	}
	return evaluatedArrayArgument(node, context, 0, numericArrayArgumentPrefixes[functionName])
}

func evaluatedArrayArgument(
	node *FunctionCallNode,
	context *evalState,
	index int,
	errorPrefix string,
) ([]any, error) {
	result, err := node.Arguments[index].Evaluate(context)
	if err != nil {
		return nil, err
	}
	if result.Type != ValueTypeArray {
		return nil, fmt.Errorf("%s, got %s", errorPrefix, result.Type)
	}

	arrayVal, ok := asAnySlice(result.Value)
	if !ok {
		return nil, fmt.Errorf(errTypeAssertionArray)
	}
	if err := context.enforceCollection(len(arrayVal)); err != nil {
		return nil, err
	}
	// Meter the O(n) cost of consuming the collection so that step limits stay
	// authoritative even when MaxCollectionItems is unlimited.
	if err := context.tickN(len(arrayVal)); err != nil {
		return nil, err
	}
	return arrayVal, nil
}

func asAnySlice(value any) ([]any, bool) {
	if items, ok := value.([]any); ok {
		return items, true
	}
	if values, ok := value.([]Value); ok {
		items := make([]any, len(values))
		for i, value := range values {
			items[i] = value.Value
		}
		return items, true
	}

	reflected := reflect.ValueOf(value)
	if !reflected.IsValid() || (reflected.Kind() != reflect.Slice && reflected.Kind() != reflect.Array) {
		return nil, false
	}

	items := make([]any, reflected.Len())
	for i := range items {
		items[i] = reflected.Index(i).Interface()
	}
	return items, true
}

// numericDomain classifies a numeric array. int and decimal share the exact
// domain (decimal wins, ints promote exactly); float is a separate approximate
// domain. Mixing float with decimal is rejected, mirroring the operator rules,
// so approximation is never silently laundered into an exact result.
type numericDomain int

const (
	domainInt numericDomain = iota
	domainFloat
	domainDecimal
)

// classifyNumericDomain determines the numeric domain of an array and rejects
// float/decimal mixing and non-numeric elements.
func classifyNumericDomain(items []any, functionName string) (numericDomain, error) {
	domain := domainInt
	for _, item := range items {
		switch getValueType(item) {
		case ValueTypeInteger:
		case ValueTypeFloat:
			if domain == domainDecimal {
				return 0, errFloatDecimalMix(functionName)
			}
			domain = domainFloat
		case ValueTypeDecimal:
			if domain == domainFloat {
				return 0, errFloatDecimalMix(functionName)
			}
			domain = domainDecimal
		default:
			return 0, fmt.Errorf("%s function can only operate on arrays of numbers, found %T", functionName, item)
		}
	}
	return domain, nil
}

func errFloatDecimalMix(functionName string) error {
	return diagnosticError(
		CodeTypeMismatch,
		fmt.Sprintf("%s cannot mix float with decimal; convert with decimal(x)", functionName),
	)
}

type numericStats struct {
	count    int
	domain   numericDomain
	sumInt   int64
	sumFloat float64
	minInt   int64
	maxInt   int64
	minFloat float64
	maxFloat float64
	sumDec   Decimal
	minDec   Decimal
	maxDec   Decimal
}

func numericStatsForRequiredArray(
	node *FunctionCallNode,
	context *evalState,
	functionName string,
) (numericStats, error) {
	arrayValue, err := singleNumericArrayArgument(node, context, functionName)
	if err != nil {
		return numericStats{}, err
	}
	if len(arrayValue) == 0 {
		return numericStats{}, fmt.Errorf("%s function cannot operate on empty arrays", functionName)
	}
	return collectNumericStats(arrayValue, functionName)
}

func collectNumericStats(arrayValue []any, functionName string) (numericStats, error) {
	domain, err := classifyNumericDomain(arrayValue, functionName)
	if err != nil {
		return numericStats{}, err
	}
	stats := numericStats{domain: domain}
	for index, item := range arrayValue {
		if err := stats.add(item, index == 0, functionName); err != nil {
			return numericStats{}, err
		}
	}
	return stats, nil
}

func numericFromAny(value any) (numericResult, error) {
	return numericFromResult(&EvaluationResult{Type: getValueType(value), Value: value})
}

func (s *numericStats) add(item any, first bool, functionName string) error {
	s.count++
	if s.domain == domainDecimal {
		return s.addDecimal(item, first, functionName)
	}
	number, err := numericFromAny(item)
	if err != nil {
		return fmt.Errorf("%s function can only operate on arrays of numbers, found %T", functionName, item)
	}
	s.addNumber(number, first)
	return nil
}

func (s *numericStats) addNumber(number numericResult, first bool) {
	s.sumFloat += number.floatVal
	s.sumInt += number.intVal
	if first {
		s.minInt, s.maxInt = number.intVal, number.intVal
		s.minFloat, s.maxFloat = number.floatVal, number.floatVal
		return
	}
	if number.intVal < s.minInt {
		s.minInt = number.intVal
	}
	if number.intVal > s.maxInt {
		s.maxInt = number.intVal
	}
	if number.floatVal < s.minFloat {
		s.minFloat = number.floatVal
	}
	if number.floatVal > s.maxFloat {
		s.maxFloat = number.floatVal
	}
}

func (s *numericStats) addDecimal(item any, first bool, functionName string) error {
	decimal, ok := decimalFromNumericItem(item)
	if !ok {
		return fmt.Errorf("%s function can only operate on arrays of numbers, found %T", functionName, item)
	}
	s.sumDec = s.sumDec.Add(decimal)
	if first {
		s.minDec, s.maxDec = decimal, decimal
		return nil
	}
	if decimal.Cmp(s.minDec) < 0 {
		s.minDec = decimal
	}
	if decimal.Cmp(s.maxDec) > 0 {
		s.maxDec = decimal
	}
	return nil
}

// decimalFromNumericItem converts an exact numeric element (integer or decimal)
// to Decimal. Float is excluded by domain classification.
func decimalFromNumericItem(item any) (Decimal, bool) {
	if decimal, ok := decimalValue(item); ok {
		return decimal, true
	}
	return decimalFromInteger(item)
}

func (s numericStats) sumResult() *EvaluationResult {
	switch s.domain {
	case domainDecimal:
		return newEvaluationResult(ValueTypeDecimal, s.sumDec)
	case domainFloat:
		return newEvaluationResult(ValueTypeFloat, s.sumFloat)
	default:
		return newEvaluationResult(ValueTypeInteger, s.sumInt)
	}
}

func (s numericStats) minResult() *EvaluationResult {
	switch s.domain {
	case domainDecimal:
		return newEvaluationResult(ValueTypeDecimal, s.minDec)
	case domainFloat:
		return newEvaluationResult(ValueTypeFloat, s.minFloat)
	default:
		return newEvaluationResult(ValueTypeInteger, s.minInt)
	}
}

func (s numericStats) maxResult() *EvaluationResult {
	switch s.domain {
	case domainDecimal:
		return newEvaluationResult(ValueTypeDecimal, s.maxDec)
	case domainFloat:
		return newEvaluationResult(ValueTypeFloat, s.maxFloat)
	default:
		return newEvaluationResult(ValueTypeInteger, s.maxInt)
	}
}

func (s numericStats) averageResult() *EvaluationResult {
	if s.domain == domainDecimal {
		// count is guaranteed positive: avg rejects empty arrays upstream.
		average, _ := s.sumDec.Div(decimalFromInt(int64(s.count)))
		return newEvaluationResult(ValueTypeDecimal, average)
	}
	average := s.sumFloat / float64(s.count)
	if s.domain == domainFloat || average != float64(int64(average)) {
		return newEvaluationResult(ValueTypeFloat, average)
	}
	return newEvaluationResult(ValueTypeInteger, int64(average))
}

type sortableKind int

const (
	sortableNumbers  sortableKind = iota
	sortableDecimals sortableKind = iota
	sortableStrings  sortableKind = iota
)

type sortableTally struct {
	sawString  bool
	sawNumber  bool
	sawFloat   bool
	sawDecimal bool
}

func (t *sortableTally) observe(item any) error {
	switch getValueType(item) {
	case ValueTypeString:
		t.sawString = true
	case ValueTypeInteger:
		t.sawNumber = true
	case ValueTypeFloat:
		t.sawNumber = true
		t.sawFloat = true
	case ValueTypeDecimal:
		t.sawNumber = true
		t.sawDecimal = true
	default:
		return fmt.Errorf("sort function only supports arrays of numbers or strings, found %T", item)
	}
	return nil
}

func (t sortableTally) kind() (sortableKind, error) {
	if t.sawString && t.sawNumber {
		return 0, fmt.Errorf("cannot sort an array with both strings and numbers")
	}
	if t.sawFloat && t.sawDecimal {
		return 0, errFloatDecimalMix(FunctionSort)
	}
	if t.sawString {
		return sortableStrings, nil
	}
	if t.sawDecimal {
		return sortableDecimals, nil
	}
	return sortableNumbers, nil
}

func classifySortableArray(items []any) (sortableKind, error) {
	var tally sortableTally
	for _, item := range items {
		if err := tally.observe(item); err != nil {
			return 0, err
		}
	}
	return tally.kind()
}

// sortComparators maps each sortable kind to its element-wise less function.
// sortableDecimals orders by exact value: comparing via float would reorder
// distinct exact values that collapse to the same float.
var sortComparators = map[sortableKind]func(left, right any) bool{
	sortableStrings:  stringLess,
	sortableDecimals: decimalLess,
	sortableNumbers:  floatLess,
}

func sortArray(items []any, kind sortableKind) {
	less := sortComparators[kind]
	sort.Slice(items, func(i, j int) bool { return less(items[i], items[j]) })
}

func stringLess(left, right any) bool {
	return left.(string) < right.(string)
}

func decimalLess(left, right any) bool {
	leftDecimal, _ := decimalFromNumericItem(left)
	rightDecimal, _ := decimalFromNumericItem(right)
	return leftDecimal.Cmp(rightDecimal) < 0
}

func floatLess(left, right any) bool {
	leftFloat, _ := toFloat(left)
	rightFloat, _ := toFloat(right)
	return leftFloat < rightFloat
}
