# loom-e2e

A small repo for testing Loom's agents. Its app is `tally`, a Go command that counts how often each line
of its input occurs: `printf 'warp\nweft\nwarp\n' | go run ./cmd/tally`.

- `cmd/tally` is thin; the logic is `internal/tally`. `dialekt/spec/` says what it does, and its
  README how that is written.
- Go, standard library only. Run the tests with `go test ./...`.
- `dialekt/` is changed only by what a person approved with a Task, which is there before the work begins. Only the README files
  there are free to change.
- Tests call `tally.Main` in-process, one test per scenario, with the scenario's name in a comment above it.
- The repo and its logs are public: no secrets or private data.
