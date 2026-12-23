## ADDED Requirements

### Requirement: Prints only as many lines as asked for
With the arguments `--top` and a number, `tally` SHALL print only that many lines: the first ones of what
it prints without them.

#### Scenario: Only the most frequent lines
- **GIVEN** the input:
  ```
  reed
  weft
  warp
  weft
  warp
  warp
  ```
- **WHEN** `tally` runs with the arguments `--top` and `2`
- **THEN** it prints:
  ```
  3 warp
  2 weft
  ```
- **AND** it exits with `0`
