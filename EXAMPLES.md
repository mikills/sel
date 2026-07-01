# SEL Examples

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

```go
schema := &sel.Schema{Fields: map[string]sel.SchemaField{
    "monthlyIncome":   {Type: sel.ValueTypeDecimal, Description: "Monthly income"},
    "monthlyDebt":     {Type: sel.ValueTypeDecimal, Description: "Monthly debt"},
    "loanAmount":      {Type: sel.ValueTypeDecimal, Description: "Requested loan amount"},
    "collateralValue": {Type: sel.ValueTypeDecimal, Description: "Collateral value"},
}}

program, err := sel.CompileWithSchema(expression, schema)
```

## Replay Metadata and Trace

```go
program, err := sel.NewEngine(sel.WithSchema(schema)).Compile(expression)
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
