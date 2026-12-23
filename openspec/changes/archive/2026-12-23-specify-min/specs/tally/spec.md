## ADDED Requirements

### Requirement: Prints only lines that occur often enough
With the arguments `--min` and a number, `tally` SHALL print only the lines that occur at least that many
times.

#### Scenario: Only lines that occur often enough
- **GIVEN** the input:
  ```
  reed
  weft
  warp
  weft
  warp
  warp
  ```
- **WHEN** `tally` runs with the arguments `--min` and `2`
- **THEN** it prints:
  ```
  3 warp
  2 weft
  ```
- **AND** it exits with `0`
