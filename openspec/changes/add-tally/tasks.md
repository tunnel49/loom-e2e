# Tasks

## 1. Behaviour (one test per scenario, in this order; `go test ./...`)

- [x] 1.1 Scenario "Empty input"
- [x] 1.2 Scenario "Repeated lines are counted together"
- [x] 1.3 Scenario "The last line has no line ending"
- [ ] 1.4 Scenario "Different counts"
- [ ] 1.5 Scenario "Equal counts"
- [ ] 1.6 Scenario "An argument is given"
- [ ] 1.7 Scenario "The input can't be read"
- [ ] 1.8 Scenario "The output can't be written"

## 2. The repository

- [ ] 2.1 No Python is left: `git grep -il python` finds only this change's own text
- [ ] 2.2 `ci` runs the Go tests and validates the specs
- [ ] 2.3 CLAUDE.md describes the Go app and how to change it
