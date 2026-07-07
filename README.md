# SEL — Scenario Expression Language

SEL (Scenario Expression Language) is a deterministic expression language for calculations, decisions, and structured outputs over known data. It is designed for people and systems that need auditable formulas for finance, credit, risk, policy checks, pricing, eligibility, workflow decisions, and similar rule-heavy scenarios.

SEL expressions can be simple:

```sel
income.monthly * percent("28")
```

Or they can produce structured decision payloads:

```sel
var ratio: decimal = dti(monthlyDebt, monthlyIncome);
decision(
  IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE",
  [reason(ratio > percent("43"), "HIGH_DTI", "Debt-to-income is above policy")],
  {"dti": ratio}
)
```

## Release Status

This package is ready for a first public alpha / developer-preview release.

- The deterministic execution model, schema validation direction, structured outputs, decimal/money behavior, and tracing APIs are intended to be stable foundations.
- Public APIs and syntax may still evolve before `v1` based on real-world usage.
- Treat this as a calculation and decision expression layer, not as a complete policy-management platform.

## What SEL Is For

Good fits:

- Financial calculations that need exact decimals and explicit money values.
- Credit/risk decision formulas over known applicant or account data.
- Pricing, eligibility, scoring, and routing formulas.
- Structured outputs containing decisions, reasons, metrics, and actions.
- Auditable generated or user-written formulas validated against a schema.

Poor fits:

- General-purpose application programming.
- Long-running workflows or side-effectful automation.
- Arbitrary scripting against unknown data.
- Currency conversion or market-data logic without explicit host-provided inputs.
- Production financial policy without independent business/legal/model validation.

## Getting Started

### Basic Arithmetic

```go
result, err := sel.Evaluate(nil, `2 + 3 * 4`, nil)
// result.Type == sel.ValueTypeInteger
// result.Value == int64(14)
_ = err
```

### Variables and Paths

Variables are referenced directly by name or path:

```sel
income.monthly
credit.score
orders.0.total
```

Host data is passed as a `map[string]sel.Value`:

```go
context := map[string]sel.Value{
    "income": {Type: sel.ValueTypeMap, Value: map[string]any{"monthly": int64(10000)}},
}
```

### Typed Intermediate Values

Use `var` to bind intermediate values. Type annotations are optional but useful for readability and validation:

```sel
var score: integer = credit.score;
var principal: money = money("25000", "USD");
var ratio: decimal = dti(monthlyDebt, monthlyIncome);
```

Supported annotation types:

```txt
integer, float, string, bool, array, date, function, map, decimal, money
```

### Finance Functions (Plugin Package)

The core `sel` package knows only the language builtins — arithmetic, decimal/money,
collections, and dates (see [Standard Library](#standard-library)). The finance,
credit, probability, policy, and date-convention functions (`pmt`, `dti`, `npv`,
`percent`, `riskGrade`, `decision`, ...) live in a separate plugin package,
`github.com/mikills/sel/finance`, and must be registered on the engine.

Build the engine with `finance.NewEngine(...)`, which pre-registers the whole
finance library:

```go
import (
    "github.com/mikills/sel"
    "github.com/mikills/sel/finance"
)

schema := &sel.Schema{Fields: map[string]sel.SchemaField{
    "monthlyDebt":   {Type: sel.ValueTypeDecimal},
    "monthlyIncome": {Type: sel.ValueTypeDecimal},
}}

program, err := finance.NewEngine(sel.WithSchema(schema)).Compile(`
    var ratio: decimal = dti(monthlyDebt, monthlyIncome);
    decision(IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE", [], {"dti": ratio})
`)
// program.Evaluate(vars) ...
_ = program
_ = err
```

Equivalently, register the specs yourself on a plain engine:

```go
engine := sel.NewEngine(sel.WithSchema(schema), sel.WithFunctionSpecs(finance.Functions()...))
```

There is no import-side-effect registration; callers opt in. Plain
`sel.NewEngine(...)`, `sel.Compile(...)`, and `sel.Evaluate(...)` know only the
core functions, so calling e.g. `dti(...)` through them is an "unknown function"
error. To register your own plugin functions, see `sel.FunctionSpec` /
`sel.WithFunctionSpecs` in `SPEC.md`.

### Schema Validation

Schemas let you compile expressions against known inputs before evaluation:

```go
schema := &sel.Schema{Fields: map[string]sel.SchemaField{
    "credit.score":  {Type: sel.ValueTypeInteger},
    "monthlyDebt":   {Type: sel.ValueTypeDecimal},
    "monthlyIncome": {Type: sel.ValueTypeDecimal},
}}

// dti/decision/percent are finance functions, so build via finance.NewEngine.
program, err := finance.NewEngine(sel.WithSchema(schema)).Compile(`
    var ratio: decimal = dti(monthlyDebt, monthlyIncome);
    decision(IF credit.score >= 700 AND ratio <= percent("43") THEN "APPROVE" ELSE "REVIEW")
`)
_ = program
_ = err
```

Validation catches unknown paths, unknown functions, invalid arity, local-scope
misuse, and obvious type mismatches. Registered plugin/finance functions are
validated for arity and return type, but not per-argument type (unlike core
builtins).

### Credit Decision

This example uses finance functions (`pmt`, `dti`, `expectedLoss`, `percent`,
`decision`, `reason`), so compile it with an engine built via
`finance.NewEngine(...)` (see [Finance Functions](#finance-functions-plugin-package)):

```sel
var payment: decimal = pmt(percent("8.25") / 12, 60, loanAmount);
var ratio: decimal = dti(existingDebt + payment, monthlyIncome);
var loss: decimal = expectedLoss(pd, lgd, loanAmount);

decision(
  IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE",
  [reason(ratio > percent("43"), "HIGH_DTI", "Debt-to-income is above policy")],
  {"payment": payment, "dti": ratio, "expectedLoss": loss}
)
```

### Money Calculation

```sel
var subtotal: money = money("100.00", "USD");
var taxRate: decimal = decimal("0.0825");
round(subtotal * (decimal("1") + taxRate), 2)
```

Money arithmetic preserves currency and rejects silent currency mixing:

```sel
money("1", "USD") + money("1", "EUR") // CURRENCY_MISMATCH
```

### User-Defined Functions

User functions can wrap finance functions; compile the program with an engine
built via `finance.NewEngine(...)` when the body calls `pmt`, `percent`, etc.

```sel
fn monthlyPayment(rate, periods, principal) {
  round(pmt(rate / 12, periods, principal), 2)
};

var payment: decimal = monthlyPayment(percent("8.25"), 60, loanAmount);
payment
```

Rules:

- Function bodies are single SEL expressions inside braces.
- Function definitions are statements.
- Built-ins cannot be redefined.
- Functions capture context available at definition time.

### Trace and Replay Metadata

```go
program, err := sel.NewEngine(sel.WithSchema(schema)).Compile(expression)
if err != nil {
    return err
}

result, trace, err := program.EvaluateWithTrace(context)
if err != nil {
    return err
}

metadata := program.Metadata()
_ = metadata.ExpressionHash
_ = metadata.SchemaID
_ = metadata.SchemaHash
_ = metadata.FunctionSetHash
_ = metadata.EngineVersion
_ = trace.Steps
_ = result
```

Trace steps include variable reads, function calls, intermediate expression values, and branch choices. Metadata can be stored with outputs for replay/audit workflows.

## Language Overview

### Primitive Values

| Type | Examples |
| --- | --- |
| Integer | `42`, `-10` |
| Decimal | `3.14`, `decimal("1.005")`, `percent("8.25")` |
| Float | host context data only |
| String | `"hello"` |
| Boolean | `TRUE`, `FALSE` |
| Date | `date("2026-01-15")` |
| Money | `money("100.00", "USD")` |
| Array | `[1, 2, 3]` |
| Map | `{"score": credit.score}` |

### Operators

- Arithmetic: `+`, `-`, `*`, `/`, `%`
- Comparison: `==`, `!=`, `<`, `<=`, `>`, `>=`
- Logical: `AND`, `OR`, `NOT`
- Conditional: `IF condition THEN a ELSE b`

Numeric semantics are exact and checked: integer `+`, `-`, `*` overflow-check
(error, never wrap); `int / int` returns an **exact decimal** (`7 / 2` is `3.5`)
— use `intDiv(a, b)` for truncating integer division; `%` is integer-only. Float
`==` uses exact IEEE-754 equality (no tolerance), so prefer `decimal` for exact
equality of computed values. NaN/Inf never escape as values. See `SPEC.md`.

### Collection Functions

Collection expressions use scoped locals such as `item`, `index`, and `acc`:

```sel
count(tradelines, utilization(item.balance, item.limit) > percent("80"))
reduce([1, 2, 3], 0, acc + item)
```

## Standard Library

### Core (always available in `sel`)

- Arithmetic: `intDiv` (truncating integer division; `/` on integers is exact decimal)
- Decimal and money: `decimal`, `money`, `amount`, `currency`, `round`, `bankersRound`, `floor`, `ceil`, `roundUp`, `roundDown`
- Collections: `filter`, `map`, `reduce`, `count`, `any`, `all`, `weightedSum`, `dot`, `len`, `sum`, `sort`, `min`, `max`, `avg`, `get`
- Dates: `date`, `dateDiff`, `year`, `month`, `day`

### Finance plugin (`github.com/mikills/sel/finance`)

Register these via `finance.NewEngine(...)` or `sel.WithFunctionSpecs(finance.Functions()...)`
(see [Finance Functions](#finance-functions-plugin-package)):

- Rates: `percent`, `bps`, `rate`
- Finance/loans: `pmt`, `remainingBalance`, `interestPayment`, `principalPayment`, `amortizationSchedule`, `apr`, `npv`, `irr`, `effectiveAnnualRate`
- Credit/risk: `dti`, `ltv`, `utilization`, `expectedLoss`, `riskGrade`
- Probability/statistics: `sigmoid`, `logit`, `odds`, `probabilityFromOdds`, `bayesUpdate`, `betaMean`, `betaPosteriorAlpha`, `betaPosteriorBeta`, `betaBinomialPredictive`, `normalCDF`, `zScore`, `pow`, `log`, `exp`
- Date conventions: `monthsBetween`, `addMonths`, `dayCount`
- Policy helpers: `decision`, `reason`, `failIf`, `grade`

See `FUNCTIONS.md` for the full function reference.

## Safety and Determinism

SEL is deterministic for the same expression, schema, context, limits, and function set. It has no network, filesystem, random, or wall-clock operations.

Available safeguards:

- Schema-aware compilation.
- Structured diagnostics.
- Resource limits (see `DefaultLimits()`), enforced by default on every entry point:
  - `MaxExpressionLength` — max expression length
  - `MaxDepth` — max AST depth
  - `MaxCollectionItems` — max literal collection size and iteration count
  - `MaxEvaluationSteps` — max runtime evaluation steps (metered per node, per iteration, and per user-function call; authoritative)
  - `MaxCallDepth` — max nested user-function call depth
  - `MaxTraceSteps` — max trace steps
  - A **zero** limit field means "use the default"; a **negative** field means "explicitly unlimited". Resolution happens once, at compile time.
- Cooperative cancellation and timeouts via `Program.EvaluateContext(ctx, vars)`.
- Caller inputs are never mutated; a compiled `*Program` is safe for concurrent evaluation.
- Exact decimal arithmetic using rational values.
- Explicit money currency checks.

## Known Limitations

- SEL is not a general-purpose programming language.
- There are no loops except collection functions such as `map`, `filter`, `reduce`, `count`, `any`, and `all`.
- Static validation is intentionally conservative and does not attempt to be a complete type system.
- Currency conversion is not built in; provide converted values explicitly from the host application.
- Finance and credit formulas must be validated against applicable business, legal, regulatory, and model-risk policies before production use.
- First public releases may make small API or syntax changes before `v1`.

## Release Checklist

Before tagging a public release:

```bash
gofmt -w *.go eval/*.go sim/*.go
go test ./...
diago -target ./... -race -coverage -deps -u1000 -modernize -output /tmp/sel-diago.txt -summary-limit 100
rm -rf .diago sel.test
```

Then:

- Update `CHANGELOG.md`.
- Tag the release, e.g. `v0.1.0`.
- Confirm README, `SPEC.md`, `FUNCTIONS.md`, and `EXAMPLES.md` match the release behavior.
- Confirm Go package examples compile.
