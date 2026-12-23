package sel

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"
)

type GlobalValue struct {
	Value any
	// Lock uses bit flags: 001 read, 010 write, 100 delete. 000 means unlocked.
	Lock int
}

var (
	errEmptyPath       = errors.New("empty path provided")
	errEmptyKeySegment = errors.New("empty key segment in path")
	errKeyNotFound     = errors.New("key not found")
	errInvalidType     = errors.New("cannot access key in value of this type")
)

// GetNestedValue resolves dotted paths such as "user.address.city" or "users.0.name".
// Numeric path segments address array/slice positions; named path segments address maps.
func GetNestedValue(data map[string]any, path string) (any, error) {
	return getNestedValue(data, path)
}

func getNestedValueFromContext(data map[string]Value, path string) (any, error) {
	return getNestedValue(data, path)
}

func getNestedValue(root any, path string) (any, error) {
	if path == "" {
		return nil, errEmptyPath
	}
	if value, exists := directPathLookup(root, path); exists {
		return unwrapFinalValue(value), nil
	}

	current := root
	for iterator := newPathIterator(path); iterator.next(); {
		value, err := resolvePathSegment(current, iterator.segment, iterator.pathSoFar(), iterator.final())
		if err != nil {
			return nil, err
		}
		current = value
	}

	return unwrapFinalValue(current), nil
}

func directPathLookup(root any, path string) (any, bool) {
	switch values := root.(type) {
	case map[string]any:
		value, exists := values[path]
		return value, exists
	case map[string]Value:
		value, exists := values[path]
		return value, exists
	default:
		return nil, false
	}
}

type pathIterator struct {
	path        string
	segment     string
	segmentEnd  int
	nextSegment int
	done        bool
}

func newPathIterator(path string) pathIterator {
	return pathIterator{path: path}
}

func (p *pathIterator) next() bool {
	if p.done {
		return false
	}
	start := p.nextSegment
	for p.segmentEnd = start; p.segmentEnd < len(p.path) && p.path[p.segmentEnd] != '.'; p.segmentEnd++ {
	}

	p.segment = p.path[start:p.segmentEnd]
	p.done = p.segmentEnd == len(p.path)
	p.nextSegment = p.segmentEnd + 1
	return true
}

func (p pathIterator) final() bool {
	return p.done
}

func (p pathIterator) pathSoFar() string {
	return p.path[:p.segmentEnd]
}

func resolvePathSegment(current any, segment, pathSoFar string, final bool) (any, error) {
	if segment == "" {
		return nil, fmt.Errorf("%w at path segment '%s'", errEmptyKeySegment, pathSoFar)
	}

	current = unwrapFinalValue(current)
	if index, ok := parsePathIndex(segment); ok {
		return resolveIndexSegment(current, segment, index, pathSoFar, final)
	}

	return resolveMapSegment(current, segment, pathSoFar, final)
}

func parsePathIndex(segment string) (int, bool) {
	index, err := strconv.Atoi(segment)
	return index, err == nil
}

func resolveIndexSegment(current any, rawSegment string, index int, pathSoFar string, final bool) (any, error) {
	switch array := current.(type) {
	case []any:
		if err := validateIndex(index, len(array), pathSoFar); err != nil {
			return nil, err
		}
		return unwrapFinalValue(array[index]), nil

	case []Value:
		if err := validateIndex(index, len(array), pathSoFar); err != nil {
			return nil, err
		}
		if final {
			return array[index], nil
		}
		return array[index].Value, nil

	default:
		value := reflect.ValueOf(current)
		if value.Kind() == reflect.Slice || value.Kind() == reflect.Array {
			if err := validateIndex(index, value.Len(), pathSoFar); err != nil {
				return nil, err
			}
			return unwrapFinalValue(value.Index(index).Interface()), nil
		}
		return nil, fmt.Errorf(
			"cannot use numeric key '%s' on non-array value at path segment '%s'",
			rawSegment,
			pathSoFar,
		)
	}
}

func validateIndex(index, length int, pathSoFar string) error {
	if index >= 0 && index < length {
		return nil
	}
	return fmt.Errorf("index %d out of bounds for array of length %d at path segment '%s'", index, length, pathSoFar)
}

func resolveMapSegment(current any, key, pathSoFar string, final bool) (any, error) {
	switch values := current.(type) {
	case map[string]any:
		value, exists := values[key]
		if !exists {
			return nil, fmt.Errorf("%w '%s' at path segment '%s'", errKeyNotFound, key, pathSoFar)
		}
		return unwrapFinalValue(value), nil

	case map[string]Value:
		value, exists := values[key]
		if !exists {
			return nil, fmt.Errorf("%w '%s' at path segment '%s'", errKeyNotFound, key, pathSoFar)
		}
		if final {
			return value, nil
		}
		return value.Value, nil

	default:
		return nil, fmt.Errorf(
			"%w: cannot access key '%s' in value of type %T at path segment '%s'",
			errInvalidType,
			key,
			current,
			pathSoFar,
		)
	}
}

// unwrapFinalValue removes SEL wrapper types before path traversal or before returning values.
func unwrapFinalValue(current any) any {
	for {
		switch value := current.(type) {
		case GlobalValue:
			current = value.Value
		case Value:
			current = value.Value
		default:
			return current
		}
	}
}

func Unwrap[T any](data any) (*T, error) {
	if value, ok := data.(T); ok {
		return &value, nil
	}
	return nil, fmt.Errorf("value is not a %T", *new(T))
}

// ValueFromType converts ordinary Go values into SEL's tagged Value representation.
func ValueFromType[T any](value T) (Value, error) {
	return valueFromAny(value)
}

func evaluationValueFromAny(value any) (Value, error) {
	switch wrapped := value.(type) {
	case Value:
		return wrapped, nil
	case GlobalValue:
		return evaluationValueFromAny(wrapped.Value)
	default:
		return valueFromAny(value)
	}
}

func valueFromAny(value any) (Value, error) {
	if value == nil {
		return Value{}, errors.New("unsupported type: <nil>, not one of the predefined ValueType constants")
	}

	if typedValue, ok := valueFromKnownType(value); ok {
		return typedValue, nil
	}

	valueType, ok := valueTypeFromKind(reflect.TypeOf(value).Kind())
	if !ok {
		return Value{}, fmt.Errorf("unsupported type: %T, not one of the predefined ValueType constants", value)
	}

	return Value{Type: valueType, Value: value}, nil
}

func valueFromKnownType(value any) (Value, bool) {
	for _, converter := range knownValueConverters {
		if converted, ok := converter(value); ok {
			return converted, true
		}
	}
	return Value{}, false
}

type knownValueConverter func(value any) (Value, bool)

var knownValueConverters = []knownValueConverter{
	integerValueConverter,
	floatValueConverter,
	scalarValueConverter,
	collectionValueConverter,
	dateValueConverter,
	financialValueConverter,
	functionValueConverter,
}

func integerValueConverter(value any) (Value, bool) {
	_, signed := signedIntegerValue(value)
	_, unsigned := unsignedIntegerValue(value)
	if signed || unsigned {
		return Value{Type: ValueTypeInteger, Value: value}, true
	}
	return Value{}, false
}

func floatValueConverter(value any) (Value, bool) {
	if _, ok := floatValue(value); ok {
		return Value{Type: ValueTypeFloat, Value: value}, true
	}
	return Value{}, false
}

func scalarValueConverter(value any) (Value, bool) {
	switch value.(type) {
	case string:
		return Value{Type: ValueTypeString, Value: value}, true
	case bool:
		return Value{Type: ValueTypeBool, Value: value}, true
	default:
		return Value{}, false
	}
}

func collectionValueConverter(value any) (Value, bool) {
	switch value.(type) {
	case []any:
		return Value{Type: ValueTypeArray, Value: value}, true
	case map[string]any:
		return Value{Type: ValueTypeMap, Value: value}, true
	default:
		return Value{}, false
	}
}

func dateValueConverter(value any) (Value, bool) {
	if _, ok := value.(time.Time); ok {
		return Value{Type: ValueTypeDate, Value: value}, true
	}
	return Value{}, false
}

func financialValueConverter(value any) (Value, bool) {
	if decimal, ok := decimalValue(value); ok {
		return Value{Type: ValueTypeDecimal, Value: decimal}, true
	}
	if _, ok := value.(Money); ok {
		return Value{Type: ValueTypeMoney, Value: value}, true
	}
	return Value{}, false
}

func functionValueConverter(value any) (Value, bool) {
	if _, ok := value.(func()); ok {
		return Value{Type: ValueTypeFunction, Value: value}, true
	}
	return Value{}, false
}

func valueTypeFromKind(kind reflect.Kind) (string, bool) {
	switch kind {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return ValueTypeInteger, true
	case reflect.Float32, reflect.Float64:
		return ValueTypeFloat, true
	case reflect.String:
		return ValueTypeString, true
	case reflect.Bool:
		return ValueTypeBool, true
	case reflect.Array, reflect.Slice:
		return ValueTypeArray, true
	case reflect.Map:
		return ValueTypeMap, true
	case reflect.Func:
		return ValueTypeFunction, true
	default:
		return "", false
	}
}
