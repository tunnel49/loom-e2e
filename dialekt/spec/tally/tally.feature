Feature: tally
  Count how often each line occurs in a text, as a small command that reads standard input and
  prints the counts on standard output.

  Rule: Counts each distinct line
    `tally` SHALL print one line per distinct input line: how often it occurs, a space, and the line
    itself unchanged.

    Scenario: Repeated lines are counted together
      Given the input:
      ```
      warp
      weft
      warp
      ```
      When `tally` runs
      Then it prints:
      ```
      2 warp
      1 weft
      ```
      And it exits with `0`

    Scenario: The last line has no line ending
      Given the input `warp`, a line ending and `warp` with no line ending
      When `tally` runs
      Then it prints:
      ```
      2 warp
      ```

    Scenario: Empty input
      Given an empty input
      When `tally` runs
      Then it prints nothing
      And it exits with `0`

  Rule: Most frequent first
    `tally` SHALL print the lines that occur most often first, and lines that occur equally often in
    byte order.

    Scenario: Different counts
      Given the input:
      ```
      reed
      weft
      weft
      ```
      When `tally` runs
      Then it prints:
      ```
      2 weft
      1 reed
      ```

    Scenario: Equal counts
      Given the input:
      ```
      weft
      reed
      warp
      ```
      When `tally` runs
      Then it prints:
      ```
      1 reed
      1 warp
      1 weft
      ```

  Rule: Fails with a message
    When `tally` can't do what was asked, it SHALL say why on standard error and exit with a code
    other than `0`.

    Scenario: An argument is given
      When `tally` runs with the argument `--loud`
      Then it prints no counts
      And standard error names `--loud`
      And it exits with `2`

    Scenario: The input can't be read
      Given an input that fails with `disk on fire` after its first line
      When `tally` runs
      Then it prints no counts
      And standard error holds `disk on fire`
      And it exits with `1`

    Scenario: The output can't be written
      Given the input `warp` and an output that fails with `no space left`
      When `tally` runs
      Then standard error holds `no space left`
      And it exits with `1`

  Rule: Prints only as many lines as asked for
    With the arguments `--top` and a number, `tally` SHALL print only that many lines: the first ones of what
    it prints without them.

    @task_41
    Scenario: Only the most frequent lines
      Given the input:
      ```
      reed
      weft
      warp
      weft
      warp
      warp
      ```
      When `tally` runs with the arguments `--top` and `2`
      Then it prints:
      ```
      3 warp
      2 weft
      ```
      And it exits with `0`

  Rule: Prints only lines that occur often enough
    With the arguments `--min` and a number, `tally` SHALL print only the lines that occur at least that many
    times.

    @task_45
    Scenario: Only lines that occur often enough
      Given the input:
      ```
      reed
      weft
      warp
      weft
      warp
      warp
      ```
      When `tally` runs with the arguments `--min` and `2`
      Then it prints:
      ```
      3 warp
      2 weft
      ```
      And it exits with `0`
