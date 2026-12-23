# tally Specification

## Purpose

Count how often each line occurs in a text, as a small command that reads standard input and
prints the counts on standard output.

## Requirements

### Requirement: Counts each distinct line
`tally` SHALL print one line per distinct input line: how often it occurs, a space, and the line
itself unchanged.

#### Scenario: Repeated lines are counted together
- **GIVEN** the input:
  ```
  warp
  weft
  warp
  ```
- **WHEN** `tally` runs
- **THEN** it prints:
  ```
  2 warp
  1 weft
  ```
- **AND** it exits with `0`

#### Scenario: The last line has no line ending
- **GIVEN** the input `warp`, a line ending and `warp` with no line ending
- **WHEN** `tally` runs
- **THEN** it prints:
  ```
  2 warp
  ```

#### Scenario: Empty input
- **GIVEN** an empty input
- **WHEN** `tally` runs
- **THEN** it prints nothing
- **AND** it exits with `0`

### Requirement: Most frequent first
`tally` SHALL print the lines that occur most often first, and lines that occur equally often in
byte order.

#### Scenario: Different counts
- **GIVEN** the input:
  ```
  reed
  weft
  weft
  ```
- **WHEN** `tally` runs
- **THEN** it prints:
  ```
  2 weft
  1 reed
  ```

#### Scenario: Equal counts
- **GIVEN** the input:
  ```
  weft
  reed
  warp
  ```
- **WHEN** `tally` runs
- **THEN** it prints:
  ```
  1 reed
  1 warp
  1 weft
  ```

### Requirement: Fails with a message
When `tally` can't do what was asked, it SHALL say why on standard error and exit with a code
other than `0`.

#### Scenario: An argument is given
- **WHEN** `tally` runs with the argument `--loud`
- **THEN** it prints no counts
- **AND** standard error names `--loud`
- **AND** it exits with `2`

#### Scenario: The input can't be read
- **GIVEN** an input that fails with `disk on fire` after its first line
- **WHEN** `tally` runs
- **THEN** it prints no counts
- **AND** standard error holds `disk on fire`
- **AND** it exits with `1`

#### Scenario: The output can't be written
- **GIVEN** the input `warp` and an output that fails with `no space left`
- **WHEN** `tally` runs
- **THEN** standard error holds `no space left`
- **AND** it exits with `1`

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
