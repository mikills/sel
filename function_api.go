package sel

import (
	"fmt"
	"maps"
	"time"
)

// FunctionSpec registers a plugin function with an engine. Registered
// evaluators receive eagerly-evaluated arguments and are subject to the same
// post-checks as core builtins (MaxDecimalBits enforcement on decimal/money
// results). Arity is enforced by the registry via MinArgs/MaxArgs, so bindings
// need not re-check argument counts.
type FunctionSpec struct {
	Name    string
	MinArgs int
	MaxArgs int    // -1 = variadic (no upper bound)
	Result  string // ValueType* for schema return-type inference; "" = dynamic
	Eval    func(args []Value) (Value, error)
}

// WithFunctionSpecs registers plugin functions on the engine. Registering a
// name that collides with a core builtin or another spec is a compile-time
// error surfaced by Compile.
func WithFunctionSpecs(specs ...FunctionSpec) EngineOption {
	return func(engine *Engine) {
		engine.specs = append(engine.specs, specs...)
	}
}

func (spec FunctionSpec) contract() functionContract {
	return functionContract{min: spec.MinArgs, max: spec.MaxArgs}
}

// buildFunctionSet merges the core builtins with the engine's registered specs,
// rejecting collisions and duplicates deterministically.
func buildFunctionSet(specs []FunctionSpec) (map[string]functionEvaluator, map[string]FunctionSpec, error) {
	functions := make(map[string]functionEvaluator, len(coreFunctionEvaluators)+len(specs))
	maps.Copy(functions, coreFunctionEvaluators)
	registered := make(map[string]FunctionSpec, len(specs))
	for _, spec := range specs {
		if spec.Name == "" {
			return nil, nil, diagnosticError(CodeInvalidFunction, "function spec requires a name")
		}
		if spec.Eval == nil {
			return nil, nil, diagnosticError(
				CodeInvalidFunction,
				fmt.Sprintf("function %q requires an evaluator", spec.Name),
			)
		}
		if _, exists := coreFunctionEvaluators[spec.Name]; exists {
			return nil, nil, diagnosticError(
				CodeInvalidFunction,
				fmt.Sprintf("cannot redefine built-in function %q", spec.Name),
			)
		}
		if _, exists := registered[spec.Name]; exists {
			return nil, nil, diagnosticError(CodeInvalidFunction, fmt.Sprintf("duplicate function spec %q", spec.Name))
		}
		registered[spec.Name] = spec
		functions[spec.Name] = functionEvaluatorFromSpec(spec)
	}
	return functions, registered, nil
}

// functionEvaluatorFromSpec adapts a FunctionSpec to the core evaluator
// signature: enforce arity, evaluate arguments eagerly (metering each), invoke
// the binding, then apply the decimal-size post-check builtins get.
func functionEvaluatorFromSpec(spec FunctionSpec) functionEvaluator {
	return func(node *FunctionCallNode, context *evalState) (*EvaluationResult, error) {
		count := len(node.Arguments)
		if !spec.contract().accepts(count) {
			return nil, diagnosticError(
				CodeInvalidArgument,
				fmt.Sprintf("%s function expects %s, got %d", spec.Name, spec.contract().describe(), count),
			)
		}
		args := make([]Value, count)
		for index, argument := range node.Arguments {
			result, err := context.evaluate(argument)
			if err != nil {
				return nil, err
			}
			args[index] = Value{Type: result.Type, Value: result.Value}
		}
		out, err := spec.Eval(args)
		if err != nil {
			return nil, err
		}
		result := &EvaluationResult{Type: out.Type, Value: out.Value}
		if err := enforceResultDecimalBits(context, result); err != nil {
			return nil, err
		}
		// Array results are metered like builtin collection output so a plugin
		// cannot exceed collection or step limits by returning a huge array.
		if items, ok := result.Value.([]any); ok && result.Type == ValueTypeArray {
			if err := context.enforceCollection(len(items)); err != nil {
				return nil, err
			}
			if err := context.tickN(len(items)); err != nil {
				return nil, err
			}
		}
		return result, nil
	}
}

// InvalidArgument builds a deterministic INVALID_ARGUMENT diagnostic for plugin
// bindings without exposing the internal error constructor.
func InvalidArgument(msg string) error {
	return diagnosticError(CodeInvalidArgument, msg)
}

// NewDecimalValue wraps a Decimal as a SEL value.
func NewDecimalValue(d Decimal) Value {
	return Value{Type: ValueTypeDecimal, Value: d}
}

// NewDecimalValueFromFloat converts a float function result into a decimal
// value, rejecting NaN and infinities with INVALID_ARGUMENT so a non-finite
// result never escapes as a value.
func NewDecimalValueFromFloat(value float64) (Value, error) {
	if err := requireFiniteFloat(value); err != nil {
		return Value{}, err
	}
	decimal, err := decimalFromFloat(value)
	if err != nil {
		return Value{}, err
	}
	return NewDecimalValue(decimal), nil
}

func argAt(args []Value, index int, name string) (Value, error) {
	if index < 0 || index >= len(args) {
		return Value{}, InvalidArgument(fmt.Sprintf("%s is required", name))
	}
	return args[index], nil
}

// NumericFloat converts an arbitrary array element (Decimal, integer, float, or
// numeric string) into a float64, used by bindings that iterate collections.
func NumericFloat(value any, name string) (float64, error) {
	decimal, err := decimalFromAny(value)
	if err != nil {
		return 0, InvalidArgument(fmt.Sprintf("%s must be numeric: %s", name, err.Error()))
	}
	result, _ := decimal.rat().Float64()
	return result, nil
}

// DecimalArg extracts an exact decimal from a numeric or string argument.
func DecimalArg(args []Value, index int, name string) (Decimal, error) {
	arg, err := argAt(args, index, name)
	if err != nil {
		return Decimal{}, err
	}
	decimal, err := decimalFromAny(arg.Value)
	if err != nil {
		return Decimal{}, InvalidArgument(fmt.Sprintf("%s must be numeric: %s", name, err.Error()))
	}
	return decimal, nil
}

// FloatArg extracts a float64 from a numeric or string argument.
func FloatArg(args []Value, index int, name string) (float64, error) {
	decimal, err := DecimalArg(args, index, name)
	if err != nil {
		return 0, err
	}
	value, _ := decimal.rat().Float64()
	return value, nil
}

// IntArg extracts an integer argument, rejecting non-integer types.
func IntArg(args []Value, index int, name string) (int64, error) {
	arg, err := argAt(args, index, name)
	if err != nil {
		return 0, err
	}
	return integerValue(arg, name)
}

// StringArg extracts a string argument.
func StringArg(args []Value, index int, name string) (string, error) {
	arg, err := argAt(args, index, name)
	if err != nil {
		return "", err
	}
	value, ok := arg.Value.(string)
	if arg.Type != ValueTypeString || !ok {
		return "", diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s must be a string", name))
	}
	return value, nil
}

// BoolArg extracts a boolean-compatible argument.
func BoolArg(args []Value, index int, name string) (bool, error) {
	arg, err := argAt(args, index, name)
	if err != nil {
		return false, err
	}
	value, err := toBool(&EvaluationResult{Type: arg.Type, Value: arg.Value})
	if err != nil {
		return false, InvalidArgument(fmt.Sprintf("%s must be boolean-compatible: %s", name, err.Error()))
	}
	return value, nil
}

// ArrayArg extracts an array argument as its underlying slice.
func ArrayArg(args []Value, index int, name string) ([]any, error) {
	arg, err := argAt(args, index, name)
	if err != nil {
		return nil, err
	}
	value, ok := arg.Value.([]any)
	if arg.Type != ValueTypeArray || !ok {
		return nil, diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s must be an array", name))
	}
	return value, nil
}

// DateArg extracts a date argument.
func DateArg(args []Value, index int, name string) (time.Time, error) {
	arg, err := argAt(args, index, name)
	if err != nil {
		return time.Time{}, err
	}
	result, err := annotatedResult(ValueTypeDate, (*EvaluationResult)(&arg))
	if err != nil {
		return time.Time{}, err
	}
	value, ok := result.Value.(time.Time)
	if result.Type != ValueTypeDate || !ok {
		return time.Time{}, diagnosticError(CodeTypeMismatch, fmt.Sprintf("%s must be a date", name))
	}
	return value, nil
}

// AsMoney reports whether a value is money and returns it.
func AsMoney(v Value) (Money, bool) {
	if v.Type != ValueTypeMoney {
		return Money{}, false
	}
	money, ok := v.Value.(Money)
	return money, ok
}

// ArgAt returns the argument at index, or an INVALID_ARGUMENT error when the
// index is out of range. Bindings use it for dynamically typed arguments.
func ArgAt(args []Value, index int, name string) (Value, error) {
	return argAt(args, index, name)
}
