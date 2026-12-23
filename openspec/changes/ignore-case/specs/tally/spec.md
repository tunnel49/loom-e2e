## ADDED Requirements

### Requirement: Counts without regard to case
With the argument `--ignore-case`, `tally` SHALL count lines that differ only in upper and lower case as one
line, and print it as it was spelt first in the input.

#### Scenario: Lines that differ in case
- **GIVEN** the input:
  ```
  weft
  Warp
  warp
  WARP
  ```
- **WHEN** `tally` runs with the argument `--ignore-case`
- **THEN** it prints:
  ```
  3 Warp
  1 weft
  ```
- **AND** it exits with `0`

#### Scenario: Joined counts and `--min`
- **GIVEN** the input:
  ```
  Reed
  weft
  reed
  ```
- **WHEN** `tally` runs with the arguments `--ignore-case`, `--min` and `2`
- **THEN** it prints:
  ```
  2 Reed
  ```
- **AND** it exits with `0`
