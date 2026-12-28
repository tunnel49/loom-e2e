@FACTORY.md

# Working on loom-e2e outside the factory

The lines above are all that the factory's own agents get. What follows is for everyone else.

- The repo is throwaway.
- The spec is changed through an OpenSpec change in `openspec/changes/`
  (loom's `scripts/openspec.sh validate --all --strict`, run from here, is the check in ci).
- PRs follow Loom's conventions: https://github.com/tunnel49/loom/blob/main/docs/conventions.md
