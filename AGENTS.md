# AGENTS.md

## Project overview

Bluefin CLI is a Go command-line application for shell configuration, package
installation, and desktop customization. Cobra provides the command tree. The
interactive interface is a persistent Bubble Tea v2 application.

The repository produces two binaries from the same source:

- `bluefin-cli`, the standard build;
- `bluefin-cli-plus`, built with `-tags extra` to include wallpapers, fonts,
  sunset automation, and the complete interactive menu.

## Architecture

- `cmd/` defines Cobra commands and assembles TUI destinations. Keep argument
  parsing and command wiring here; place reusable behavior under `internal/`.
- `internal/shell/` manages the shell experience for Bash, Zsh, Fish, ash,
  Nushell, and PowerShell. The user-facing command is wired in `cmd/shell.go`.
  `shells.go` holds the registry of managed shells: one entry per shell with
  its rc path, init line and syntax flavor. Add a shell there rather than in
  the functions that read it. Installation backends are separate from
  rendering: `installers.go` holds the shared entry points and the Homebrew
  path, `windows_tools.go` the winget/PowerShell path, `install_alpine.go` the
  coldbrew/apk path, and `shell.go` keeps only enablement, init rendering and
  status. Do not name a new file with a `_windows`/`_linux`/`_darwin` suffix
  unless you mean the GOOS build constraint that comes with it.
- `internal/pkgmanager/` holds the package-manager adapters shared by
  `internal/shell/` and `internal/install/`: `alpine.go` (coldbrew/apk) and
  `winget.go` (finding winget, the installed check, installing through
  `gsudo`). Package installs and installed checks go through these from both
  menus, so a fix to a backend goes here and reaches both.
- `internal/install/` handles packages, bundles, and wallpaper collections.
  Brewfiles and wallpaper metadata are embedded from
  `internal/install/resources/`; update them with `just update-resources`, which
  also rewrites `resources/PROVENANCE.json`. That manifest pins each embedded
  file to an upstream commit and a digest, and `provenance_test.go` fails if the
  tree and the manifest disagree -- so do not hand-edit an embedded resource.
- `internal/tui/app/` implements the persistent screen stack, shared header and
  footer, command palette, and runners for external or streaming operations.
  Each command or menu module registers its own palette actions; `cmd/menu.go`
  composes navigation but does not own the registry.
- `internal/config/`, `internal/profile/`, and `internal/update/` own persisted
  configuration, portable profiles, and checksum-verified self-update.
  `docs/commands/` holds the generated command reference for both standard and
  plus builds. Regenerate it from the extra variant (the superset) after changing
  commands or flags:
  `go build -tags extra -o bluefin-cli . && ./bluefin-cli docs --dest ./docs/commands`.

## Development workflow

The module needs Go 1.26.7 or later -- the `go` directive in `go.mod` is the
source of truth for this number. CI now runs Go 1.27.

```bash
just build                    # build standard and plus binaries
go test ./...                 # run the local test suite
go test -tags extra -race ./... # exercise the CI build tag with race checks
just test                     # run the containerized integration suite
go build -tags extra -o bluefin-cli .
./bluefin-cli docs --dest ./docs/commands
```

Use `just --list` for the complete recipe list. Podman is required by the
container-based recipes.

Three shell suites sit under `scripts/`, and they check different things:
`tui-smoke.sh` asserts what appears on screen, `tui-state.sh` asserts what
lands in config files, and `shell-experience.sh` starts each supported shell
and asserts the experience the init script produces -- the aliases, the
prompt, PATH, and that startup stays silent. Run it with
`scripts/shell-experience.sh <binary> [shell ...]`; it covers bash, zsh, ash,
dash, fish, nushell and pwsh, and skips any shell that is not installed, so it
is useful locally with only bash. `shell-experience.ps1` runs the PowerShell
half on Windows, where shell.ps1's executable lookup probes paths that exist
nowhere else.

Two scoping rules have already cost this repo silent breakage, and both are
easy to reintroduce: nushell's `alias` is parse-time, so one written inside an
`if` is scoped away (hence the generated aliases in `nu_aliases.go`), and
PowerShell scopes a `function` declared inside a function to its parent, so
the user-facing ones in `shell.ps1` must be `global:`.

## Change guidelines

- Put shared behavior in the relevant `internal/` package, and keep the
  functions for each Cobra command small.
- Test both the standard and `extra` build-tag paths after a change to a
  conditional feature. Stubs for the standard build live in `cmd/extra_stubs.go`.
- Add TUI destinations as `app.Screen` implementations or registered
  `app.Action` values. Use the existing runner/external-process bridge for
  commands that must temporarily own the terminal.
- Do not edit the generated command pages by hand. Change the Cobra definition and
  regenerate the pages from the extra variant with the command under
  Architecture. CI fails if a regeneration makes a diff.
- Update the embedded package data with `just update-resources`. Do not add a
  runtime download for a resource that must ship in the binary.

## Working alongside Hive

This repository is worked by Hive, an automated agent fleet that claims
issues labelled `stage/010-actionable` + `approved-direction`. If you are
an agent that is not Hive, feed and unblock that pipeline rather than
running a parallel one. Canonical guidance:
<https://github.com/tuna-os/.github/blob/main/AGENTS.md#working-alongside-hive>

- Don't implement or open a PR covering a `stage/010-actionable` +
  `approved-direction` issue unless James explicitly directs you to;
  skip anything with a live `hive:claim`, `stage/020-claimed`, or
  `stage/030-pr-in-progress`.
- Shape Hive-ready issues (problem, evidence, scope, acceptance
  checklist) instead of writing parallel PRs, and never add
  `approved-direction` to your own filings — that is a human signal.
- An open PR covering an issue locks Hive out of it
  (`stage/040-covered-by-pr`), even if red or abandoned: land promptly
  or close it and release the issue. Resolve review threads promptly.
- Be CI-light: never re-run a full suite to check greenness (cancelled
  ≠ failed), don't push no-op branch updates, batch related changes.
- Label honestly (`epic` is never-claim; `stage/045-needs-decision`
  parks for a maintainer ruling) and don't strip Hive's `stage/*`,
  `agent/*`, or `hive/*` labels.
- Security-sensitive work (auth, crypto, canonicalisation,
  account-recovery, sec-check findings) stays human-gated: shape the
  issue, flag the risk, and stop.
