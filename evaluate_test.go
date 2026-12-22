package sel

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEvaluateExpression(t *testing.T) {
	opTest := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   EvaluationResult
	}{
		{
			name:       "evaluate integer",
			expression: "2 + 4",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeInteger, Value: int64(6)},
		},
		{
			name:       "evaluate float",
			expression: "a + b",
			data: map[string]Value{
				"a": {Type: ValueTypeFloat, Value: float64(2.4)},
				"b": {Type: ValueTypeFloat, Value: float64(3.5)},
			},
			expected: EvaluationResult{Type: ValueTypeFloat, Value: float64(5.9)},
		},
		{
			name:       "evaluate variable",
			expression: "age + 5",
			data: map[string]Value{
				"age": {Type: ValueTypeInteger, Value: int64(25)},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(30)},
		},
		{
			name:       "evaluate integer subtraction",
			expression: "10 - 3",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeInteger, Value: int64(7)},
		},
		{
			name:       "evaluate float subtraction",
			expression: "a - b",
			data: map[string]Value{
				"a": {Type: ValueTypeFloat, Value: float64(7.5)},
				"b": {Type: ValueTypeFloat, Value: float64(2.1)},
			},
			expected: EvaluationResult{Type: ValueTypeFloat, Value: float64(5.4)},
		},
		{
			name:       "evaluate variable subtraction",
			expression: "salary - 1000",
			data: map[string]Value{
				"salary": {Type: ValueTypeInteger, Value: int64(50000)},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(49000)},
		},
		{
			name:       "mixeed addition and subtraction",
			expression: "2 + 4 + 8 + 7 - 6",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeInteger, Value: int64(15)},
		},
		{
			name:       "evaluate integer multiplication",
			expression: "5 * 6",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeInteger, Value: int64(30)},
		},
		{
			name:       "evaluate float multiplication",
			expression: "a * b",
			data: map[string]Value{
				"a": {Type: ValueTypeFloat, Value: float64(2.5)},
				"b": {Type: ValueTypeFloat, Value: float64(4.0)},
			},
			expected: EvaluationResult{Type: ValueTypeFloat, Value: float64(10.0)},
		},
		{
			name:       "evaluate variable multiplication",
			expression: "quantity * 10",
			data: map[string]Value{
				"quantity": {Type: ValueTypeInteger, Value: int64(3)},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(30)},
		},
		{
			name:       "evaluate integer division",
			expression: "15 / 3",
			data:       nil,
			// int / int is exact decimal division: 15 / 3 is decimal 5, not integer 5.
			expected: EvaluationResult{Type: ValueTypeDecimal, Value: mustDecimal(t, "5")},
		},
		{
			name:       "evaluate float division",
			expression: "a / b",
			data: map[string]Value{
				"a": {Type: ValueTypeFloat, Value: float64(10.0)},
				"b": {Type: ValueTypeFloat, Value: float64(2.5)},
			},
			expected: EvaluationResult{Type: ValueTypeFloat, Value: float64(4.0)},
		},
		{
			name:       "evaluate variable division",
			expression: "total / 4",
			data: map[string]Value{
				"total": {Type: ValueTypeInteger, Value: int64(20)},
			},
			expected: EvaluationResult{Type: ValueTypeDecimal, Value: mustDecimal(t, "5")},
		},
		{
			name:       "evaluate integer modulo",
			expression: "17 % 5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeInteger, Value: int64(2)},
		},
		{
			name:       "evaluate variable modulo",
			expression: "number % 3",
			data: map[string]Value{
				"number": {Type: ValueTypeInteger, Value: int64(11)},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(2)},
		},
		{
			name:       "integer is equal",
			expression: "5 == 5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "float is equal",
			expression: "2.5 != 2.5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "integer greater than",
			expression: "10 > 5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "integer less than",
			expression: "10 < 5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: false},
		}, {
			name:       "integer greater than equal float",
			expression: "8 >= 2.5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "integer less than",
			expression: "6 < 5",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "double sided truth",
			expression: "6 > 5 OR 5 < 7",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "right sided truth",
			expression: "6 > 5 OR 5 > 7",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "left sided truth",
			expression: "6 < 5 OR 5 < 7",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "double sided truth AND op",
			expression: "6 > 5 AND 5 < 7",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "right sided truth AND op",
			expression: "6 > 5 AND 5 > 7",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "left sided truth AND op",
			expression: "6 < 5 AND 5 < 7",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "logical NOT greater than",
			expression: "6 > 5 AND NOT (-5 > -6)",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "prefix not greater than",
			expression: "6 > 5 AND -5 > -6",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "if then else string",
			expression: "IF (6 > 5) AND (-5 > -6) AND (7 > 4) THEN \"success\" ELSE \"fail\"",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeString, Value: "success"},
		},
		{
			name:       "if then else integer",
			expression: "IF (6 > 5) AND (-5 > -6) AND (7 > 4) THEN 20 ELSE 80",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeInteger, Value: int64(20)},
		},
		{
			name:       "if then else bool string",
			expression: "IF (6 > 5) AND (-5 > -6) AND (7 > 4) THEN \"true\" ELSE \"false\"",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeString, Value: "true"},
		},
		{
			name:       "if then else bool string",
			expression: "IF (6 > 5) AND (-5 > -6) AND (7 > 4) THEN true ELSE false",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeBool, Value: true},
		},
		{
			name:       "if then else bool",
			expression: "IF (8 < 4) AND (-3 > -9) AND (20 > 4) THEN \"sing\" ELSE IF 2 < 3 THEN \"still\" ELSE \"song\"",
			data:       nil,
			expected:   EvaluationResult{Type: ValueTypeString, Value: "still"},
		},
		{
			name:       "if then else bool with variables",
			expression: "IF (some_variable + 2 - -2 < 4) AND (-3 > -not_some_variable) AND (20 > 4) THEN true ELSE false",
			data: map[string]Value{
				"some_variable":     {Type: ValueTypeInteger, Value: int64(8)},
				"not_some_variable": {Type: ValueTypeInteger, Value: int64(-9)},
			},
			expected: EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "if then else bool with nested variables",
			expression: "IF (some_variable + 2 - -2 < 4) AND (-3 > -not_some_variable.other) AND (20 > 4) THEN true ELSE false",
			data: map[string]Value{
				"some_variable": {Type: ValueTypeInteger, Value: int64(8)},
				"not_some_variable": {Type: ValueTypeMap, Value: map[string]any{
					"other": int64(-9),
				}},
			},
			expected: EvaluationResult{Type: ValueTypeBool, Value: false},
		},
		{
			name:       "simple nested variable access",
			expression: "user.profile.age * 2",
			data: map[string]Value{
				"user": {Type: ValueTypeMap, Value: map[string]any{
					"profile": map[string]any{
						"age":  int64(25),
						"name": "John",
					},
				}},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(50)},
		},
		{
			name:       "array access with nested variable",
			expression: "users.1.score + 10",
			data: map[string]Value{
				"users": {Type: ValueTypeArray, Value: []any{
					map[string]any{"name": "Alice", "score": int64(85)},
					map[string]any{"name": "Bob", "score": int64(92)},
					map[string]any{"name": "Carol", "score": int64(78)},
				}},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(102)},
		},
		{
			name:       "deeply nested map structure",
			expression: `IF company.departments.engineering.budget > 100000 THEN "High Budget" ELSE "Low Budget"`,
			data: map[string]Value{
				"company": {Type: ValueTypeMap, Value: map[string]any{
					"departments": map[string]any{
						"engineering": map[string]any{
							"budget":    int64(150000),
							"headcount": int64(12),
						},
						"marketing": map[string]any{
							"budget":    int64(80000),
							"headcount": int64(5),
						},
					},
				}},
			},
			expected: EvaluationResult{Type: ValueTypeString, Value: "High Budget"},
		},
		{
			name:       "complex nested access with arrays and maps",
			expression: "teams.1.members.0.skills.coding + teams.0.members.1.skills.design",
			data: map[string]Value{
				"teams": {Type: ValueTypeArray, Value: []any{
					map[string]any{
						"name": "Frontend",
						"members": []any{
							map[string]any{
								"name":   "Dave",
								"skills": map[string]any{"coding": int64(70), "design": int64(85)},
							},
							map[string]any{
								"name":   "Emma",
								"skills": map[string]any{"coding": int64(65), "design": int64(90)},
							},
						},
					},
					map[string]any{
						"name": "Backend",
						"members": []any{
							map[string]any{
								"name":   "Frank",
								"skills": map[string]any{"coding": int64(95), "design": int64(40)},
							},
							map[string]any{
								"name":   "Grace",
								"skills": map[string]any{"coding": int64(85), "design": int64(55)},
							},
						},
					},
				}},
			},
			expected: EvaluationResult{Type: ValueTypeInteger, Value: int64(185)},
		},
	}
	for _, tt := range opTest {
		t.Run(tt.name, func(t *testing.T) {
			results, err := Evaluate(nil, tt.expression, tt.data)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, *results)

		})
	}
}

func TestEvaluateFilterFunction(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "filter even numbers",
			expression: "filter([1, 2, 3, 4], item % 2 == 0)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(2), int64(4)},
			},
		},
		{
			name:       "filter numbers greater than 3",
			expression: "filter([1, 2, 3, 4, 5], item > 3)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(4), int64(5)},
			},
		},
		{
			name:       "filter with complex condition",
			expression: "filter([10, 20, 30, 40], item > 15 AND item < 35)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(20), int64(30)},
			},
		},
		{
			name:       "filter using variable array",
			expression: "filter(numbers, item % 2 == 0)",
			data: map[string]Value{
				"numbers": {Type: ValueTypeArray, Value: []any{int64(1), int64(2), int64(3), int64(4)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(2), int64(4)},
			},
		},
		{
			name:       "filter using variable in condition",
			expression: "filter([1, 2, 3, 4, 5], item > threshold)",
			data: map[string]Value{
				"threshold": {Type: ValueTypeInteger, Value: int64(3)},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(4), int64(5)},
			},
		},
		{
			name:       "error: first argument not an array",
			expression: "filter(42, item > 0)",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: missing arguments",
			expression: "filter()",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: wrong number  arguments",
			expression: "filter([1, 2, 3])",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			expectedArray, ok := tt.expected.Value.([]any)
			assert.True(t, ok, "expected value should be array")

			resultArray, ok := result.Value.([]any)
			assert.True(t, ok, "result value should be array")

			assert.Equal(t, len(expectedArray), len(resultArray))
			for i, expectedItem := range expectedArray {
				assert.Equal(t, expectedItem, resultArray[i])
			}
		})
	}
}

func TestEvaluateLenFunction(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "len of string",
			expression: "len(\"hello\")",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(5),
			},
		},
		{
			name:       "len of empty string",
			expression: "len(\"\")",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(0),
			},
		},
		{
			name:       "len of array",
			expression: "len([1, 2, 3, 4, 5])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(5),
			},
		},
		{
			name:       "len of empty array",
			expression: "len([])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(0),
			},
		},
		{
			name:       "len of variable (string)",
			expression: "len(text)",
			data: map[string]Value{
				"text": {Type: ValueTypeString, Value: "hello world"},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(11),
			},
		},
		{
			name:       "len of variable (array)",
			expression: "len(numbers)",
			data: map[string]Value{
				"numbers": {Type: ValueTypeArray, Value: []any{int64(1), int64(2), int64(3)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(3),
			},
		},
		{
			name:       "len in arithmetic expression",
			expression: "len(\"test\") * 2",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(8),
			},
		},
		{
			name:       "len nested in conditional",
			expression: "IF len(text) > 5 THEN \"long\" ELSE \"short\"",
			data: map[string]Value{
				"text": {Type: ValueTypeString, Value: "hello world"},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "long",
			},
		},
		{
			name:       "error: len without arguments",
			expression: "len()",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: len with too many arguments",
			expression: "len(\"hello\", \"world\")",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: len with unsupported type",
			expression: "len(42)",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: len with boolean",
			expression: "len(true)",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Value, result.Value)
		})
	}
}

func TestEvaluateSumFunction(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "sum of integers",
			expression: "sum([1, 2, 3, 4, 5])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(15),
			},
		},
		{
			name:       "sum of host floats",
			expression: "sum(nums)",
			data: map[string]Value{
				"nums": {Type: ValueTypeArray, Value: []any{float64(1.5), float64(2.5), float64(3.0)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeFloat,
				Value: float64(7.0),
			},
		},
		{
			name:       "sum of decimal literals is exact",
			expression: "sum([1.5, 2.5, 3.0])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "7"),
			},
		},
		{
			name:       "sum of mixed int and decimal literals",
			expression: "sum([1, 2.5, 3, 4.5])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "11"),
			},
		},
		{
			name:       "sum mixing host float and decimal literal",
			expression: "sum([f, 2.5])",
			data: map[string]Value{
				"f": {Type: ValueTypeFloat, Value: float64(1.5)},
			},
			expected: decimalEvalResult(t, "4"),
		},
		{
			name:       "sum of empty array",
			expression: "sum([])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(0),
			},
		},
		{
			name:       "sum of variable array",
			expression: "sum(numbers)",
			data: map[string]Value{
				"numbers": {Type: ValueTypeArray, Value: []any{int64(5), int64(10), int64(15)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(30),
			},
		},
		{
			name:       "sum and arithmetic expression",
			expression: "sum([1, 2, 3]) * 2",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(12),
			},
		},
		{
			name:       "error: sum without arguments",
			expression: "sum()",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: sum with non-array argument",
			expression: "sum(42)",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: sum with array of strings",
			expression: "sum([\"a\", \"b\", \"c\"])",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Value, result.Value)
		})
	}
}

func TestEvaluateSortFunction(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "sort integers",
			expression: "sort([5, 3, 1, 4, 2])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(1), int64(2), int64(3), int64(4), int64(5)},
			},
		},
		{
			name:       "sort host floats",
			expression: "sort(nums)",
			data: map[string]Value{
				"nums": {Type: ValueTypeArray, Value: []any{float64(3.5), float64(1.0), float64(2.5)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{float64(1.0), float64(2.5), float64(3.5)},
			},
		},
		{
			name:       "sort decimal literals exactly",
			expression: "sort([3.5, 1.0, 2.5])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{mustDecimal(t, "1.0"), mustDecimal(t, "2.5"), mustDecimal(t, "3.5")},
			},
		},
		{
			name:       "sort mixed int and decimal literals",
			expression: "sort([3.5, 1, 4, 2.5])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(1), mustDecimal(t, "2.5"), mustDecimal(t, "3.5"), int64(4)},
			},
		},
		{
			name:       "sort strings",
			expression: "sort([\"z\", \"a\", \"m\", \"c\"])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{"a", "c", "m", "z"},
			},
		},
		{
			name:       "sort empty array",
			expression: "sort([])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{},
			},
		},
		{
			name:       "sort variable array",
			expression: "sort(words)",
			data: map[string]Value{
				"words": {Type: ValueTypeArray, Value: []any{"zebra", "apple", "banana"}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{"apple", "banana", "zebra"},
			},
		},
		{
			name:       "function chaining",
			expression: "len(sort([5, 3, 1, 4, 2]))",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(5),
			},
		},
		{
			name:       "error: sort without arguments",
			expression: "sort()",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: sort with non-array argument",
			expression: "sort(42)",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: sort with mixed string and number array",
			expression: "sort([\"a\", 1, \"b\"])",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			if expectedArray, ok := tt.expected.Value.([]any); ok {
				resultArray, ok := result.Value.([]any)
				assert.True(t, ok, "result value should be array")
				assert.Equal(t, len(expectedArray), len(resultArray))

				for i, expectedItem := range expectedArray {
					switch expected := expectedItem.(type) {
					case int64:
						actual, ok := resultArray[i].(int64)
						assert.True(t, ok, "element %d should be int64", i)
						assert.Equal(t, expected, actual)
					case float64:
						actual, ok := resultArray[i].(float64)
						assert.True(t, ok, "element %d should be float64", i)
						assert.InDelta(t, expected, actual, 0.0001)
					case string:
						actual, ok := resultArray[i].(string)
						assert.True(t, ok, "element %d should be string", i)
						assert.Equal(t, expected, actual)
					}
				}
			} else {
				assert.Equal(t, tt.expected.Value, result.Value)
			}
		})
	}
}

func TestDateExpressions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "date comparison equal",
			expression: "2023-01-15 == 2023-01-15",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeBool,
				Value: true,
			},
			expectErr: false,
		},
		{
			name:       "date comparison not equal",
			expression: "2023-01-15 != 2023-01-16",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeBool,
				Value: true,
			},
			expectErr: false,
		},
		{
			name:       "date comparison greater than",
			expression: "2023-01-15 > 2022-12-31",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeBool,
				Value: true,
			},
			expectErr: false,
		},
		{
			name:       "date in conditional",
			expression: "IF 2023-01-15 > 2022-12-31 THEN \"newer\" ELSE \"older\"",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "newer",
			},
			expectErr: false,
		},
		{
			name:       "date from string",
			expression: "date(\"2023-01-15\") == 2023-01-15",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeBool,
				Value: true,
			},
			expectErr: false,
		},
		{
			name:       "date diff calculation",
			expression: "dateDiff(2023-01-15, 2023-01-10)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(5),
			},
			expectErr: false,
		},
		{
			name:       "filter by date",
			expression: "filter([2023-01-01, 2023-01-15, 2023-01-31], item > 2023-01-10)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{mustParseDate("2023-01-15"), mustParseDate("2023-01-31")},
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			if result.Type == ValueTypeArray {
				expectedDates, ok := tt.expected.Value.([]any)
				assert.True(t, ok)
				resultDates, ok := result.Value.([]any)
				assert.True(t, ok)
				assert.Equal(t, len(expectedDates), len(resultDates))

				for i := range expectedDates {
					expectedDate, ok := expectedDates[i].(time.Time)
					assert.True(t, ok)
					resultDate, ok := resultDates[i].(time.Time)
					assert.True(t, ok)
					assert.True(t, expectedDate.Equal(resultDate))
				}
			} else {
				assert.Equal(t, tt.expected.Value, result.Value)
			}
		})
	}
}

func TestDateAccessorFunctions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "extract year",
			expression: "year(2023-06-15)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(2023),
			},
		},
		{
			name:       "extract month",
			expression: "month(2023-06-15)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(6),
			},
		},
		{
			name:       "extract day",
			expression: "day(2023-06-15)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(15),
			},
		},
		{
			name:       "use date accessors in arithmetic",
			expression: "year(2023-06-15) - 2000",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(23),
			},
		},
		{
			name:       "use date accessors in comparison",
			expression: "month(2023-06-15) < 7",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeBool,
				Value: true,
			},
		},
		{
			name:       "use date accessors with variables",
			expression: "day(birthdate) == 15",
			data: map[string]Value{
				"birthdate": {
					Type:  ValueTypeDate,
					Value: mustParseDate("2023-06-15"),
				},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeBool,
				Value: true,
			},
		},
		{
			name:       "filter dates by year",
			expression: "filter([2022-01-15, 2023-02-20, 2023-03-25], year(item) == 2023)",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{mustParseDate("2023-02-20"), mustParseDate("2023-03-25")},
			},
		},
		{
			name:       "error: year with non-date argument",
			expression: `year("2023-06-15")`,
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: month with no arguments",
			expression: "month()",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Value, result.Value)
		})
	}
}

func TestArrayNumericFunctions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "max integers",
			expression: "max([1, 5, 3, 9, 2])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(9),
			},
		},
		{
			name:       "max host floats",
			expression: "max(nums)",
			data: map[string]Value{
				"nums": {Type: ValueTypeArray, Value: []any{float64(1.5), float64(5.2), float64(3.7), float64(2.1)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeFloat,
				Value: float64(5.2),
			},
		},
		{
			name:       "max mixed int and decimal literals",
			expression: "max([1, 5.2, 3, 9.1, 2])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "9.1"),
			},
		},
		{
			name:       "error: max empty array",
			expression: "max([])",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "min integers",
			expression: "min([5, 1, 3, 9, 2])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(1),
			},
		},
		{
			name:       "min host floats",
			expression: "min(nums)",
			data: map[string]Value{
				"nums": {Type: ValueTypeArray, Value: []any{float64(5.2), float64(1.5), float64(3.7), float64(2.1)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeFloat,
				Value: float64(1.5),
			},
		},
		{
			name:       "min mixed int and decimal literals",
			expression: "min([5, 1.5, 3, 9, 2.1])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "1.5"),
			},
		},
		{
			name:       "avg integers with integer result",
			expression: "avg([2, 4, 6, 8])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(5),
			},
		},
		{
			name:       "avg integers with fractional decimal result",
			expression: "avg([1, 2, 3, 4])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "2.5"),
			},
		},
		{
			name:       "avg host floats",
			expression: "avg(nums)",
			data: map[string]Value{
				"nums": {Type: ValueTypeArray, Value: []any{float64(1.5), float64(2.5), float64(3.5), float64(4.5)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeFloat,
				Value: float64(3.0),
			},
		},
		{
			name:       "avg mixed int and decimal literals",
			expression: "avg([1, 2.5, 3, 4.5])",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "2.75"),
			},
		},

		{
			name:       "min mixed int and decimal literals with var",
			expression: "min([1, some_var, 2.5, 3, 4.5])",
			data: map[string]Value{
				"some_var": {Type: ValueTypeInteger, Value: int64(3)},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeDecimal,
				Value: mustDecimal(t, "1"),
			},
		},

		{
			name:       "max with variable array",
			expression: "max(numbers)",
			data: map[string]Value{
				"numbers": {Type: ValueTypeArray, Value: []any{int64(3), int64(8), int64(1), int64(5)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(8),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			if result.Type == ValueTypeFloat {
				assert.InDelta(t, tt.expected.Value.(float64), result.Value.(float64), 0.0001)
			} else {
				assert.Equal(t, tt.expected.Value, result.Value)
			}
		})
	}
}

func TestEvaluateMapOperations(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "evaluate empty map",
			expression: "{}",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{},
			},
		},
		{
			name:       "evaluate map with string value",
			expression: `{"key": "value"}`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"key": "value"},
			},
		},
		{
			name:       "evaluate map with number value",
			expression: `{"num": 42}`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"num": int64(42)},
			},
		},
		{
			name:       "evaluate map with boolean value",
			expression: `{"flag": TRUE}`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"flag": true},
			},
		},
		{
			name:       "evaluate map with variable value",
			expression: `{"var": value}`,
			data: map[string]Value{
				"value": {Type: ValueTypeString, Value: "dynamic value"},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"var": "dynamic value"},
			},
		},
		{
			name:       "evaluate map with array value",
			expression: `{"numbers": [1, 2, 3]}`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"numbers": []any{int64(1), int64(2), int64(3)}},
			},
		},
		{
			name:       "evaluate nested map",
			expression: `{"outer": {"inner": "value"}}`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"outer": map[string]any{"inner": "value"}},
			},
		},
		{
			name:       "evaluate map with variable reference",
			expression: `map`,
			data: map[string]Value{
				"map": {Type: ValueTypeMap, Value: map[string]any{"key": "value"}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"key": "value"},
			},
		},
		{
			name:       "error: map with invalid key",
			expression: `{42: "value"}`,
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "evaluate map with expression value",
			expression: `{"sum": 2 + 3}`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeMap,
				Value: map[string]any{"sum": int64(5)},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			if result.Type == ValueTypeMap {
				expectedMap, ok := tt.expected.Value.(map[string]any)
				assert.True(t, ok, "expected value should be map")

				resultMap, ok := result.Value.(map[string]any)
				assert.True(t, ok, "result value should be map")

				assert.Equal(t, len(expectedMap), len(resultMap))
				for key, expectedValue := range expectedMap {
					resultValue, exists := resultMap[key]
					assert.True(t, exists, "key %s should exist in result map", key)

					switch expected := expectedValue.(type) {
					case map[string]any:
						actual, ok := resultValue.(map[string]any)
						assert.True(t, ok, "value for key %s should be a map", key)
						assert.Equal(t, len(expected), len(actual))
					case []any:
						actual, ok := resultValue.([]any)
						assert.True(t, ok, "value for key %s should be an array", key)
						assert.Equal(t, len(expected), len(actual))
					default:
						assert.Equal(t, expected, resultValue, "value for key %s should match", key)
					}
				}
			} else {
				assert.Equal(t, tt.expected.Value, result.Value)
			}
		})
	}
}

func TestEvaluateGetFunction(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "get existing key",
			expression: `get({"name": "John", "age": 30}, "name", "unknown")`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "John",
			},
		},
		{
			name:       "get non-existing key, return default",
			expression: `get({"name": "John", "age": 30}, "city", "unknown")`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "unknown",
			},
		},
		{
			name:       "get with variable map",
			expression: `get(user, "name", "unknown")`,
			data: map[string]Value{
				"user": {Type: ValueTypeMap, Value: map[string]any{"name": "Alice", "age": int64(25)}},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "Alice",
			},
		},
		{
			name:       "get with variable key",
			expression: `get({"name": "John", "age": 30}, key, "unknown")`,
			data: map[string]Value{
				"key": {Type: ValueTypeString, Value: "age"},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(30),
			},
		},
		{
			name:       "get with variable default",
			expression: `get({"name": "John", "age": 30}, "city", default)`,
			data: map[string]Value{
				"default": {Type: ValueTypeString, Value: "N/A"},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "N/A",
			},
		},
		{
			name:       "get different types of values",
			expression: `get({"str": "text", "num": 42, "bool": TRUE}, "num", 0)`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeInteger,
				Value: int64(42),
			},
		},
		{
			name:       "get with complex default expression",
			expression: `get({"name": "John", "age": 30}, "city", IF 1 > 0 THEN "unknown" ELSE "error")`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeString,
				Value: "unknown",
			},
		},
		{
			name:       "error: get with non-map first argument",
			expression: `get("not a map", "key", "default")`,
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: get with non-string key",
			expression: `get({"name": "John"}, 42, "default")`,
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
		{
			name:       "error: get with wrong number of arguments",
			expression: `get({"name": "John"})`,
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Value, result.Value)
		})
	}
}

func TestArrayExpressions(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name:       "array with function call expression",
			expression: "[1, 2, len([3, 4, 5])]",
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(1), int64(2), int64(3)},
			},
		},
		{
			name:       "array with arithmetic expression",
			expression: "[1 + 2, 3 * 4, 10 / 2]",
			data:       nil,
			expected: &EvaluationResult{
				Type: ValueTypeArray,
				// 10 / 2 is exact decimal division, yielding decimal 5.
				Value: []any{int64(3), int64(12), mustDecimal(t, "5")},
			},
		},
		{
			name:       "array with variable expression",
			expression: `["start", middle, "end"]`,
			data: map[string]Value{
				"middle": {Type: ValueTypeString, Value: "middle"},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{"start", "middle", "end"},
			},
		},
		{
			name:       "array with conditional expression",
			expression: `[IF flag THEN "yes" ELSE "no"]`,
			data: map[string]Value{
				"flag": {Type: ValueTypeBool, Value: true},
			},
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{"yes"},
			},
		},
		{
			name:       "array with nested function expressions",
			expression: `[len("test"), sum([1, 2, 3])]`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(4), int64(6)},
			},
		},
		{
			name:       "array with mixed normal items and expressions",
			expression: `[1, "text", 2 + 3, TRUE, len("hello"), [7, 8]]`,
			data:       nil,
			expected: &EvaluationResult{
				Type:  ValueTypeArray,
				Value: []any{int64(1), "text", int64(5), true, int64(5), []any{int64(7), int64(8)}},
			},
		},
		{
			name:       "error: array with invalid expression",
			expression: "[1 +]",
			data:       nil,
			expected:   nil,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			resultArray, ok := result.Value.([]any)
			assert.True(t, ok, "result should be an array")

			expectedArray, ok := tt.expected.Value.([]any)
			assert.True(t, ok, "expected value should be an array")

			assert.Equal(t, len(expectedArray), len(resultArray), "array lengths should match")

			for i, expectedItem := range expectedArray {
				assert.Equal(t, expectedItem, resultArray[i], "array element at index %d should match", i)
			}
		})
	}
}

func mustParseDate(dateStr string) time.Time {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		panic(err)
	}
	return date
}

func TestEvaluateMultiLineExpression(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		data       map[string]Value
		expected   *EvaluationResult
		expectErr  bool
	}{
		{
			name: "simple multi-line expression with variable assignment",
			expression: `var x = 10;
                        var y = 20;
                        x + y`,
			data:      map[string]Value{},
			expected:  &EvaluationResult{Type: ValueTypeInteger, Value: int64(30)},
			expectErr: false,
		},
		{
			name: "multi-line expression with calculation in assignment",
			expression: `var base = 100;
                        var tax_rate = 0.1;
                        var tax = base * tax_rate;
                        base + tax`,
			data:      map[string]Value{},
			expected:  &EvaluationResult{Type: ValueTypeDecimal, Value: mustDecimal(t, "110")},
			expectErr: false,
		},
		{
			name: "multi-line expression with conditional logic",
			expression: `var score = 85;
                        var passing = 70;
                        var distinction = 90;
                        var result = IF score >= distinction THEN "Distinction"
                                    ELSE IF score >= passing THEN "Pass"
                                    ELSE "Fail";
                        result`,
			data:      map[string]Value{},
			expected:  &EvaluationResult{Type: ValueTypeString, Value: "Pass"},
			expectErr: false,
		},
		{
			name: "multi-line expression with array manipulation",
			expression: `var numbers = [10, 20, 30, 40, 50];
                        var threshold = 25;
                        var filtered = filter(numbers, item > threshold);
                        var sum = sum(filtered);
                        sum`,
			data:      map[string]Value{},
			expected:  &EvaluationResult{Type: ValueTypeInteger, Value: int64(120)},
			expectErr: false,
		},
		{
			name: "multi-line expression with predefined variables",
			expression: `var tax_rate = 0.15;
                        var discount = 0.05;
                        var total = price * (1 + tax_rate) * (1 - discount);
                        total`,
			data: map[string]Value{
				"price": {Type: ValueTypeDecimal, Value: mustDecimal(t, "100")},
			},
			expected:  &EvaluationResult{Type: ValueTypeDecimal, Value: mustDecimal(t, "109.25")},
			expectErr: false,
		},
		{
			name: "complex multi-line expression with multiple data types",
			expression: `var name = "Product";
                        var price = 199.99;
                        var in_stock = TRUE;
                        var shipping_date = 2023-06-15;
                        var features = ["Fast", "Reliable", "Durable"];
                        var info = {
                            "title": name + " Premium",
                            "price_with_tax": price * 1.2,
                            "available": in_stock,
                            "ships_on": shipping_date,
                            "feature_count": len(features)
                        };
                        info`,
			data: map[string]Value{},
			expected: &EvaluationResult{
				Type: ValueTypeMap,
				Value: map[string]any{
					"title":          "Product Premium",
					"price_with_tax": mustDecimal(t, "239.988"),
					"available":      true,
					"ships_on":       mustParseDate("2023-06-15"),
					"feature_count":  int64(3),
				},
			},
			expectErr: false,
		},
		{
			name: "expression with variable shadowing initial context",
			expression: `var price = 200;
                        var discount = 0.5;
                        price * (1 - discount)`,
			data: map[string]Value{
				"price":    {Type: ValueTypeFloat, Value: float64(100.0)},
				"discount": {Type: ValueTypeFloat, Value: float64(0.1)},
			},
			expected:  &EvaluationResult{Type: ValueTypeDecimal, Value: mustDecimal(t, "100")},
			expectErr: false,
		},
		{
			name: "expression with error in later statement",
			expression: `var x = 10;
                        var y = 20;
                        x + y + z`,
			data:      map[string]Value{},
			expected:  nil,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Evaluate(nil, tt.expression, tt.data)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expected.Type, result.Type)

			switch result.Type {
			case ValueTypeMap:
				expectedMap, ok := tt.expected.Value.(map[string]any)
				assert.True(t, ok, "expected value should be map")

				resultMap, ok := result.Value.(map[string]any)
				assert.True(t, ok, "result value should be map")

				assert.Equal(t, len(expectedMap), len(resultMap))

				for key, expectedValue := range expectedMap {
					resultValue, exists := resultMap[key]
					assert.True(t, exists, "key %s should exist in result map", key)

					switch expected := expectedValue.(type) {
					case float64:
						actual, ok := resultValue.(float64)
						assert.True(t, ok, "value for key %s should be float64", key)
						assert.InDelta(t, expected, actual, 0.001)
					case time.Time:
						actual, ok := resultValue.(time.Time)
						assert.True(t, ok, "value for key %s should be time.Time", key)
						assert.True(t, expected.Equal(actual))
					default:
						assert.Equal(t, expected, resultValue, "value for key %s should match", key)
					}
				}
			case ValueTypeFloat:
				expected, ok := tt.expected.Value.(float64)
				assert.True(t, ok, "expected value should be float64")

				actual, ok := result.Value.(float64)
				assert.True(t, ok, "result value should be float64")

				assert.InDelta(t, expected, actual, 0.001)
			default:
				assert.Equal(t, tt.expected.Value, result.Value)
			}
		})
	}
}
