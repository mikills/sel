package sel

import (
	"fmt"
	"maps"
	"reflect"
	"sort"
)

func evaluateFilterFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	if len(node.Arguments) != 2 {
		return nil, fmt.Errorf("filter function requires exactly 2 arguments: array and expression")
	}

	arrayValue, err := evaluatedArrayArgument(node, context, 0, "first argument to filter must be an array")
	if err != nil {
		return nil, err
	}

	filteredArray := make([]any, 0, len(arrayValue))
	itemContext := make(map[string]Value, len(context)+1)
	for _, item := range arrayValue {
		clear(itemContext)
		maps.Copy(itemContext, context)
		itemContext["item"] = Value{Type: getValueType(item), Value: item}

		keep, err := evaluateFilterPredicate(node.Arguments[1], itemContext)
		if err != nil {
			return nil, err
		}
		if keep {
			filteredArray = append(filteredArray, item)
		}
	}

	return newEvaluationResult(ValueTypeArray, filteredArray), nil
}

func evaluateFilterPredicate(predicate ExpressionNode, context map[string]Value) (bool, error) {
	result, err := predicate.Evaluate(context)
	if err != nil {
		return false, err
	}
	return toBool(result)
}

func evaluateLenFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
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

func evaluateSumFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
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
	return stats.sumResult(), nil
}

func evaluateSortFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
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

func evaluateMinFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	stats, err := numericStatsForRequiredArray(node, context, FunctionMin)
	if err != nil {
		return nil, err
	}
	return stats.minResult(), nil
}

func evaluateMaxFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	stats, err := numericStatsForRequiredArray(node, context, FunctionMax)
	if err != nil {
		return nil, err
	}
	return stats.maxResult(), nil
}

func evaluateAvgFunction(node *FunctionCallNode, context map[string]Value) (*EvaluationResult, error) {
	stats, err := numericStatsForRequiredArray(node, context, FunctionAvg)
	if err != nil {
		return nil, err
	}
	return stats.averageResult(), nil
}

var numericArrayArgumentPrefixes = map[string]string{
	FunctionSum: "sum function requires an array argument",
	FunctionMin: "min function requires an array argument",
	FunctionMax: "max function requires an array argument",
	FunctionAvg: "avg function requires an array argument",
}

func singleNumericArrayArgument(node *FunctionCallNode, context map[string]Value, functionName string) ([]any, error) {
	if len(node.Arguments) != 1 {
		return nil, fmt.Errorf("%s function requires exactly 1 argument (an array of numbers)", functionName)
	}
	return evaluatedArrayArgument(node, context, 0, numericArrayArgumentPrefixes[functionName])
}

func evaluatedArrayArgument(
	node *FunctionCallNode,
	context map[string]Value,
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
	if err := enforceCollectionLimit(context, len(arrayVal)); err != nil {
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

type numericStats struct {
	count    int
	hasFloat bool
	sumInt   int64
	sumFloat float64
	minInt   int64
	maxInt   int64
	minFloat float64
	maxFloat float64
}

func numericStatsForRequiredArray(node *FunctionCallNode, context map[string]Value, functionName string) (numericStats, error) {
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
	var stats numericStats
	for index, item := range arrayValue {
		number, err := numericFromAny(item)
		if err != nil {
			return numericStats{}, fmt.Errorf("%s function can only operate on arrays of numbers, found %T", functionName, item)
		}
		stats.add(number, index == 0)
	}
	return stats, nil
}

func numericFromAny(value any) (numericResult, error) {
	return numericFromResult(&EvaluationResult{Type: getValueType(value), Value: value})
}

func (s *numericStats) add(number numericResult, first bool) {
	s.count++
	s.sumFloat += number.floatVal
	if number.isFloat {
		s.hasFloat = true
	} else {
		s.sumInt += number.intVal
	}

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

func (s numericStats) sumResult() *EvaluationResult {
	if s.hasFloat {
		return newEvaluationResult(ValueTypeFloat, s.sumFloat)
	}
	return newEvaluationResult(ValueTypeInteger, s.sumInt)
}

func (s numericStats) minResult() *EvaluationResult {
	if s.hasFloat {
		return newEvaluationResult(ValueTypeFloat, s.minFloat)
	}
	return newEvaluationResult(ValueTypeInteger, s.minInt)
}

func (s numericStats) maxResult() *EvaluationResult {
	if s.hasFloat {
		return newEvaluationResult(ValueTypeFloat, s.maxFloat)
	}
	return newEvaluationResult(ValueTypeInteger, s.maxInt)
}

func (s numericStats) averageResult() *EvaluationResult {
	average := s.sumFloat / float64(s.count)
	if s.hasFloat || average != float64(int64(average)) {
		return newEvaluationResult(ValueTypeFloat, average)
	}
	return newEvaluationResult(ValueTypeInteger, int64(average))
}

type sortableKind int

const (
	sortableNumbers sortableKind = iota
	sortableStrings sortableKind = iota
)

func classifySortableArray(items []any) (sortableKind, error) {
	kind := sortableNumbers
	for _, item := range items {
		itemType := getValueType(item)
		if itemType == ValueTypeString {
			if kind == sortableNumbers && item != items[0] {
				return 0, fmt.Errorf("cannot sort an array with both strings and numbers")
			}
			kind = sortableStrings
			continue
		}
		if itemType != ValueTypeInteger && itemType != ValueTypeFloat {
			return 0, fmt.Errorf("sort function only supports arrays of numbers or strings, found %T", item)
		}
		if kind == sortableStrings {
			return 0, fmt.Errorf("cannot sort an array with both strings and numbers")
		}
	}
	return kind, nil
}

func sortArray(items []any, kind sortableKind) {
	if kind == sortableStrings {
		sort.Slice(items, func(i, j int) bool { return items[i].(string) < items[j].(string) })
		return
	}
	sort.Slice(items, func(i, j int) bool {
		left, _ := toFloat(items[i])
		right, _ := toFloat(items[j])
		return left < right
	})
}
