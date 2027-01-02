# Specifications

What loom-e2e's programs do, seen from outside: input, output and exit code, and never how the code is built. Each folder is an
area, named after what the software does there.

- [tally](tally/tally.feature): counting how often each line occurs

The features are Gherkin, in prose. Nothing runs them, so each scenario has an ordinary Go test that names it.

- `Rule` says in a sentence or two, with SHALL, what always holds. Below it is at least one `Scenario`.
- A step is `Given`, `When`, `Then` or `And`, on one line. A longer text goes in a block between backticks below its step.
- The tag `@task_41` names the Task that last changed what a scenario says. A scenario without one is older than the Tasks here.

## How a Task changes them

The artifact `Change` on a Task's issue holds files and nothing between them. Each has its path between backticks on a line of its
own, and a block below it. For a feature, the block has the same form as the feature, with a mark in front of what changes:

- `+` is new, `~` replaces the one with the same name, and `x`, with only the name, takes it away. What isn't mentioned stays.
- Every scenario has a mark. A rule without one only says where its scenarios belong, and then its text is left out.
- A rule with `~` gets a new text, and one with `x` takes its scenarios with it.
- `~ Feature` replaces what stands above the first rule. In a `+ Feature`, which is a whole new one, nothing else has a mark.
- No scenario needs a tag. New and replaced ones get the Task's own.

This one adds a scenario to a rule and brings a new rule:

`````markdown
`dialekt/spec/tally/tally.feature`

````gherkin
Feature: tally

  Rule: Counts each distinct line

    + Scenario: An empty line
      Given the input `warp`, an empty line and `warp`
      When `tally` runs
      Then it prints `2 warp` and, for the empty line, `1 `

  + Rule: Says its version
    With the argument `--version`, `tally` SHALL print its version and count nothing.

    + Scenario: The version
      When `tally` runs with the argument `--version`
      Then it prints one line, which begins with `tally `
````
`````

A file that isn't a feature is given whole. One that goes has an `x` in front of its path and no block.
