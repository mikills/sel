# SEL TODO

Goal: make SEL a stable, deterministic expression language that people and systems can write against a known dataset/schema to perform calculations, produce decisions, and return structured action/explanation payloads.

## Design Principle

Reasoning/explainability should be expressible in SEL itself.

The host application should not need to manually reconstruct why a decision happened. SEL code should be able to return structured values like:

```sel
decision(
  IF dtiRatio > percent("43") THEN "REVIEW" ELSE "APPROVE",
  [
    IF dtiRatio > percent("43")
    THEN {"code": "HIGH_DTI", "message": "Debt-to-income is above policy", "value": dtiRatio}
    ELSE {"code": "PASS_DTI", "message": "Debt-to-income is within policy", "value": dtiRatio}
  ],
  {
    "dti": dtiRatio,
    "payment": payment,
    "expectedLoss": loss
  }
)
```

Helpers like `decision(...)`, `reason(...)`, `failIf(...)`, and `grade(...)` are optional convenience functions, not a required host-level reasoning system.

---

## Phase 1 — Execution Contract

- [x] Write `SPEC.md` for the stable SEL execution contract.
  - [x] Syntax overview.
  - [x] Types and values.
  - [x] Variable/path lookup rules.
  - [x] Operators and precedence.
  - [x] Function call semantics.
  - [x] Decimal/money/rate semantics.
  - [x] Date semantics.
  - [x] Error semantics.
  - [x] Determinism guarantees.

- [x] Write `FUNCTIONS.md` for standard-library docs.
  - [x] Finance functions.
  - [x] Credit/risk functions.
  - [x] Probability/Bayesian functions.
  - [x] Collection/data-shaping functions.
  - [x] Date convention functions.
  - [x] Policy/explanation helpers.
  - [x] Input/output examples for each function.

- [x] Define a schema contract format.
  - [x] Field name.
  - [x] Type.
  - [x] Nullable/missing behavior.
  - [x] Units/currency/rate conventions.
  - [x] Human description.

- [x] Add schema-aware compile/validation API.
  - [x] Validate variable paths against schema.
  - [x] Validate obvious type mismatches.
  - [x] Return clear validation errors.

---

## Phase 2 — Structured Outputs and Reasoning in SEL

- [x] Add user-defined functions with `fn name(args...) { expression }` syntax.
- [x] Allow user-defined functions to return structured maps/arrays for user-defined reasoning.
- [x] Ensure map/array expressions fully support nested calculations and conditionals.
- [x] Add tests for structured decision payloads.
- [x] Add examples showing SEL returning:
  - [x] Decision string.
  - [x] Action payload map.
  - [x] Metrics map.
  - [x] Reason array.
  - [x] Combined decision object.

- [x] Review existing helpers:
  - [x] `decision(...)`
  - [x] `reason(...)`
  - [x] `failIf(...)`
  - [x] `grade(...)`

- [x] Decide whether these helpers should remain as convenience functions or be replaced by plain map examples.

---

## Phase 3 — Safety and Resource Limits

- [x] Add execution/resource limits.
  - [x] Max expression length.
  - [x] Max AST depth.
  - [x] Max array/map literal size.
  - [x] Max collection iteration count.
  - [x] Max evaluation steps.
  - [x] Max trace steps.

- [x] Add compile options / engine options.
  - [x] `MaxExpressionLength`.
  - [x] `MaxDepth`.
  - [x] `MaxCollectionItems`.
  - [x] `MaxEvaluationSteps`.
  - [x] Trace cap via `MaxTraceSteps`.

- [x] Add tests for limit failures.
- [x] Ensure limit errors are deterministic and clear.

---

## Phase 4 — Better Diagnostics

- [x] Improve syntax error messages.
  - [x] Include line/column.
  - [x] Include unexpected token.
  - [x] Include expected token/context.

- [x] Improve runtime errors.
  - [x] Missing path errors.
  - [x] Type mismatch errors.
  - [x] Function argument errors.
  - [x] Money/currency mismatch errors.

- [x] Add error codes.
  - [x] `SYNTAX_ERROR`.
  - [x] `UNKNOWN_VARIABLE`.
  - [x] `TYPE_MISMATCH`.
  - [x] `INVALID_ARGUMENT`.
  - [x] `LIMIT_EXCEEDED`.
  - [x] `CURRENCY_MISMATCH`.

---

## Phase 5 — Trace and Reproducibility

- [x] Extend trace output for structured explainability.
  - [x] Variable reads.
  - [x] Function calls.
  - [x] Intermediate values.
  - [x] Conditional branch taken.

- [x] Add reproducibility metadata.
  - [x] SEL engine build/version string.
  - [x] Expression string/hash.
  - [x] Schema ID/hash.
  - [x] Function set ID/hash.

- [x] Add replay-oriented examples.

Note: this is not primarily a public migration/versioning system. It is for deterministic replay and auditability of generated or user-written formulas.

---

## Phase 6 — Hardening the Finance/Credit Library

- [x] Review formulas and edge cases.
  - [x] `pmt`.
  - [x] `remainingBalance`.
  - [x] `interestPayment`.
  - [x] `principalPayment`.
  - [x] `apr`.
  - [x] `npv`.
  - [x] `irr`.
  - [x] `effectiveAnnualRate`.

- [x] Review date conventions.
  - [x] `ACT/365`.
  - [x] `ACT/360`.
  - [x] `30/360`.
  - [x] End-of-month behavior.

- [x] Add more finance/credit test vectors.
- [x] Add edge-case tests for zero/negative rates, zero balances, and invalid periods.

---

## Phase 7 — Fuzzing and Simulation Testing

- [x] Add fuzz tests for lexer/parser.
- [x] Add fuzz tests for evaluator with random expressions within limits.
- [x] Add deterministic simulation tests for generated and user-written credit workflows.
- [x] Add invariant tests.
  - [x] Evaluation is deterministic.
  - [x] Decimal math is exact where expected.
  - [x] Money never mixes currencies silently.
  - [x] Resource limits always terminate.

---

## Phase 8 — First Public Release Polish

- [x] Prepare release positioning.
  - [x] Clarify what SEL is and who it is for.
  - [x] Clarify where SEL should and should not be used.
  - [x] Add realistic scenario examples to README.

- [x] Add stability note for first public release.
  - [x] Execution model stability expectations.
  - [x] API/syntax evolution expectations before `v1`.

- [x] Improve getting-started materials.
  - [x] Basic arithmetic example.
  - [x] Schema validation example.
  - [x] Credit decision example.
  - [x] Money calculation example.
  - [x] User-defined function example.
  - [x] Trace/replay example.

- [x] Document known limitations.
  - [x] Not a general-purpose programming language.
  - [x] No loops except collection functions.
  - [x] Static validation is intentionally conservative.
  - [x] No built-in currency conversion.
  - [x] Finance formulas should be validated against applicable policies before production use.

- [x] Add release checklist.
  - [x] Tag version.
  - [x] Add changelog.
  - [x] Run full validation gate.
  - [x] Add Go package examples/docs.

## Phase 9 — Type Annotation Ergonomics

- [x] Add typed variable declarations using `var name: type = expression`.
  - [x] Parse optional variable type annotations.
  - [x] Validate annotated variable types against inferred/schema types.
  - [x] Enforce annotated variable types at runtime.
  - [x] Add docs and examples.
  - [x] Add unit and simulation coverage.

---

## Current Validation Bar

Before considering a task complete:

```bash
gofmt -w *.go finance/*.go finance/calc/*.go sim/*.go
go test ./...
go test -race ./...
diago -target ./... -race -coverage -deps -u1000 -modernize -output /tmp/sel-diago.txt -summary-limit 100
```

Expected result: Diago overall PASS with no findings.

Before a release, additionally run active fuzzing (plain `go test` only replays
the saved corpus; it does not generate new inputs):

```bash
go test -fuzz=FuzzLexerParser -fuzztime=120s -run='^$' .
go test -fuzz=FuzzEvaluateDeterministic -fuzztime=120s -run='^$' ./finance/
```

Expected result: PASS with no new failing inputs written to testdata/fuzz.
