## Why

`tally --top N` is on main (#43), built from the scenario in #41, but the spec doesn't say so. The step
that built it can't change specs.

## What Changes

- The spec says what `tally` does with the arguments `--top` and a number, with the scenario from #41.
- No code changes: the test for the scenario came with #43.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tally`: prints only the most frequent lines when asked to.

## Impact

`openspec/specs/tally/spec.md`.
