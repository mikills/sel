package sel

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegerNode_String(t *testing.T) {
	node := &IntegerNode{Value: 123}
	expected := "123"
	require.Equal(t, expected, node.String(), "IntegerNode.String() mismatch")
}

func TestFloatNode_String(t *testing.T) {
	node := &FloatNode{Value: 123.45}
	expected := "123.450000" // 6 decimal places default
	require.Equal(t, expected, node.String(), "FloatNode.String() mismatch")
}

func TestBoolNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *BoolNode
		expected string
	}{
		{"True", &BoolNode{Value: true}, "true"},
		{"False", &BoolNode{Value: false}, "false"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.node.String(), "BoolNode.String() mismatch for case %s", tt.name)
		})
	}
}

func TestVariableNode_String(t *testing.T) {
	node := &VariableNode{Name: "user.id"}
	expected := "user.id"
	require.Equal(t, expected, node.String(), "VariableNode.String() mismatch")
}

func TestStatementListNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *StatementListNode
		expected string
	}{
		{
			"Empty",
			&StatementListNode{Statements: []ExpressionNode{}},
			"",
		},
		{
			"Single Statement",
			&StatementListNode{Statements: []ExpressionNode{
				&IntegerNode{Value: 1},
			}},
			"1",
		},
		{
			"Multiple Statements",
			&StatementListNode{Statements: []ExpressionNode{
				&VariableAssignmentNode{Name: "a", Expression: &IntegerNode{Value: 1}},
				&IntegerNode{Value: 2},
				&StringNode{Value: "hello"},
			}},
			"var a = 1; 2; \"hello\"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.node.String(), "StatementListNode.String() mismatch for case %s", tt.name)
		})
	}
}

func TestVariableAssignmentNode_String(t *testing.T) {
	node := &VariableAssignmentNode{
		Name:       "myVar",
		Expression: &StringNode{Value: "test value"},
	}
	expected := "var myVar = \"test value\""
	require.Equal(t, expected, node.String(), "VariableAssignmentNode.String() mismatch")
}

func TestStringNode_String(t *testing.T) {
	node := &StringNode{Value: "hello world"}
	expected := "\"hello world\""
	require.Equal(t, expected, node.String(), "StringNode.String() mismatch")
}

func TestBinaryOpNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *BinaryOpNode
		expected string
	}{
		{
			"Addition",
			&BinaryOpNode{Left: &IntegerNode{Value: 1}, Op: TokenPlus, Right: &IntegerNode{Value: 2}},
			"(1 + 2)",
		},
		{
			"Subtraction",
			&BinaryOpNode{Left: &FloatNode{Value: 5.5}, Op: TokenMinus, Right: &IntegerNode{Value: 1}},
			"(5.500000 - 1)",
		},
		{
			"Multiplication",
			&BinaryOpNode{Left: &IntegerNode{Value: 3}, Op: TokenMultiply, Right: &IntegerNode{Value: 4}},
			"(3 * 4)",
		},
		{
			"Division",
			&BinaryOpNode{Left: &IntegerNode{Value: 10}, Op: TokenDivide, Right: &IntegerNode{Value: 2}},
			"(10 / 2)",
		},
		{
			"Modulo",
			&BinaryOpNode{Left: &IntegerNode{Value: 10}, Op: TokenModulo, Right: &IntegerNode{Value: 3}},
			"(10 % 3)",
		},
		{
			"Equal",
			&BinaryOpNode{Left: &StringNode{Value: "a"}, Op: TokenEqual, Right: &StringNode{Value: "b"}},
			"(\"a\" == \"b\")",
		},
		{
			"Not Equal",
			&BinaryOpNode{Left: &BoolNode{Value: true}, Op: TokenNotEqual, Right: &BoolNode{Value: false}},
			"(true != false)",
		},
		{
			"Less Than",
			&BinaryOpNode{Left: &IntegerNode{Value: 1}, Op: TokenLessThan, Right: &IntegerNode{Value: 5}},
			"(1 < 5)",
		},
		{
			"Less Than Or Equal",
			&BinaryOpNode{Left: &IntegerNode{Value: 5}, Op: TokenLessThanOrEqual, Right: &IntegerNode{Value: 5}},
			"(5 <= 5)",
		},
		{
			"Greater Than",
			&BinaryOpNode{Left: &IntegerNode{Value: 6}, Op: TokenGreaterThan, Right: &IntegerNode{Value: 5}},
			"(6 > 5)",
		},
		{
			"Greater Than Or Equal",
			&BinaryOpNode{Left: &IntegerNode{Value: 5}, Op: TokenGreaterThanOrEqual, Right: &IntegerNode{Value: 5}},
			"(5 >= 5)",
		},
		{
			"Logical Or",
			&BinaryOpNode{Left: &BoolNode{Value: true}, Op: TokenOr, Right: &BoolNode{Value: false}},
			"(true OR false)", // Corrected expectation based on your getOperatorSymbol
		},
		{
			"Logical And",
			&BinaryOpNode{Left: &BoolNode{Value: true}, Op: TokenAnd, Right: &BoolNode{Value: false}},
			"(true AND false)", // Corrected expectation based on your getOperatorSymbol
		},
		{
			"Nested",
			&BinaryOpNode{
				Left:  &BinaryOpNode{Left: &IntegerNode{Value: 1}, Op: TokenPlus, Right: &IntegerNode{Value: 2}},
				Op:    TokenMultiply,
				Right: &IntegerNode{Value: 3},
			},
			"((1 + 2) * 3)",
		},
		{
			"Nil Left",
			&BinaryOpNode{Left: nil, Op: TokenPlus, Right: &IntegerNode{Value: 2}},
			"",
		},
		{
			"Nil Right",
			&BinaryOpNode{Left: &IntegerNode{Value: 1}, Op: TokenPlus, Right: nil},
			"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.node.String(), "BinaryOpNode.String() mismatch for case %s", tt.name)
		})
	}
}

func TestDateNode_String(t *testing.T) {
	rawDate := "2023-10-27T10:00:00Z"
	parsedTime, err := time.Parse(time.RFC3339, rawDate)
	require.NoError(t, err, "Failed to parse test date") // Use require for setup
	node := &DateNode{Value: parsedTime, Raw: rawDate}
	expected := rawDate
	require.Equal(t, expected, node.String(), "DateNode.String() mismatch")
}

func TestConditionalNode_String(t *testing.T) {
	node := &ConditionalNode{
		Condition:  &BoolNode{Value: true},
		ThenBranch: &IntegerNode{Value: 1},
		ElseBranch: &StringNode{Value: "no"},
	}
	expected := "(IF true THEN 1 ELSE \"no\")"
	require.Equal(t, expected, node.String(), "ConditionalNode.String() mismatch")
}

func TestArrayNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *ArrayNode
		expected string
	}{
		{
			"Empty",
			&ArrayNode{Elements: []ExpressionNode{}},
			"[]",
		},
		{
			"Single Element",
			&ArrayNode{Elements: []ExpressionNode{
				&IntegerNode{Value: 42},
			}},
			"[42]",
		},
		{
			"Multiple Elements",
			&ArrayNode{Elements: []ExpressionNode{
				&IntegerNode{Value: 1},
				&StringNode{Value: "two"},
				&BoolNode{Value: true},
				&FloatNode{Value: 3.14},
			}},
			"[1, \"two\", true, 3.140000]",
		},
		{
			"Nested Array",
			&ArrayNode{Elements: []ExpressionNode{
				&IntegerNode{Value: 1},
				&ArrayNode{Elements: []ExpressionNode{
					&IntegerNode{Value: 2},
					&IntegerNode{Value: 3},
				}},
			}},
			"[1, [2, 3]]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.node.String(), "ArrayNode.String() mismatch for case %s", tt.name)
		})
	}
}

func TestPrefixOpNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *PrefixOpNode
		expected string
	}{
		{
			"Unary Minus Integer",
			&PrefixOpNode{Op: TokenMinus, Right: &IntegerNode{Value: 5}},
			"(- 5)",
		},
		{
			"Unary Minus Float",
			&PrefixOpNode{Op: TokenMinus, Right: &FloatNode{Value: 3.5}},
			"(- 3.500000)",
		},
		{
			"Logical Not",
			&PrefixOpNode{Op: TokenNot, Right: &BoolNode{Value: true}},
			"(NOT true)",
		},
		{
			"Nested Prefix",
			&PrefixOpNode{Op: TokenNot, Right: &PrefixOpNode{Op: TokenNot, Right: &BoolNode{Value: false}}},
			"(NOT (NOT false))",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.node.String(), "PrefixOpNode.String() mismatch for case %s", tt.name)
		})
	}
}

func TestGroupNode_String(t *testing.T) {
	// GroupNode's String() should just return the inner expression's String()
	inner := &BinaryOpNode{Left: &IntegerNode{Value: 1}, Op: TokenPlus, Right: &IntegerNode{Value: 2}}
	node := &GroupNode{Expr: inner}
	expected := inner.String() // Should be "(1 + 2)"
	require.Equal(t, expected, node.String(), "GroupNode.String() mismatch")
}

func TestFunctionCallNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *FunctionCallNode
		expected string
	}{
		{
			"No Arguments",
			&FunctionCallNode{FunctionName: "now"},
			"now()",
		},
		{
			"One Argument",
			&FunctionCallNode{
				FunctionName: "len",
				Arguments: []ExpressionNode{
					&StringNode{Value: "abc"},
				},
			},
			"len(\"abc\")",
		},
		{
			"Multiple Arguments",
			&FunctionCallNode{
				FunctionName: "add",
				Arguments: []ExpressionNode{
					&IntegerNode{Value: 1},
					&IntegerNode{Value: 2},
					&IntegerNode{Value: 3},
				},
			},
			"add(1, 2, 3)",
		},
		{
			"Complex Arguments",
			&FunctionCallNode{
				FunctionName: "filter",
				Arguments: []ExpressionNode{
					&ArrayNode{Elements: []ExpressionNode{&IntegerNode{Value: 1}, &IntegerNode{Value: 2}}},
					&VariableNode{Name: "item"},
					&BinaryOpNode{
						Left:  &VariableNode{Name: "item"},
						Op:    TokenGreaterThan,
						Right: &IntegerNode{Value: 1},
					},
				},
			},
			"filter([1, 2], item, (item > 1))",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, tt.node.String(), "FunctionCallNode.String() mismatch for case %s", tt.name)
		})
	}
}

func TestMapNode_String(t *testing.T) {
	tests := []struct {
		name     string
		node     *MapNode
		expected map[string]any
	}{
		{
			"Empty",
			&MapNode{Pairs: map[string]ExpressionNode{}},
			map[string]any{},
		},
		{
			"Single Pair",
			&MapNode{Pairs: map[string]ExpressionNode{
				"key1": &StringNode{Value: "value1"},
			}},
			map[string]any{"key1": "value1"},
		},
		{
			"Multiple Pairs",
			&MapNode{Pairs: map[string]ExpressionNode{
				"name":   &StringNode{Value: "test"},
				"age":    &IntegerNode{Value: 30},
				"active": &BoolNode{Value: true},
				"scores": &ArrayNode{Elements: []ExpressionNode{
					&IntegerNode{Value: 10},
					&IntegerNode{Value: 20},
				}},
				"pi": &FloatNode{Value: 3.14},
			}},
			map[string]any{
				"name":   "test",
				"age":    int64(30),
				"active": true,
				"scores": []any{int64(10), int64(20)},
				"pi":     3.14,
			},
		},
		{
			"Nested Map",
			&MapNode{Pairs: map[string]ExpressionNode{
				"user": &MapNode{Pairs: map[string]ExpressionNode{
					"id":   &IntegerNode{Value: 123},
					"role": &StringNode{Value: "admin"},
				}},
				"enabled": &BoolNode{Value: false},
			}},
			map[string]any{
				"user": map[string]any{
					"id":   int64(123),
					"role": "admin",
				},
				"enabled": false,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotStr := tt.node.String()

			expectedJSONBytes, err := json.Marshal(tt.expected)
			require.NoError(t, err, "Failed to marshal expected value for test case")
			expectedJSONStr := string(expectedJSONBytes)

			assert.JSONEq(t, expectedJSONStr, gotStr, "MapNode.String() output does not match expected JSON structure")
		})
	}
}
