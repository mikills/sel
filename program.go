package sel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Engine struct {
	schema *Schema
	limits Limits
	specs  []FunctionSpec
}

type EngineOption func(*Engine)

func WithSchema(schema *Schema) EngineOption {
	return func(engine *Engine) {
		engine.schema = schema
	}
}

func WithLimits(limits Limits) EngineOption {
	return func(engine *Engine) {
		engine.limits = limits
	}
}

func NewEngine(options ...EngineOption) *Engine {
	engine := &Engine{}
	for _, option := range options {
		option(engine)
	}
	return engine
}

func Compile(expression string) (*Program, error) {
	return NewEngine().Compile(expression)
}

func CompileWithSchema(expression string, schema *Schema) (*Program, error) {
	return NewEngine(WithSchema(schema)).Compile(expression)
}

type Program struct {
	expression string
	parser     *Parser
	expr       ExpressionNode
	limits     Limits
	functions  map[string]functionEvaluator
	registered map[string]FunctionSpec
	metadata   ReproducibilityMetadata
}

func (e *Engine) Compile(expression string) (*Program, error) {
	if expression == "" {
		return nil, errors.New("empty expression provided")
	}
	limits := resolveLimits(e.limits)
	if err := validateExpressionLength(expression, limits); err != nil {
		return nil, err
	}
	functions, registered, err := buildFunctionSet(e.specs)
	if err != nil {
		return nil, err
	}
	parser, err := NewParser(NewLexer(expression))
	if err != nil {
		return nil, err
	}
	expr, err := parser.Parse()
	if err != nil {
		return nil, err
	}
	if err := validateProgramLimits(expr, limits); err != nil {
		return nil, err
	}
	parser.evaluationExpression = expr
	program := &Program{
		expression: expression,
		parser:     parser,
		expr:       expr,
		limits:     limits,
		functions:  functions,
		registered: registered,
		metadata:   newReproducibilityMetadata(expression, e.schema, functionSetNames(functions)),
	}
	if e.schema != nil {
		if err := ValidateProgram(program, e.schema); err != nil {
			return nil, err
		}
	}
	return program, nil
}

// Evaluate runs the compiled program against a copy of the caller's variables.
// The caller's map is never mutated. It is safe to call concurrently on a single
// *Program. It delegates to EvaluateContext with a background context.
func (p *Program) Evaluate(vars map[string]Value) (*EvaluationResult, error) {
	return p.EvaluateContext(context.Background(), vars)
}

// EvaluateContext runs the compiled program under the supplied context, which is
// polled periodically so long-running evaluations can be cancelled or time out.
// The caller's variables are copied into an isolated scope; var/fn writes never
// escape to the caller's map.
func (p *Program) EvaluateContext(ctx context.Context, vars map[string]Value) (*EvaluationResult, error) {
	if p == nil || p.expr == nil {
		return nil, errors.New("nil program")
	}
	state := newEvalState(copyEvaluationContext(vars), p.limits, ctx, p.functions)
	return p.expr.Evaluate(state)
}

func (p *Program) Expression() string {
	if p == nil {
		return ""
	}
	return p.expression
}

func (p *Program) Metadata() ReproducibilityMetadata {
	if p == nil {
		return ReproducibilityMetadata{}
	}
	return p.metadata
}

const EngineVersion = "sel-alpha"

type ReproducibilityMetadata struct {
	EngineVersion   string
	ExpressionHash  string
	SchemaID        string
	SchemaHash      string
	FunctionSetHash string
}

func newReproducibilityMetadata(expression string, schema *Schema, functionNames []string) ReproducibilityMetadata {
	return ReproducibilityMetadata{
		EngineVersion:   EngineVersion,
		ExpressionHash:  hashString(expression),
		SchemaID:        schemaID(schema),
		SchemaHash:      hashSchema(schema),
		FunctionSetHash: hashFunctionSet(functionNames),
	}
}

func hashString(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func schemaID(schema *Schema) string {
	if schema == nil {
		return ""
	}
	return schema.ID
}

func hashSchema(schema *Schema) string {
	if schema == nil {
		return ""
	}
	keys := make([]string, 0, len(schema.Fields))
	for key := range schema.Fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteString(schema.ID)
	for _, key := range keys {
		field := schema.Fields[key]
		fmt.Fprintf(
			&builder,
			"|%s:%s:%t:%s:%s:%s",
			key,
			field.Type,
			field.Nullable,
			field.Unit,
			field.Currency,
			field.Description,
		)
	}
	return hashString(builder.String())
}

func hashFunctionSet(names []string) string {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	return hashString(strings.Join(sorted, "|"))
}

func functionSetNames(functions map[string]functionEvaluator) []string {
	names := make([]string, 0, len(functions))
	for name := range functions {
		names = append(names, name)
	}
	return names
}
