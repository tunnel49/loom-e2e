## Why

In a list typed by hand the same word is spelt `Warp` in one place and `warp` in another. `tally` counts
them apart, so the most frequent line isn't the first one.

## What Changes

- With `--ignore-case`, `tally` counts lines that differ only in case as one.
- Without it, nothing changes.
- It works together with `--top` and `--min`, which see the joined counts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tally`: adds "Counts without regard to case".

## Impact

- `internal/tally`. Standard library only.
- The code comes in the pull request that closes [#49](https://github.com/tunnel49/loom-e2e/issues/49). The
  change is archived after it.
