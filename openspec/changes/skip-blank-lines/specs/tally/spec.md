## ADDED Requirements

### Requirement: Blank lines can be left out
With `-skip-blank`, `tally` SHALL count no line that is empty.

#### Scenario: A blank line between two others
- **WHEN** the input is `warp`, an empty line and `warp`, and `-skip-blank` is given
- **THEN** the output is `2 warp` alone
