# SEL Examples

Many of the examples below call finance functions (`pmt`, `dti`, `ltv`,
`percent`, `decision`, ...). Those functions live in the plugin package
`github.com/mikills/sel/finance` and are not part of core `sel`. Compile any
example that uses them with an engine built via `finance.NewEngine(...)` (see
[Schema-Aware Compile](#schema-aware-compile)). Core-only examples (arithmetic,
decimal/money, collections) work with plain `sel`.

## Numeric Semantics

```sel
1.5 + 2.5                   // exact decimal 4 (decimal-point literals are exact)
0.1 + 0.2 == 0.3            // TRUE — literals are decimals, not binary floats
7 / 2                       // exact decimal 3.5, not truncated
intDiv(7, 2)                // truncating integer division -> 3
income.annual / 12          // exact decimal monthly income (no remainder lost)
1 / 3 * 3                   // exactly decimal 1 (no float drift)
```

A numeric literal with a decimal point is an exact `decimal`; integer literals
stay integers. Floats enter only through host context data. Mixing a float with a
decimal or money value is a `TYPE_MISMATCH` — bridge with `decimal(x)`. Integer
`+`, `-`, `*` are overflow-checked (`NUMERIC_OVERFLOW` on `int64` overflow). On
host floats, `==` is exact IEEE-754 equality — prefer `decimal` for exact
equality of computed values.

## Typed Intermediate Values

```sel
var score: integer = credit.score;
var principal: money = money("25000", "USD");
var ratio: decimal = dti(monthlyDebt, monthlyIncome);
decision(IF score >= 700 AND ratio <= percent("43") THEN "APPROVE" ELSE "REVIEW")
```

## Decision String

```sel
var ratio = dti(monthlyDebt, monthlyIncome);
IF ratio > percent("43") THEN "REVIEW" ELSE "APPROVE"
```

## Metrics Map

```sel
var payment = pmt(percent("8.25") / 12, 60, loanAmount);
var ratio = dti(existingDebt + payment, monthlyIncome);

{
  "payment": payment,
  "dti": ratio,
  "ltv": ltv(loanAmount, collateralValue)
}
```

## Reason Array

```sel
var ratio = dti(monthlyDebt, monthlyIncome);

[
  IF ratio > percent("43")
  THEN {"code": "HIGH_DTI", "message": "DTI above policy", "value": ratio}
  ELSE {"code": "DTI_OK", "message": "DTI within policy", "value": ratio}
]
```

## Action Payload Map

```sel
var ratio = dti(monthlyDebt, monthlyIncome);

{
  "type": IF ratio > percent("43") THEN "manual_review" ELSE "auto_approve",
  "queue": IF ratio > percent("43") THEN "underwriting" ELSE "funding",
  "priority": IF ratio > percent("50") THEN "high" ELSE "normal"
}
```

## Combined Decision Object

```sel
fn dtiReason(ratio, limit) {
  IF ratio > limit
  THEN {"code": "HIGH_DTI", "message": "DTI above policy", "value": ratio}
  ELSE {"code": "DTI_OK", "message": "DTI within policy", "value": ratio}
};

var payment = pmt(percent("8.25") / 12, 60, loanAmount);
var ratio = dti(existingDebt + payment, monthlyIncome);
var limit = percent("43");

decision(
  IF ratio > limit THEN "REVIEW" ELSE "APPROVE",
  [dtiReason(ratio, limit)],
  {"payment": payment, "dti": ratio},
  [{"type": IF ratio > limit THEN "manual_review" ELSE "auto_approve"}]
)
```

## Schema-Aware Compile

The expressions above call finance functions, so build the engine through
`finance.NewEngine(...)`, which pre-registers the finance library:

```go
import (
    "github.com/mikills/sel"
    "github.com/mikills/sel/finance"
)

schema := &sel.Schema{Fields: map[string]sel.SchemaField{
    "monthlyIncome":   {Type: sel.ValueTypeDecimal, Description: "Monthly income"},
    "monthlyDebt":     {Type: sel.ValueTypeDecimal, Description: "Monthly debt"},
    "loanAmount":      {Type: sel.ValueTypeDecimal, Description: "Requested loan amount"},
    "collateralValue": {Type: sel.ValueTypeDecimal, Description: "Collateral value"},
}}

program, err := finance.NewEngine(sel.WithSchema(schema)).Compile(expression)
```

For a core-only expression (no finance functions), plain
`sel.CompileWithSchema(expression, schema)` is sufficient.

## Replay Metadata and Trace

```go
// finance.NewEngine registers the finance functions the expression uses.
program, err := finance.NewEngine(sel.WithSchema(schema)).Compile(expression)
if err != nil {
    return err
}

result, trace, err := program.EvaluateWithTrace(context)
if err != nil {
    return err
}

// Store these with the result to replay/audit later.
metadata := program.Metadata()
_ = metadata.ExpressionHash
_ = metadata.SchemaID
_ = metadata.SchemaHash
_ = metadata.FunctionSetHash
_ = metadata.EngineVersion
_ = trace.Steps
_ = result
```
