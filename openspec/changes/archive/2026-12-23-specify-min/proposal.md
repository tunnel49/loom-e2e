## Why

`tally --min N` is on main (#46), built from the scenario in #45, but the spec doesn't say so. The step
that built it can't change specs.

## What Changes

- The spec says what `tally` does with the arguments `--min` and a number, with the scenario from #45.
- No code changes: the test for the scenario came with #46.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tally`: prints only the lines that occur often enough when asked to.

## Impact

`openspec/specs/tally/spec.md`.
