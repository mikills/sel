# Changelog

## Unreleased

### Fixed

- Integer argument errors identify the actual type and numeric value across built-ins and plugins.

- Schemas accept paths into unexpanded maps and arrays. Bracket indexing reports a syntax error with the dotted syntax.

- Tracing observes one evaluation, preserving collection scopes, lazy arguments and runtime step limits.

- Collection bindings shadow outer paths and filter binds the zero-based index.

- Array items and map values reject declarations and statement lists.

- Traced assignments enforce type annotations before storing a value.

- Schema validation reports TYPE_MISMATCH for incompatible arithmetic operands and invalid len arguments.

### Added

- `DefaultLimits()` returning sane, default-on resource limits. Zero limit fields
  now resolve to these defaults; negative fields mean "explicitly unlimited".
- `Limits.MaxCallDepth` bounding nested user-function call depth.
- `Limits.MaxDecimalBits` (default 4096) bounding the bit size of any decimal
  produced during evaluation, so repeated multiply/divide on exact rationals
  cannot inflate a `big.Rat` without bound while staying under the step limit.
  Exceeding it is a deterministic `LIMIT_EXCEEDED` error.
- Runtime evaluation-step metering: `MaxEvaluationSteps` is now enforced at
  runtime on every node, every collection iteration, and every user-function
  call (authoritative), in addition to the existing cheap static estimate.
- `Program.EvaluateContext(ctx, vars)` and
  `Program.EvaluateWithTraceContext(ctx, vars)` for cooperative
  cancellation/timeout. Cancellation returns a `DiagnosticError` with the new
  `CodeCancelled` (`CANCELLED`) code.
- `intDiv(a, b)` builtin for explicit truncating integer division. Both
  arguments must be integers; it errors on division by zero and on the
  `MinInt64 / -1` overflow case.
- `CodeNumericOverflow` (`NUMERIC_OVERFLOW`) diagnostic code for integer and
  float overflow.
- Plugin-function registration API: `sel.FunctionSpec` (name, min/max arity,
  optional `Result` return type, and an `Eval func([]sel.Value) (sel.Value,
  error)`) and the `sel.WithFunctionSpecs(...)` engine option. Registered names
  that collide with a core builtin or with each other are compile-time errors;
  `Metadata().FunctionSetHash` reflects core plus registered names.
- Value construction/extraction helper kit for writing plugin functions:
  `sel.NewDecimalValue`, `sel.NewDecimalValueFromFloat`, `sel.FloatArg`,
  `sel.DecimalArg`, `sel.IntArg`, `sel.StringArg`, `sel.BoolArg`, `sel.ArrayArg`,
  `sel.DateArg`, `sel.NumericFloat`, `sel.AsMoney`, `sel.ArgAt`,
  `sel.InvalidArgument`, `sel.NewDecimalFromRat`, and `Decimal.Rat()`.
- New `github.com/mikills/sel/finance` package exposing the finance/credit/
  probability/policy/date-convention library as `finance.Functions()
  []sel.FunctionSpec`, plus `finance.NewEngine(options ...sel.EngineOption)
  *sel.Engine` which returns an engine with those functions pre-registered.

### Changed

- **Breaking (packaging):** the finance, credit/risk, probability/statistics,
  policy, and date-convention standard library was extracted out of the core
  `sel` package into a new `github.com/mikills/sel/finance` package. These
  functions (`pmt`, `remainingBalance`, `interestPayment`, `principalPayment`,
  `amortizationSchedule`, `apr`, `npv`, `irr`, `effectiveAnnualRate`, `dti`,
  `ltv`, `utilization`, `expectedLoss`, `riskGrade`, `sigmoid`, `logit`, `odds`,
  `probabilityFromOdds`, `bayesUpdate`, `betaMean`, `betaPosteriorAlpha`,
  `betaPosteriorBeta`, `betaBinomialPredictive`, `normalCDF`, `zScore`, `log`,
  `exp`, `pow`, `percent`, `bps`, `rate`, `monthsBetween`, `addMonths`,
  `dayCount`, `decision`, `reason`, `failIf`, `grade`) are no longer available
  through plain `sel.Compile`/`sel.Evaluate`/`sel.NewEngine`, and calling them
  there is an "unknown function" error. Register them via `finance.NewEngine(...)`
  or `sel.NewEngine(sel.WithFunctionSpecs(finance.Functions()...))`. The core
  language (arithmetic, decimal/money, collections, maps, date components) is
  unchanged.
- **Breaking (internal):** the `ExpressionNode.Evaluate` and internal function
  evaluator signatures now take an `*evalState` (variable scope + limits + step
  counter + call depth + cancellation context) instead of a raw
  `map[string]Value`.
- `Program.Evaluate`/`EvaluateWithTrace` now copy the caller's variable map into
  an isolated scope. The caller's map is never mutated (`var`/`fn` writes stay
  internal), and a compiled `*Program` is safe for concurrent evaluation.
- `Evaluate(nil, expr, ctx)` (the parserless compatibility path) now routes
  through `DefaultLimits()`; it is no longer unbounded by default. The function
  signature is unchanged.
- The trace walker (`EvaluateWithTrace`) now enforces the same step, depth, and
  cancellation limits as the normal walker.
- **Breaking (semantics):** integer `+`, `-`, `*`, and unary `-` are now
  overflow-checked and return a `NUMERIC_OVERFLOW` error instead of silently
  wrapping on `int64` overflow.
- **Breaking (semantics):** `int / int` now returns an exact `decimal` (`7 / 2`
  is `3.5`, `6 / 3` is decimal `2`) instead of truncating. If either operand is
  a float the result stays float. Use the new `intDiv(a, b)` for truncating
  integer division. `%` is unchanged.
- **Breaking (semantics):** float `==` now uses exact IEEE-754 equality instead
  of a `1e-9` tolerance (the tolerance made `==` non-transitive). Prefer
  `decimal` for exact equality of computed values.
- **Breaking (semantics):** numeric literals with a decimal point (`1.5`, `3.14`,
  `0.1`) are now exact `decimal` values built from their source text, not binary
  floats. Integer literals stay integers. Floats enter SEL only through host
  context data or float-returning host builtins. As a result `0.1 + 0.2 == 0.3`
  is now `TRUE`, and `var r: float = 1.5` is a `TYPE_MISMATCH` (use `decimal`).
- **Breaking (semantics):** arithmetic, relational, and array-reduction
  operations that mix a `float` with a `decimal` or `money` value now raise
  `TYPE_MISMATCH` instead of silently coercing the float. Bridge explicitly with
  `decimal(x)`. `int` still combines with `decimal` (exact) and `float` (float).
  `sum`, `min`, `max`, `avg`, and `sort` now return `decimal` over decimal
  arrays and sort decimals by exact value; `dot` and `weightedSum` reject
  `float` elements.
- Float-valued functions and float arithmetic now reject non-finite results:
  invalid domains (e.g. `log` of a non-positive number, `logit` outside
  `0 < p < 1`) and NaN/overflow results surface as `INVALID_ARGUMENT` /
  `NUMERIC_OVERFLOW` errors. NaN or infinity never escape as a value.

### Removed

- The `"\x00sel.runtime"` sentinel-key mechanism that smuggled runtime limits
  into (and mutated) the caller's context map (`attachRuntimeState`,
  `runtimeLimits`, `runtimeState`, `enforceCollectionLimit`).

## v0.1.0 — Public Alpha

Initial public-alpha release candidate for SEL.

### Added

- Clean expression syntax with bare variables and direct function calls.
- Deterministic evaluation with structured result values.
- Decimal and money types with exact decimal arithmetic and currency safety.
- Finance, credit/risk, probability/statistics, date, collection, and policy helper functions.
- Structured array/map outputs and `decision(...)` payload helper.
- User-defined functions with `fn name(args...) { expression }` syntax.
- Typed variable declarations using `var name: type = expression`.
- Schema-aware compile/validation APIs.
- Engine/program APIs with configurable resource limits.
- Structured runtime, syntax, validation, and limit diagnostics.
- Evaluation trace API with reproducibility metadata.
- Fuzz tests and deterministic simulation scenarios.

### Notes

- This is a first public alpha / developer-preview release.
- The execution model is intended to be stable, but public APIs and syntax may evolve before `v1`.
- Finance and credit formulas should be independently validated against applicable policies before production use.
