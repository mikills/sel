package sel

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetNestedValue(t *testing.T) {
	data := map[string]any{
		"simple": "value",
		"empty":  map[string]any{},
		"variable": map[string]any{
			"nested": map[string]any{
				"anotherKey":  "found value",
				"nullValue":   nil,
				"numberValue": 42,
				"boolValue":   true,
				"array": []any{
					"first item",
					map[string]any{
						"name": "nested item",
					},
				},
			},
		},
		"users": []any{
			map[string]any{
				"id":     1,
				"name":   "Alice",
				"active": true,
			},
			map[string]any{
				"id":     2,
				"name":   "Bob",
				"active": false,
			},
		},
		"array": []any{},
		"deep": map[string]any{
			"a": map[string]any{
				"b": map[string]any{
					"c": map[string]any{
						"d": "very deep value",
					},
				},
			},
		},
		"simpleGlobal": GlobalValue{
			Value: "global value",
			Lock:  0, // Unlocked
		},
		"config": map[string]any{
			"settings": map[string]any{
				"maxUsers": GlobalValue{
					Value: int64(50),
					Lock:  0, // Unlocked
				},
			},
		},
		"teams": []any{
			GlobalValue{
				Value: map[string]any{
					"name":      "Engineering",
					"headcount": 15,
				},
				Lock: 0, // Unlocked
			},
			map[string]any{
				"name":      "Marketing",
				"headcount": 8,
			},
		},
		"nestedGlobal": GlobalValue{
			Value: map[string]any{
				"level1": GlobalValue{
					Value: "nested global value",
					Lock:  0,
				},
			},
			Lock: 0,
		},

		// Value test data
		"simpleValue": Value{
			Type:  ValueTypeString,
			Value: "simple value object",
		},
		"valueWithMap": Value{
			Type: ValueTypeMap,
			Value: map[string]any{
				"key1": "value1",
				"key2": 42,
			},
		},
		"nestedValues": map[string]any{
			"level1": Value{
				Type: ValueTypeMap,
				Value: map[string]any{
					"level2": Value{
						Type:  ValueTypeString,
						Value: "nested value object",
					},
				},
			},
		},
		"valueArray": []any{
			Value{Type: ValueTypeString, Value: "first"},
			Value{Type: ValueTypeInteger, Value: int64(2)},
			Value{Type: ValueTypeBool, Value: true},
		},
		"mapOfValues": map[string]Value{
			"string":  {Type: ValueTypeString, Value: "string value"},
			"number":  {Type: ValueTypeInteger, Value: int64(123)},
			"boolean": {Type: ValueTypeBool, Value: false},
		},

		// Mixed Value and GlobalValue
		"globalWithValue": GlobalValue{
			Value: Value{
				Type:  ValueTypeString,
				Value: "value inside global",
			},
			Lock: 0,
		},
		"valueWithGlobal": Value{
			Type: ValueTypeMap,
			Value: map[string]any{
				"globalInside": GlobalValue{
					Value: "global inside value",
					Lock:  0,
				},
			},
		},
		"complexNesting": map[string]any{
			"level1": GlobalValue{
				Value: map[string]any{
					"level2": Value{
						Type: ValueTypeMap,
						Value: map[string]any{
							"level3": GlobalValue{
								Value: "deeply nested value",
								Lock:  0,
							},
						},
					},
				},
				Lock: 0,
			},
		},
	}

	successTests := []struct {
		name     string
		path     string
		expected any
	}{
		{name: "simple key", path: "simple", expected: "value"},
		{name: "nested key", path: "variable.nested.anotherKey", expected: "found value"},
		{name: "array access", path: "variable.nested.array.0", expected: "first item"},
		{name: "nested array object", path: "variable.nested.array.1.name", expected: "nested item"},
		{name: "root array access", path: "users.1.name", expected: "Bob"},
		{name: "number value", path: "variable.nested.numberValue", expected: 42},
		{name: "boolean value", path: "variable.nested.boolValue", expected: true},
		{name: "nil value", path: "variable.nested.nullValue", expected: nil},
		{name: "empty map", path: "empty", expected: map[string]any{}},
		{name: "empty array", path: "array", expected: []any{}},
		{name: "very deep path", path: "deep.a.b.c.d", expected: "very deep value"},

		// GlobalValue test cases
		{name: "simple global value", path: "simpleGlobal", expected: "global value"},
		{name: "global value in map", path: "config.settings.maxUsers", expected: int64(50)},
		{name: "global value in array", path: "teams.0.name", expected: "Engineering"},
		{name: "global value in array with headcount", path: "teams.0.headcount", expected: 15},
		{name: "nested global value", path: "nestedGlobal.level1", expected: "nested global value"},

		// Value test cases
		{name: "simple value object", path: "simpleValue", expected: "simple value object"},
		{name: "value with map", path: "valueWithMap.key1", expected: "value1"},
		{name: "value with map number", path: "valueWithMap.key2", expected: 42},
		{name: "nested value objects", path: "nestedValues.level1.level2", expected: "nested value object"},
		{name: "value in array", path: "valueArray.0", expected: "first"},
		{name: "value number in array", path: "valueArray.1", expected: int64(2)},
		{name: "value boolean in array", path: "valueArray.2", expected: true},
		{name: "value in map of values", path: "mapOfValues.string", expected: "string value"},
		{name: "number in map of values", path: "mapOfValues.number", expected: int64(123)},
		{name: "boolean in map of values", path: "mapOfValues.boolean", expected: false},

		// Mixed GlobalValue and Value test cases
		{name: "global with value inside", path: "globalWithValue", expected: "value inside global"},
		{name: "value with global inside", path: "valueWithGlobal.globalInside", expected: "global inside value"},
		{
			name:     "complex multilevel nesting",
			path:     "complexNesting.level1.level2.level3",
			expected: "deeply nested value",
		},
	}

	for _, tc := range successTests {
		t.Run(tc.name, func(t *testing.T) {
			value, err := GetNestedValue(data, tc.path)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected, value)
		})
	}

	errorTests := []struct {
		name        string
		path        string
		errorSubstr string
	}{
		{name: "empty path", path: "", errorSubstr: "empty path"},
		{name: "nonexistent root key", path: "nonexistent", errorSubstr: "not found"},
		{name: "nonexistent nested key", path: "variable.nested.nonexistent", errorSubstr: "not found"},
		{name: "array index out of bounds", path: "users.5", errorSubstr: "out of bounds"},
		{name: "negative array index", path: "users.-1", errorSubstr: "out of bounds"},
		{name: "type error - map access on simple value", path: "simple.something", errorSubstr: "cannot access key"},
		{name: "type error - array access on simple value", path: "simple.0", errorSubstr: "cannot"},
		{name: "type error - string key on array", path: "users.name", errorSubstr: "cannot"},
		{name: "empty key segment", path: "variable..nested", errorSubstr: "empty key segment"},

		// GlobalValue error cases
		{name: "nonexistent key in global value", path: "simpleGlobal.nonexistent", errorSubstr: "cannot access key"},
		{name: "nonexistent nested key in global value", path: "nestedGlobal.nonexistent", errorSubstr: "not found"},

		// Value error cases
		{name: "nonexistent key in value object", path: "simpleValue.nonexistent", errorSubstr: "cannot access key"},
		{name: "nonexistent key in value with map", path: "valueWithMap.nonexistent", errorSubstr: "not found"},
		{name: "array index out of bounds in value array", path: "valueArray.10", errorSubstr: "out of bounds"},
		{name: "nonexistent key in map of values", path: "mapOfValues.nonexistent", errorSubstr: "not found"},
	}

	for _, tc := range errorTests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := GetNestedValue(data, tc.path)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.errorSubstr)
		})
	}

	t.Run("nil value input", func(t *testing.T) {
		_, err := GetNestedValue(nil, "any.path")
		assert.Error(t, err)
	})
}
