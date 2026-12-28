# AGENTS.md — plugin-console

Standalone plugin repo owning the `charly console` command (`subcommand:console`). The plugin is the
Go module `github.com/opencharly/plugin-console` at the repository root, and the root `charly.yml` is
its plugin candy (D-PLUG-1).

Canonical files:

- `charly.yml` — the `plugin-console:` plugin candy (`module:`, `provide:`) and the
  `console` skill node.
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row.
- `command.go` — the call of core's `console` method.
- `schema/console.cue` — `#ConsoleArg` (the arguments) and `#ConsoleSubcommand` (the command row, D-CLI-8).
- `params/cue_types_gen.go` — generated from the schema; never edited by hand.
- `.agents/skills/console/SKILL.md` — the `charly console` reference.
- `README.md` — user overview only.

## Load these skills first (C0)

- `/charly-automation:console` — the command.
- `/charly-internals:plugin` — the plugin authoring reference. Load before touching the server or the
  manifest.
- `/charly-internals:git-workflow` — before any git or PR action.

## Build / validate / test

- `charly candy params plugin-console` regenerates `params/` from `schema/console.cue`; run it after
  any change of the schema, and commit the result.
- `go build ./...` and `go test ./...` at the repo root.
- `charly box validate` at the repo root.
- Before a push, run all of the above and `golangci-lint run ./...` on the committed tree, with a
  `charly` built from a checkout of core (`go build -ldflags "-X main.BuildCalVer=<CalVer>" ./charly`),
  never an installed one. A compile alone proves nothing.
- A change of behaviour is run live with `charly console` on a disposable deployment, with
  `CHARLY_REPO_OVERRIDE=github.com/opencharly/plugin-console=<checkout>`.
- The merge gate is the org-wide `charly/pr-validator` (`validate / validate`); this repo has no
  per-repo gate.

## Adding an argument

Add the field with its comment to `#ConsoleArg`, regenerate `params/`, pass it on in `command.go`, and say
what it does in the skill and the README. What the driver is told is `#NodeRequest` of `spec`: a word
that must reach the driver starts with a change of `DESIGN.cue` and `spec`, not here.

## Landing

PR-only. The rulebook is `AGENTS.md` in `opencharly/opencharly`; this file only adds what is this
repo's.
