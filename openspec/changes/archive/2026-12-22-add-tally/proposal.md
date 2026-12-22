# Proposal

## Why

The factory's first run ([loom#206](https://github.com/tunnel49/loom/issues/206)) needs a small app
that an agent can add one scenario to. The app here is Python, which is kept out of the codebase.
Task: [loom#331](https://github.com/tunnel49/loom/issues/331).

## What Changes

- A new command, `tally`, reads lines and prints how often each one occurs. It is written in Go
  with the standard library only, so its tests need nothing downloaded.
- **BREAKING**: the Python HTTP server and its tests are removed. `tally` is a new app, not a port.
- `ci` runs the Go tests and validates the specs.

## Capabilities

### New Capabilities
- `tally`: counting the lines of an input, what is printed and when it fails

### Modified Capabilities

## Impact

`app/` and `tests/` go; the command and its logic come in Go. `ci` keeps its workflow and job name,
which the ruleset requires. The callers of Loom's workflows don't change.
