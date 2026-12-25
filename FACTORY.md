# loom-e2e

A small repo for testing Loom's agents. Its app is `tally`, a Go command that counts how often each line
of its input occurs: `printf 'warp\nweft\nwarp\n' | go run ./cmd/tally`.

- `cmd/tally` is thin; the logic is `internal/tally`. `openspec/specs/tally/spec.md` says what it does.
- Go, standard library only. Run the tests with `go test ./...`.
- Tests call `tally.Main` in-process, one test per scenario, with the scenario's name in a comment above it.
- The repo and its logs are public: no secrets or private data.
- A line to try review threads on.
