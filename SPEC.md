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
| float | `3.14` |
| decimal | `decimal("1.005")`, `percent("8.25")` |
| money | `money("10.00", "USD")` |
| string | `"approved"` |
| bool | `TRUE`, `FALSE` |
| date | `2024-01-15`, `date("2024-01-15")` |
| array | `[1, 2, score]` |
| map | `{"decision": "APPROVE", "score": score}` |
| function | `fn name(args) { expression }` |

## Variables and Paths

Variables are referenced directly by path:

```sel
income.monthly
credit.score
orders.0.total
```

Schema validation can verify dataset paths before execution. Local variables and function parameters shadow schema paths by root name.

## Variables

Use `var` to bind intermediate values:

```sel
var monthlyIncome = income.annual / 12;
var ratio = dti(monthlyDebt, monthlyIncome);
ratio
```

Variables may include an explicit type annotation:

```sel
var score: integer = credit.score;
var principal: money = money("25000", "USD");
var ratio: decimal = dti(monthlyDebt, monthlyIncome);
```

Supported annotation types are `integer`, `float`, `string`, `bool`, `array`, `date`, `function`, `map`, `decimal`, and `money`. An annotation is checked during schema validation when the expression type is knowable and is always enforced at evaluation time.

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

Date convention helpers include `monthsBetween`, `addMonths`, and `dayCount`.

## Error Semantics

Errors are deterministic and returned instead of panics for user input:

- syntax errors,
- unknown variables under schema validation,
- unknown functions,
- invalid argument counts,
- type mismatches,
- division by zero,
- currency mismatches.

Schema validation errors use structured `ValidationError` values with code, message, path, and position.

## Determinism Guarantees

SEL evaluation is deterministic for the same:

- expression,
- input context,
- schema contract,
- built-in function set.

SEL has no filesystem, network, randomness, wall-clock, or host callback access.
