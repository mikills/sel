package sel

import "fmt"

// Limits bounds the resources a single program may consume. A zero-value field
// means "use the DefaultLimits value"; a negative field means "explicitly
// unlimited". Resolution happens once, at Compile time, via resolveLimits.
type Limits struct {
	MaxExpressionLength int
	MaxDepth            int
	MaxCollectionItems  int
	MaxEvaluationSteps  int
	MaxCallDepth        int
	MaxTraceSteps       int
	MaxDecimalBits      int
}

// DefaultLimits returns the sane defaults applied when a limit field is left at
// its zero value. They are intentionally generous enough for realistic finance
// expressions while still bounding pathological or adversarial input.
func DefaultLimits() Limits {
	return Limits{
		MaxExpressionLength: 32_768,
		MaxDepth:            128,
		MaxCollectionItems:  10_000,
		MaxEvaluationSteps:  1_000_000,
		MaxCallDepth:        64,
		MaxTraceSteps:       10_000,
		MaxDecimalBits:      4096,
	}
}

// resolveLimits applies the zero-means-default / negative-means-unlimited
// contract, producing a concrete Limits where 0 always means "unlimited" for
// the runtime checks.
func resolveLimits(limits Limits) Limits {
	defaults := DefaultLimits()
	return Limits{
		MaxExpressionLength: resolveLimit(limits.MaxExpressionLength, defaults.MaxExpressionLength),
		MaxDepth:            resolveLimit(limits.MaxDepth, defaults.MaxDepth),
		MaxCollectionItems:  resolveLimit(limits.MaxCollectionItems, defaults.MaxCollectionItems),
		MaxEvaluationSteps:  resolveLimit(limits.MaxEvaluationSteps, defaults.MaxEvaluationSteps),
		MaxCallDepth:        resolveLimit(limits.MaxCallDepth, defaults.MaxCallDepth),
		MaxTraceSteps:       resolveLimit(limits.MaxTraceSteps, defaults.MaxTraceSteps),
		MaxDecimalBits:      resolveLimit(limits.MaxDecimalBits, defaults.MaxDecimalBits),
	}
}

func resolveLimit(value, fallback int) int {
	switch {
	case value == 0:
		return fallback
	case value < 0:
		return 0
	default:
		return value
	}
}

type LimitError struct {
	Code    string
	Message string
	Limit   int
	Actual  int
}

func (e LimitError) Error() string {
	return fmt.Sprintf("%s: %s (limit=%d actual=%d)", e.Code, e.Message, e.Limit, e.Actual)
}

func validateExpressionLength(expression string, limits Limits) error {
	if limits.MaxExpressionLength <= 0 || len(expression) <= limits.MaxExpressionLength {
		return nil
	}
	return limitExceeded("expression length exceeded", limits.MaxExpressionLength, len(expression))
}

func validateProgramLimits(expr ExpressionNode, limits Limits) error {
	stats := expressionStats(expr)
	if limits.MaxDepth > 0 && stats.depth > limits.MaxDepth {
		return limitExceeded("expression depth exceeded", limits.MaxDepth, stats.depth)
	}
	if limits.MaxCollectionItems > 0 && stats.maxCollectionItems > limits.MaxCollectionItems {
		return limitExceeded("collection literal size exceeded", limits.MaxCollectionItems, stats.maxCollectionItems)
	}
	if limits.MaxEvaluationSteps > 0 && stats.nodes > limits.MaxEvaluationSteps {
		return limitExceeded("estimated evaluation steps exceeded", limits.MaxEvaluationSteps, stats.nodes)
	}
	return nil
}

func limitExceeded(message string, limit, actual int) error {
	return LimitError{Code: CodeLimitExceeded, Message: message, Limit: limit, Actual: actual}
}

type astStats struct {
	nodes              int
	depth              int
	maxCollectionItems int
}

func expressionStats(expr ExpressionNode) astStats {
	return expressionStatsAt(expr, 1)
}

func expressionStatsAt(expr ExpressionNode, depth int) astStats {
	stats := astStats{nodes: 1, depth: depth}
	if mergeDeclarationStats(&stats, expr, depth) {
		return stats
	}
	if mergeOperatorStats(&stats, expr, depth) {
		return stats
	}
	mergeValueStats(&stats, expr, depth)
	return stats
}

func mergeDeclarationStats(stats *astStats, expr ExpressionNode, depth int) bool {
	switch node := expr.(type) {
	case *StatementListNode:
		stats.mergeAll(node.Statements, depth)
	case *VariableAssignmentNode:
		stats.merge(expressionStatsAt(node.Expression, depth+1))
	case *FunctionDefinitionNode:
		stats.merge(expressionStatsAt(node.Body, depth+1))
	default:
		return false
	}
	return true
}

func mergeOperatorStats(stats *astStats, expr ExpressionNode, depth int) bool {
	switch node := expr.(type) {
	case *BinaryOpNode:
		stats.merge(expressionStatsAt(node.Left, depth+1))
		stats.merge(expressionStatsAt(node.Right, depth+1))
	case *PrefixOpNode:
		stats.merge(expressionStatsAt(node.Right, depth+1))
	case *ConditionalNode:
		stats.merge(expressionStatsAt(node.Condition, depth+1))
		stats.merge(expressionStatsAt(node.ThenBranch, depth+1))
		stats.merge(expressionStatsAt(node.ElseBranch, depth+1))
	default:
		return false
	}
	return true
}

func mergeValueStats(stats *astStats, expr ExpressionNode, depth int) {
	switch node := expr.(type) {
	case *ArrayNode:
		stats.observeCollection(len(node.Elements))
		stats.mergeAll(node.Elements, depth)
	case *MapNode:
		stats.observeCollection(len(node.Pairs))
		stats.mergeMap(node, depth)
	case *FunctionCallNode:
		stats.mergeAll(node.Arguments, depth)
	case *GroupNode:
		stats.merge(expressionStatsAt(node.Expr, depth+1))
	}
}

func (s *astStats) mergeAll(nodes []ExpressionNode, depth int) {
	for _, node := range nodes {
		s.merge(expressionStatsAt(node, depth+1))
	}
}

func (s *astStats) mergeMap(node *MapNode, depth int) {
	for _, value := range node.Pairs {
		s.merge(expressionStatsAt(value, depth+1))
	}
}

func (s *astStats) merge(other astStats) {
	s.nodes += other.nodes
	if other.depth > s.depth {
		s.depth = other.depth
	}
	if other.maxCollectionItems > s.maxCollectionItems {
		s.maxCollectionItems = other.maxCollectionItems
	}
}

func (s *astStats) observeCollection(count int) {
	if count > s.maxCollectionItems {
		s.maxCollectionItems = count
	}
}
