# loom-e2e

Throwaway repo for testing Loom's agents. Its app is `tally`, a small Go command that counts how
often each line of its input occurs: `printf 'warp\nweft\nwarp\n' | go run ./cmd/tally`.

- Go, standard library only, so the tests need nothing downloaded. Run them with `go test ./...`.
- Behaviour is defined in `openspec/specs/tally/spec.md`. A change in behaviour changes the spec
  too, through an OpenSpec change in `openspec/changes/`
  (`npx -y @fission-ai/openspec@2.3.0`; `validate --all --strict` runs in ci).
- `cmd/tally` is thin; the logic is `internal/tally`. Its tests call `tally.Main` in-process, one
  test per scenario, with the scenario's name in a comment above it.
- PRs follow Loom's conventions: https://github.com/tunnel49/loom/blob/main/docs/conventions.md
