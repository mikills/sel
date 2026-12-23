# SEL Functions

This is the standard-library reference. All functions are deterministic.

Functions fall into two groups:

- **Core functions** are always available in the `sel` package (`sel.Compile`,
  `sel.Evaluate`, `sel.NewEngine`). They cover arithmetic, decimal/money,
  collections, maps, and basic date components.
- **Finance functions** (loans, credit/risk, probability, date conventions, and
  policy helpers) live in the separate plugin package
  `github.com/mikills/sel/finance` and must be registered on the engine before
  use. See [Finance Package Functions](#finance-package-functions).

## Core Constructors

| Function | Returns | Description |
|---|---|---|
| `decimal(value)` | decimal | Convert string/number to exact decimal. |
| `money(amount, currency)` | money | Create money with uppercase currency. |
| `amount(money)` | decimal | Extract money amount. |
| `currency(money)` | string | Extract money currency. |
| `date("YYYY-MM-DD")` | date | Parse date string. |

Examples:

```sel
decimal("1.005")
money("10.00", "USD")
amount(money("10", "USD"))
```

## Arithmetic

| Function | Returns | Description |
|---|---|---|
| `intDiv(a, b)` | integer | Truncating integer division (C-style). Both arguments must be integers. Errors on division by zero and on the `MinInt64 / -1` overflow case. |

The `/` operator on two integers performs **exact decimal division** (`7 / 2` is
`3.5`, `6 / 3` is decimal `2`), so no remainder is silently lost. Use `intDiv`
when you specifically want truncating integer division:

```sel
7 / 2         // decimal 3.5
intDiv(7, 2)  // integer 3
```

Integer `+`, `-`, `*` are overflow-checked and error with `NUMERIC_OVERFLOW`
rather than wrapping. Float `==` uses exact IEEE-754 equality (no tolerance);
prefer `decimal` for exact equality of computed values.

## Rounding

| Function | Description |
|---|---|
| `round(value, places)` | Half-away-from-zero rounding. |
| `bankersRound(value, places)` | Half-even rounding. |
| `floor(value, places)` | Floor rounding. |
| `ceil(value, places)` | Ceiling rounding. |
| `roundUp(value, places)` | Away-from-zero rounding. |
| `roundDown(value, places)` | Toward-zero rounding. |

`value` may be decimal-compatible or money. `places` must be an integer. Integer argument errors report the actual type and include the value for decimals and floats.

```sel
round(decimal("1.005"), 2)
bankersRound(money("10.005", "USD"), 2)
```

## Collections and Data Shaping

Collection expression scopes provide:

- `item` — current array item,
- `index` — zero-based index (including in `filter`),
- `acc` — reduce accumulator for `reduce` only.

| Function | Returns | Description |
|---|---|---|
| `filter(array, predicate)` | array | Keep items where predicate is true. |
| `map(array, expression)` | array | Transform each item. |
| `reduce(array, initial, expression)` | any | Fold array using `acc` and `item`. |
| `count(array, predicate)` | integer | Count matching items. |
| `any(array, predicate)` | bool | True if any item matches. |
| `all(array, predicate)` | bool | True if all items match. |
| `len(arrayOrString)` | integer | Length. |
| `sum(array)` | integer/decimal/float | Sum numeric array (decimal if any element is decimal). |
| `avg(array)` | integer/decimal/float | Integer inputs give an integer for whole averages and an exact decimal for fractions. |
| `min(array)` | integer/decimal/float | Minimum. |
| `max(array)` | integer/decimal/float | Maximum. |
| `sort(array)` | array | Sort homogeneous numeric/string array. |
| `weightedSum(values, weights)` | decimal | Sum of pairwise products (int/decimal elements). |
| `dot(values, weights)` | decimal | Dot product (int/decimal elements). |

```sel
count(tradelines, item.daysPastDue > 30)
map(scores, item + 10)
reduce([1, 2, 3], 0, acc + item)
dot(features, coefficients)
```

With decimal elements, `sum`, `avg`, `min`, `max` and `sort` use the exact
binary value of each finite float. `dot` and `weightedSum` reject float elements.

## Maps

| Function | Returns | Description |
|---|---|---|
| `get(map, key, default)` | any | Map lookup with default. |

```sel
get(application, "channel", "unknown")
```

## Dates

| Function | Returns | Description |
|---|---|---|
| `dateDiff(date1, date2)` | integer | Days between dates. |
| `year(date)` | integer | Year component. Date functions also accept ISO date text. |
| `month(date)` | integer | Month component. |
| `day(date)` | integer | Day component. |

```sel
dateDiff(date("2024-01-01"), date("2024-07-01"))
year(date("2024-07-01"))
```

Date *convention* helpers (`monthsBetween`, `addMonths`, `dayCount`) live in the
finance package — see [Date Conventions](#date-conventions).

## Finance Package Functions

The functions below are **not** in the core `sel` package. They are provided by
the plugin package `github.com/mikills/sel/finance` and must be registered on the
engine, or calling them yields an "unknown function" error.

Build the engine with `finance.NewEngine(...)`, which pre-registers the whole
finance library:

```go
import (
    "github.com/mikills/sel"
    "github.com/mikills/sel/finance"
)

program, err := finance.NewEngine(sel.WithSchema(schema)).Compile(expression)
```

Or register the specs on a plain engine yourself:

```go
engine := sel.NewEngine(sel.WithFunctionSpecs(finance.Functions()...))
```

Registered functions are validated for arity and return type under a schema, but
not per-argument type (unlike core builtins).

### Rates

| Function | Returns | Description |
|---|---|---|
| `percent(value)` | decimal | Converts percent to ratio: `8.25` -> `0.0825`. |
| `bps(value)` | decimal | Converts basis points to ratio: `125` -> `0.0125`. |
| `rate(value)` | decimal | Treat value as already a ratio. |
| `rate(value, unit)` | decimal | `unit` is `decimal`, `percent`, or `bps`. |

```sel
percent("8.25")
bps(125)
rate(8.25, "percent")
```

### Loan and Finance

| Function | Returns | Description |
|---|---|---|
| `pmt(rate, periods, principal)` | decimal | Periodic payment. `rate` is per-period. |
| `remainingBalance(rate, periods, principal, paidPeriods)` | decimal | Remaining loan balance after payments. |
| `interestPayment(rate, periods, principal, period)` | decimal | Interest part of a period payment. |
| `principalPayment(rate, periods, principal, period)` | decimal | Principal part of a period payment. |
| `amortizationSchedule(rate, periods, principal)` | array | Full schedule. |
| `amortizationSchedule(rate, periods, principal, maxRows)` | array | Schedule capped to `maxRows`. |
| `apr(principal, payment, periods)` | decimal | Estimated annual percentage rate assuming monthly payments. |
| `apr(principal, payment, periods, paymentsPerYear)` | decimal | Estimated APR with payment frequency. |
| `npv(rate, cashflows)` | decimal | Net present value. |
| `irr(cashflows)` | decimal | Estimated internal rate of return. |
| `effectiveAnnualRate(nominalRate, compoundsPerYear)` | decimal | Effective annual rate. |

```sel
var payment = pmt(percent("8.25") / 12, 60, loanAmount);
remainingBalance(percent("8.25") / 12, 60, loanAmount, 12)
```

### Credit and Risk

| Function | Returns | Description |
|---|---|---|
| `dti(monthlyDebt, monthlyIncome)` | decimal | Debt-to-income ratio. |
| `ltv(loanAmount, collateralValue)` | decimal | Loan-to-value ratio. |
| `utilization(balance, limit)` | decimal | Credit utilization ratio. |
| `expectedLoss(pd, lgd, ead)` | decimal or money | `pd * lgd * ead`; preserves money currency. |
| `riskGrade(score)` | string | Basic A-F score bucket. |

```sel
var ratio = dti(existingDebt + payment, income.monthly);
expectedLoss(percent("2"), percent("40"), money("10000", "USD"))
```

### Probability, Bayesian, and Statistics

| Function | Returns | Description |
|---|---|---|
| `sigmoid(x)` | decimal | Logistic sigmoid. |
| `logit(p)` | decimal | Log odds. `p` must be between 0 and 1. |
| `odds(p)` | decimal | Probability to odds. |
| `probabilityFromOdds(odds)` | decimal | Odds to probability. |
| `bayesUpdate(prior, likelihoodRatio)` | decimal | Bayesian update using odds form. |
| `betaMean(alpha, beta)` | decimal | Mean of beta distribution. |
| `betaPosteriorAlpha(priorAlpha, successes)` | decimal | Posterior alpha. |
| `betaPosteriorBeta(priorBeta, failures)` | decimal | Posterior beta. |
| `betaBinomialPredictive(alpha, beta, trials)` | decimal | Expected successes. |
| `normalCDF(x)` | decimal | Standard normal CDF. |
| `normalCDF(x, mean, stddev)` | decimal | Normal CDF. |
| `zScore(x, mean, stddev)` | decimal | Z-score. |
| `log(x)` | decimal | Natural log. |
| `exp(x)` | decimal | Natural exponent. |
| `pow(base, exponent)` | decimal | Power. |

```sel
bayesUpdate(percent("5"), 2)
betaMean(12, 188)
normalCDF(credit.score, 680, 40)
```

### Date Conventions

| Function | Returns | Description |
|---|---|---|
| `monthsBetween(start, end)` | integer | Whole months between dates. |
| `addMonths(date, months)` | date | Add calendar months. |
| `dayCount(start, end)` | decimal | ACT/365 year fraction. |
| `dayCount(start, end, convention)` | decimal | `ACT/365`, `ACT/360`, or `30/360`. |

```sel
dayCount(date("2024-01-01"), date("2024-07-01"), "ACT/365")
```

### Policy and Explanation Convenience Helpers

These helpers are optional. You can also return plain maps directly.

| Function | Returns | Description |
|---|---|---|
| `decision(status)` | map | Decision payload with `decision`. |
| `decision(status, reasons)` | map | Decision payload with reasons array. |
| `decision(status, reasons, metrics)` | map | Decision payload with reasons and metrics. |
| `decision(status, reasons, metrics, actions)` | map | Full decision payload. |
| `reason(condition, code)` | map | Reason object with `triggered`, `code`, `message`. |
| `reason(condition, code, message)` | map | Reason with custom message. |
| `failIf(condition, code)` | map | Failure object with `failed`, `code`, `message`. |
| `failIf(condition, code, message)` | map | Failure with custom message. |
| `grade(value, threshold, output, ..., default)` | any | First threshold match, otherwise default. |

```sel
var ratio = dti(monthlyDebt, monthlyIncome);
decision(
  IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE",
  [reason(ratio > percent("43"), "HIGH_DTI", "DTI above policy")],
  {"dti": ratio}
)

grade(score, 760, "A", 720, "B", 680, "C", "D")
```

## User-Defined Functions

```sel
fn name(param1, param2) {
  expression
};

name(value1, value2)
```

Functions can return any SEL value, including maps and arrays. A user function
body may call finance functions only when the program is compiled with an engine
that has them registered (see [Finance Package Functions](#finance-package-functions)).
