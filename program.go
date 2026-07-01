package sel

import (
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
	metadata   ReproducibilityMetadata
}

func (e *Engine) Compile(expression string) (*Program, error) {
	if expression == "" {
		return nil, errors.New("empty expression provided")
	}
	if err := validateExpressionLength(expression, e.limits); err != nil {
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
	if err := validateProgramLimits(expr, e.limits); err != nil {
		return nil, err
	}
	parser.evaluationExpression = expr
	program := &Program{
		expression: expression,
		parser:     parser,
		expr:       expr,
		limits:     e.limits,
		metadata:   newReproducibilityMetadata(expression, e.schema),
	}
	if e.schema != nil {
		if err := ValidateProgram(program, e.schema); err != nil {
			return nil, err
		}
	}
	return program, nil
}

func (p *Program) Evaluate(context map[string]Value) (*EvaluationResult, error) {
	if p == nil || p.expr == nil {
		return nil, errors.New("nil program")
	}
	return evaluateExpressionNodeWithLimits(p.expr, context, p.limits)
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

func newReproducibilityMetadata(expression string, schema *Schema) ReproducibilityMetadata {
	return ReproducibilityMetadata{
		EngineVersion:   EngineVersion,
		ExpressionHash:  hashString(expression),
		SchemaID:        schemaID(schema),
		SchemaHash:      hashSchema(schema),
		FunctionSetHash: hashFunctionSet(),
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
		fmt.Fprintf(&builder, "|%s:%s:%t:%s:%s:%s", key, field.Type, field.Nullable, field.Unit, field.Currency, field.Description)
	}
	return hashString(builder.String())
}

func hashFunctionSet() string {
	keys := make([]string, 0, len(functionEvaluators))
	for key := range functionEvaluators {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return hashString(strings.Join(keys, "|"))
}
