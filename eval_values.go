package sel

import (
	"fmt"
	"reflect"
	"time"
)

const (
	errTypeAssertionArray = "type assertion failed for array"
	errTypeAssertionDate  = "type assertion failed for date"
	errTypeAssertionMoney = "type assertion failed for money"
)

func newEvaluationResult(valueType string, value any) *EvaluationResult {
	return &EvaluationResult{Type: valueType, Value: value}
}

func toFloat(value any) (float64, error) {
	if intVal, ok := signedIntegerValue(value); ok {
		return float64(intVal), nil
	}
	if uintVal, ok := unsignedIntegerValue(value); ok {
		return float64(uintVal), nil
	}
	if floatVal, ok := floatValue(value); ok {
		return floatVal, nil
	}
	return 0, fmt.Errorf("cannot convert %T to float64", value)
}

func toInt(value any) (int64, error) {
	if intVal, ok := signedIntegerValue(value); ok {
		return intVal, nil
	}
	if uintVal, ok := unsignedIntegerValue(value); ok {
		if uintVal > maxInt64AsUint64 {
			return 0, fmt.Errorf("cannot convert %T value %d to int64", value, uintVal)
		}
		return int64(uintVal), nil
	}
	if floatVal, ok := floatValue(value); ok {
		return int64(floatVal), nil
	}
	return 0, fmt.Errorf("cannot convert %T to int64", value)
}

const maxInt64AsUint64 = uint64(^uint64(0) >> 1)

func signedIntegerValue(value any) (int64, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	default:
		return 0, false
	}
}

func unsignedIntegerValue(value any) (uint64, bool) {
	switch v := value.(type) {
	case uint:
		return uint64(v), true
	case uint8:
		return uint64(v), true
	case uint16:
		return uint64(v), true
	case uint32:
		return uint64(v), true
	case uint64:
		return v, true
	default:
		return 0, false
	}
}

func floatValue(value any) (float64, bool) {
	switch v := value.(type) {
	case float32:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}

func getValueType(value any) string {
	if converted, ok := valueFromKnownType(value); ok {
		return converted.Type
	}
	if value != nil {
		if valueType, ok := valueTypeFromKind(reflect.TypeOf(value).Kind()); ok {
			return valueType
		}
	}
	return fmt.Sprintf("unknown(%T)", value)
}

type boolEvaluator func(value any) (bool, error)

var boolEvaluators = map[string]boolEvaluator{
	ValueTypeBool:    boolValue,
	ValueTypeInteger: integerBoolValue,
	ValueTypeFloat:   floatBoolValue,
	ValueTypeString:  stringBoolValue,
	ValueTypeDate:    dateBoolValue,
	ValueTypeDecimal: decimalBoolValue,
	ValueTypeMoney:   moneyBoolValue,
}

func toBool(result *EvaluationResult) (bool, error) {
	evaluator, ok := boolEvaluators[result.Type]
	if !ok {
		return false, fmt.Errorf("cannot convert type %s to boolean", result.Type)
	}
	return evaluator(result.Value)
}

func integerBoolValue(value any) (bool, error) {
	intVal, err := toInt(value)
	return intVal != 0, err
}

func floatBoolValue(value any) (bool, error) {
	floatVal, err := toFloat(value)
	return floatVal != 0, err
}

func stringBoolValue(value any) (bool, error) {
	strVal, ok := value.(string)
	if !ok {
		return false, fmt.Errorf("type assertion failed for string")
	}
	return len(strVal) > 0, nil
}

func dateBoolValue(value any) (bool, error) {
	_, ok := value.(time.Time)
	if !ok {
		return false, fmt.Errorf(errTypeAssertionDate)
	}
	return true, nil
}

func decimalBoolValue(value any) (bool, error) {
	decimal, err := decimalFromAny(value)
	return decimal.Sign() != 0, err
}

func moneyBoolValue(value any) (bool, error) {
	money, ok := value.(Money)
	if !ok {
		return false, fmt.Errorf(errTypeAssertionMoney)
	}
	return money.Amount.Sign() != 0, nil
}

func boolValue(value any) (bool, error) {
	boolVal, ok := value.(bool)
	if !ok {
		return false, fmt.Errorf("type assertion failed for boolean")
	}
	return boolVal, nil
}
