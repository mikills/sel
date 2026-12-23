# SEL Specification

SEL (Scenario Expression Language) is a deterministic expression language for calculations, decisions, and structured action/explanation payloads over a known dataset schema.

## Goals

- Deterministic evaluation.
- Readable syntax for people and systems.
- Schema-aware validation before execution.
- Exact decimal and money semantics for finance.
- Structured outputs as ordinary SEL values.
- No host-language escape hatches or external I/O.

## Syntax Overview

```sel
var monthlyIncome = income.annual / 12;

fn monthlyPayment(rate, periods, principal) {
  round(pmt(rate / 12, periods, principal), 2)
};

var payment = monthlyPayment(percent("8.25"), 60, loan.amount);
var ratio = dti(existingDebt + payment, monthlyIncome);

decision(
  IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE",
  [
    IF ratio > percent("43")
    THEN {"code": "HIGH_DTI", "value": ratio}
    ELSE {"code": "DTI_OK", "value": ratio}
  ],
  {"dti": ratio, "payment": payment}
)
```

Statements are separated by semicolons. The result of a multi-statement expression is the result of the last statement.

## Values and Types

SEL supports:

| Type | Examples |
|---|---|
| integer | `42`, `-10` |
| decimal | `3.14`, `decimal("1.005")`, `percent("8.25")` |
| float | host context data only (e.g. an injected `float64`) |
| money | `money("10.00", "USD")` |
| string | `"approved"` |
| bool | `TRUE`, `FALSE` |
| date | `2024-01-15`, `date("2024-01-15")` |
| array | `[1, 2, score]` |
| map | `{"decision": "APPROVE", "score": score}` |
| function | `fn name(args) { expression }` |

Each array element and map value must be a single expression. Declarations (`var` and `fn`) are statements and cannot appear there.

## Variables and Paths

Variables are referenced directly by path:

```sel
income.monthly
credit.score
orders.0.total
```

Numeric path segments index arrays from zero. Write `amounts.0` for the first element. Brackets delimit array literals, so `amounts[0]` is a syntax error.

A map or array declared without child fields permits dynamic paths, with numeric indices for arrays. When children are declared, validation checks those paths.

Schema validation checks paths, arithmetic operands and built-in argument types before execution. Unknown types are checked at runtime. Arithmetic and length checks are deferred in branches that may be skipped. Local variables and function parameters shadow schema paths by root name. Collection expressions bind `item` and zero-based `index`, and `reduce` also binds `acc`. These bindings shadow outer names and their dotted paths for the duration of the expression.

## Variables

Use `var` to bind intermediate values:

```sel
var monthlyIncome = income.annual / 12;
var ratio = dti(monthlyDebt, monthlyIncome);
ratio
```

When `income.annual` is an integer, `income.annual / 12` yields an **exact
decimal** — a feature, not a rounding surprise: no remainder is silently
truncated. Use `intDiv(income.annual, 12)` if you specifically want truncating
integer division.

Variables may include an explicit type annotation:

```sel
var score: integer = credit.score;
var principal: money = money("25000", "USD");
var ratio: decimal = dti(monthlyDebt, monthlyIncome);
```

Supported annotation types are `integer`, `float`, `string`, `bool`, `array`, `date`, `function`, `map`, `decimal`, and `money`. An annotation is checked during schema validation when the expression type is knowable and is enforced during both normal and traced evaluation. A `decimal` annotation turns an integer into an exact decimal, and a `date` annotation turns an ISO date string into a date. A decimal-point literal is a `decimal`, so `var r: decimal = 1.5` is valid while `var r: float = 1.5` is a `TYPE_MISMATCH`; a `float` annotation matches only host-provided float values.

Assignments mutate only the current evaluation context.

## User-Defined Functions

Use `fn` to define deterministic helper functions:

```sel
fn riskBucket(score) {
  IF score >= 720 THEN "prime" ELSE "subprime"
};

riskBucket(credit.score)
```

Rules:

- Function body is a single SEL expression inside braces.
- Function definitions are statements.
- Functions can call built-ins and previously-defined user functions.
- Built-in functions cannot be redefined.
- Arguments are evaluated at call time.
- The function captures the context available at definition time.

## Operators and Precedence

From lowest to highest:

1. `IF ... THEN ... ELSE ...`
2. `OR`
3. `AND`
4. comparisons: `==`, `!=`, `<`, `<=`, `>`, `>=`
5. addition/subtraction: `+`, `-`
6. multiplication/division/modulo: `*`, `/`, `%`
7. prefix: `-`, `NOT`
8. grouping: `(expr)`

Logical `AND`/`OR` short-circuit.

## Numeric Semantics

SEL's numeric behaviour is deterministic and favours exactness:

- **Decimal-first literals.** A numeric literal written with a decimal point
  (`1.5`, `3.14`, `0.1`) is an **exact decimal**, built from its source text, not
  a binary float. Integer literals (`42`) stay integers. Floats enter SEL only
  through host context data (an injected `float64`) or float-returning host
  builtins. Because literals are exact, `0.1 + 0.2 == 0.3` is `TRUE`.
- **Mixed decimal arithmetic.** Arithmetic and ordering with a decimal
  preserve the exact binary value of a finite host float as a rational. A host
  float `1.5` is exactly `3/2`, while a host float `0.1` is slightly greater
  than the decimal literal `0.1`. Money operations still reject float operands.
  Numeric reductions and sorting use the same conversion for mixed decimal
  arrays. `dot` and `weightedSum` require explicit conversion of floats.
- **Exact averages.** Integer arrays yield an integer for a whole average and
  an exact decimal otherwise. Unary minus preserves decimal precision. For example, `avg([1, 2]) * 1.5` is decimal `2.25`.
- **Checked integer arithmetic.** `+`, `-`, `*`, and unary `-` on integers detect
  `int64` overflow and return a `NUMERIC_OVERFLOW` error instead of silently
  wrapping. `MinInt64 * -1` and negating `MinInt64` are overflow.
- **Exact division.** `int / int` produces an **exact decimal**, not a truncated
  integer: `7 / 2` is `3.5` and `6 / 3` is decimal `2`. The result is always a
  decimal for consistency, even when integral. This means `1 / 3 * 3` is exactly
  `1` (no floating-point drift). Division by zero is an error.
- **Truncating integer division.** Use `intDiv(a, b)` when you explicitly want C-style
  truncating integer division (`intDiv(7, 2)` is `3`). Both arguments must be
  integers; it errors on division by zero and on the `MinInt64 / -1` overflow case.
- **Float opt-in.** Arithmetic combining floats with integers or other
  floats stays in the float domain, including division.
- **`%` is integer-only** and unchanged.
- **Integer and decimal compare numerically.** `==`, `!=`, `<`, `<=`, `>`, and
  `>=` between an integer and a decimal convert the integer to an exact decimal
  and compare by value, so `1 / 3 * 3 == 1` is `TRUE` and `7 / 2 == 3` is
  `FALSE`. This keeps equality consistent with exact division. Float comparisons
  stay strict-typed (a float never equals a decimal or an integer), and money
  stays currency-strict.
- **Exact float equality.** `==` on host floats uses exact IEEE-754 equality with
  no tolerance (a tolerance would make `==` non-transitive, which contradicts
  SEL's determinism guarantee). Two host floats that differ by rounding are not
  equal. **Prefer the `decimal` type whenever you need exact equality of computed
  values** — with decimal-first literals, `0.1 + 0.2 == 0.3` is `TRUE`.
- **No NaN/Inf escape.** Float-valued functions (`log`, `exp`, `pow`, `logit`,
  `sigmoid`, ...) validate their input domains and reject non-finite results
  (`log` of a non-positive number, `exp`/`pow` overflow, `logit` outside
  `0 < p < 1`) with `INVALID_ARGUMENT`; float arithmetic that overflows to `±Inf`
  is a `NUMERIC_OVERFLOW` error. A NaN or infinity never escapes as a value.

## Conditionals

```sel
IF condition THEN valueA ELSE valueB
```

The condition must be boolean-compatible. Both branches may return any SEL value, including maps and arrays.

## Arrays and Maps

Arrays and maps can contain nested expressions:

```sel
[1, 2 + 3, riskGrade(score)]
{"score": score, "grade": riskGrade(score)}
```

This is the primary mechanism for returning structured decisions, metrics, reasons, and actions.

## Function Calls

Built-ins and user-defined functions share the same call syntax:

```sel
round(decimal("1.005"), 2)
myFunction(value)
```

Schema validation checks known built-in arity and user-defined function arity.

## Function Registration

SEL distinguishes two kinds of callable functions:

- **Core language builtins** are compiled into the `sel` package and are always
  available: `len`, `sum`, `min`, `max`, `avg`, `sort`, `filter`, `map`,
  `reduce`, `count`, `any`, `all`, `get`, `date`, `dateDiff`, `year`, `month`,
  `day`, `decimal`, `money`, `amount`, `currency`, `round`, `floor`, `ceil`,
  `bankersRound`, `roundUp`, `roundDown`, `intDiv`, `weightedSum`, and `dot`.
  Decimal/money operator arithmetic is likewise part of the core.
- **Plugin functions** are registered on an engine by the host. The finance,
  credit, probability, policy, and date-convention library (`pmt`,
  `remainingBalance`, `interestPayment`, `principalPayment`,
  `amortizationSchedule`, `apr`, `npv`, `irr`, `effectiveAnnualRate`, `dti`,
  `ltv`, `utilization`, `expectedLoss`, `riskGrade`, `sigmoid`, `logit`, `odds`,
  `probabilityFromOdds`, `bayesUpdate`, `betaMean`, `betaPosteriorAlpha`,
  `betaPosteriorBeta`, `betaBinomialPredictive`, `normalCDF`, `zScore`, `log`,
  `exp`, `pow`, `percent`, `bps`, `rate`, `monthsBetween`, `addMonths`,
  `dayCount`, `decision`, `reason`, `failIf`, `grade`) is provided this way by
  the `github.com/mikills/sel/finance` package. It is not part of core `sel`.

Host functions are described with a `FunctionSpec`:

```go
type FunctionSpec struct {
    Name    string
    MinArgs int
    MaxArgs int    // -1 = variadic
    Result  string // ValueType* for schema return-type inference; "" = dynamic
    Eval    func(args []sel.Value) (sel.Value, error)
}

func WithFunctionSpecs(specs ...FunctionSpec) EngineOption
```

Registration rules:

- The registry is **per-engine**. `WithFunctionSpecs` adds specs to the engine
  being built; different engines can expose different function sets.
- Registering a name that collides with a core builtin, or registering the same
  name twice, is a **compile-time error**. Core builtins cannot be overridden.
- Plugin bindings receive **eagerly-evaluated** `[]sel.Value` arguments (SEL does
  not pass thunks to host functions), and their return values are subject to the
  **same decimal-size post-check** (`MaxDecimalBits`) as core builtins, so a
  plugin cannot smuggle an oversized decimal past the limits contract.
- Under a schema, registered functions get **arity validation** (via `MinArgs`/
  `MaxArgs`) and **return-type inference** (via `Result`), but **not**
  per-argument type validation — unlike core builtins, whose argument types are
  checked statically.

The `finance` package exposes the whole library as specs:

```go
func finance.Functions() []sel.FunctionSpec
func finance.NewEngine(options ...sel.EngineOption) *sel.Engine // finance funcs pre-registered
```

A compiled program **captures the exact function set** it was compiled against
(core builtins plus any registered names). `Metadata().FunctionSetHash` in the
reproducibility metadata reflects that combined set, so a program built via
`finance.NewEngine(...)` has a different `FunctionSetHash` than a plain
`sel.NewEngine(...)` program, and replay can detect a function-set change.

## Decimal, Money, and Rate Semantics

- `decimal(...)` uses exact rational decimal representation.
- `money(amount, currency)` stores an exact decimal amount and uppercase currency code.
- Money addition/subtraction requires matching currency.
- Money multiplied/divided by scalar preserves money.
- Money divided by money returns decimal if currencies match.
- `percent("8.25")` returns decimal `0.0825`.
- `bps(125)` returns decimal `0.0125`.
- Rounding functions are explicit and deterministic.

## Date Semantics

Dates use `YYYY-MM-DD` format.

```sel
2024-01-15
 date("2024-01-15")
```

Date-component builtins (`dateDiff`, `year`, `month`, `day`) are core. Date
*convention* helpers (`monthsBetween`, `addMonths`, `dayCount`) are provided by
the `finance` plugin package (see [Function Registration](#function-registration)).

## Error Semantics

Errors are deterministic and returned instead of panics for user input:

- syntax errors,
- unknown variables under schema validation,
- unknown functions,
- invalid argument counts,
- type mismatches,
- division by zero,
- integer or float overflow (`NUMERIC_OVERFLOW`),
- non-finite float results / out-of-domain arguments (`INVALID_ARGUMENT`),
- currency mismatches,
- resource-limit violations (`LIMIT_EXCEEDED`),
- cancellation or timeout (`CANCELLED`).

Schema validation errors use structured `ValidationError` values with code, message, path, and position. Resource-limit violations are reported as `LimitError` values carrying the offending `Limit` and observed `Actual`. Cancellation is reported as a `DiagnosticError` with code `CANCELLED`.

## Resource Limits

Every compiled program is bounded by a `Limits` contract that is resolved once, at compile time:

- `MaxExpressionLength` — maximum source length (bytes).
- `MaxDepth` — maximum static AST nesting depth.
- `MaxCollectionItems` — maximum items any collection literal or iteration may span.
- `MaxEvaluationSteps` — maximum runtime evaluation steps. This is metered at runtime on every node evaluation, every collection iteration, and every user-function call; it is authoritative. A cheap static node-count estimate is still applied at compile time as an early rejection.
- `MaxCallDepth` — maximum nested user-function call depth.
- `MaxTraceSteps` — maximum recorded trace steps. Tracing observes normal evaluation, including each executed collection expression. Skipped arguments and branches produce no steps.
- `MaxDecimalBits` — maximum size, in bits, of any decimal produced during evaluation, measured as the larger of the numerator's and denominator's bit lengths of the underlying exact rational. Decimals are exact rationals, so repeated multiply/divide (e.g. iterated compounding, or dividing by awkward rationals) can grow a value's numerator/denominator without bound while staying under the step limit; this cap bounds that growth. Exceeding it is a `LIMIT_EXCEEDED` error. The default (4096 bits, ~1200 decimal digits) is generous headroom for legitimate finance math — a 360-period monthly compounding product fits comfortably.

Limit resolution semantics:

- A **zero** field means "use the `DefaultLimits()` value".
- A **negative** field means "explicitly unlimited".
- A **positive** field is used verbatim.

`DefaultLimits()` are applied by every entry point, including the compatibility `Evaluate(nil, expr, ctx)` function, so evaluation is never unbounded by default. `Program.EvaluateContext` (and `Program.EvaluateWithTraceContext`) accept a `context.Context` that is polled periodically so evaluation can be cancelled or time out deterministically.

Evaluation never mutates the caller's variable map: inputs are copied into an isolated scope, and `var`/`fn` writes stay in that scope. A compiled `*Program` is therefore safe for concurrent evaluation.

Direct recursion is not possible: a user function's closure is snapshotted before the function is bound to its own name, so a function cannot observe itself. This keeps call graphs finite and deterministic.

## Determinism Guarantees

SEL evaluation is deterministic for the same:

- expression,
- input context,
- schema contract,
- function set (core builtins plus any registered plugin functions).

SEL has no filesystem, network, randomness, wall-clock, or host callback access.
