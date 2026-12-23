@FACTORY.md

# Working on loom-e2e outside the factory

The lines above are all that the factory's own agents get. What follows is for everyone else.

- The repo is throwaway.
- The spec is changed through an OpenSpec change in `openspec/changes/`
  (`npx -y @fission-ai/openspec@2.3.0`; `validate --all --strict` runs in ci).
- PRs follow Loom's conventions: https://github.com/tunnel49/loom/blob/main/docs/conventions.md
