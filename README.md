# daxgo

This repository contains an **open-source, from-scratch interpreter** for a **practical subset of DAX** (Data Analysis Expressions),
implemented in **Go** with **WASM** (WebAssembly) in mind.

> Note: Full DAX is *huge* (data model semantics, relationships, advanced filter propagation, query plans, etc.).
> This project intentionally implements a **well-defined subset** that is enough for many demos, prototypes, embedded analytics,
> and educational use.

## Implemented language subset

### Literals & operators
- Numbers (`123`, `12.34`)
- Strings (`"hello"`) with `""` escaping
- Booleans (`TRUE`, `FALSE`)
- Blank (`BLANK()`)
- Arithmetic: `+ - * /`
- Comparisons: `= <> < <= > >=`
- Boolean: `&& || !`
- Parentheses

### References
- Column: `Table[Column]`
- Measure: `[Measure]` (identifier only in this subset)

### Functions (subset)
- `SUM(column)`
- `AVERAGE(column)`
- `MIN(column)`, `MAX(column)`
- `COUNTROWS(table)`
- `DISTINCTCOUNT(column)`
- `IF(cond, then, else)`
- `DIVIDE(n, d, alt)`
- `FILTER(table, predicate)`
- `ALL(table)`
- `SUMX(table, expr)`
- `CALCULATE(expr, filter1, filter2, ...)`

Filter arguments to `CALCULATE` support:
- `ALL(Table)`
- `FILTER(Table, predicate)`
- `Table[Column] = <scalar>` (and other comparisons)

## Quick start (CLI)

```bash
go run ./cmd/daxrepl
```

Then type:
```text
> MODEL sample
> EVAL SUM(Sales[Amount])
> EVAL CALCULATE(SUM(Sales[Amount]), Sales[Category] = "B")
```

## WASM build

### Go (standard)
```bash
GOOS=js GOARCH=wasm go build -o dist/daxgo.wasm ./wasm
```
