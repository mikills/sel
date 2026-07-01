# Changelog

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
