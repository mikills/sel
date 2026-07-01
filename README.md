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

### Schema Validation

Schemas let you compile expressions against known inputs before evaluation:

```go
schema := &sel.Schema{Fields: map[string]sel.SchemaField{
    "credit.score":  {Type: sel.ValueTypeInteger},
    "monthlyDebt":   {Type: sel.ValueTypeDecimal},
    "monthlyIncome": {Type: sel.ValueTypeDecimal},
}}

program, err := sel.CompileWithSchema(`
    var ratio: decimal = dti(monthlyDebt, monthlyIncome);
    decision(IF credit.score >= 700 AND ratio <= percent("43") THEN "APPROVE" ELSE "REVIEW")
`, schema)
_ = program
_ = err
```

Validation catches unknown paths, unknown functions, invalid arity, local-scope misuse, and obvious type mismatches.

### Credit Decision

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
var taxRate: decimal = percent("8.25");
round(subtotal * (decimal("1") + taxRate), 2)
```

Money arithmetic preserves currency and rejects silent currency mixing:

```sel
money("1", "USD") + money("1", "EUR") // CURRENCY_MISMATCH
```

### User-Defined Functions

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
| Float | `3.14` |
| String | `"hello"` |
| Boolean | `TRUE`, `FALSE` |
| Date | `date("2026-01-15")` |
| Decimal | `decimal("1.005")`, `percent("8.25")` |
| Money | `money("100.00", "USD")` |
| Array | `[1, 2, 3]` |
| Map | `{"score": credit.score}` |

### Operators

- Arithmetic: `+`, `-`, `*`, `/`, `%`
- Comparison: `==`, `!=`, `<`, `<=`, `>`, `>=`
- Logical: `AND`, `OR`, `NOT`
- Conditional: `IF condition THEN a ELSE b`

### Collection Functions

Collection expressions use scoped locals such as `item`, `index`, and `acc`:

```sel
count(tradelines, utilization(item.balance, item.limit) > percent("80"))
reduce([1, 2, 3], 0, acc + item)
```

## Standard Library

SEL includes built-ins for:

- Decimal and money: `decimal`, `money`, `amount`, `currency`, `round`, `bankersRound`, `floor`, `ceil`, `roundUp`, `roundDown`
- Finance/loans: `pmt`, `remainingBalance`, `interestPayment`, `principalPayment`, `amortizationSchedule`, `apr`, `npv`, `irr`, `effectiveAnnualRate`
- Credit/risk: `dti`, `ltv`, `utilization`, `expectedLoss`, `riskGrade`
- Probability/statistics: `sigmoid`, `logit`, `odds`, `bayesUpdate`, `normalCDF`, `zScore`, `pow`, `log`, `exp`
- Collections: `filter`, `map`, `reduce`, `count`, `any`, `all`, `weightedSum`, `dot`, `len`, `sum`, `sort`, `min`, `max`, `avg`
- Dates: `date`, `dateDiff`, `year`, `month`, `day`, `monthsBetween`, `addMonths`, `dayCount`
- Policy helpers: `decision`, `reason`, `failIf`, `grade`

See `FUNCTIONS.md` for the full function reference.

## Safety and Determinism

SEL is deterministic for the same expression, schema, context, limits, and function set. It has no network, filesystem, random, or wall-clock operations.

Available safeguards:

- Schema-aware compilation.
- Structured diagnostics.
- Resource limits:
  - max expression length
  - max AST depth
  - max literal collection size
  - max collection iteration count
  - max estimated evaluation steps
  - max trace steps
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
