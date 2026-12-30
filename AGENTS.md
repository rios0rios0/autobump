# AGENTS.md

This file provides guidance to AI coding agents (Claude Code, Codex, Cursor, GitHub Copilot) when working with code in this repository.

## What This Project Does

AutoBump is a Go CLI tool that automates the release process: it reads `CHANGELOG.md`, calculates the next semantic version, updates the language's version files, commits, pushes, and creates PRs/MRs on GitHub, GitLab, or Azure DevOps. `configs/autobump.yaml` is the source of truth for which files each language bumps. Go and Terraform release through git tags; a Go API documented with Swagger/OpenAPI also gets its `@version` annotation and generated `docs.go`/`swagger.*`/`openapi.*` bumped when present. Version files are content-filtered: a globbed file only counts when one of its regex patterns matches its content.

Version files that need more than regex substitution are entries in `versionFileHooks` (`internal/domain/commands/version_file_hooks.go`), keyed by base name: `pom.xml` masks its `<parent>` block so the first `<version>` match is the project's own, and `pubspec.yaml` goes through `langforge`'s `dart.BumpBuildNumber` so the Flutter build number increases (`1.2.3+7` → `1.3.0+8`). Add the next exception as a map entry, not as a branch in `applyVersionPatterns`.

## Build & Development Commands

```bash
make build          # Compile to bin/autobump (stripped)
make debug          # Compile with debug symbols
make run            # go run ./cmd/autobump
make install        # Build and copy to ~/.local/bin/autobump
make lint           # golangci-lint (always use this, never call golangci-lint directly)
make test           # Full test suite via pipeline scripts
make sast           # Security analysis (CodeQL, Semgrep, Hadolint, ShellCheck, Gitleaks)
```

Run a single test during development:
```bash
go test -run "TestDetectProjectLanguage" ./internal/domain/commands/
```

`lint`, `test` and `sast` come from the shared [rios0rios0/pipelines](https://github.com/rios0rios0/pipelines)
makefiles, which `Makefile` includes from `$(SCRIPTS_DIR)` (default
`~/Development/github.com/rios0rios0/pipelines`); without that checkout those targets do not exist.

Unit tests carry **no build tag**, so plain `go test ./...` runs them; the shared pipeline's
phase 1 (`-tags test,unit`) still runs every one, and phase 2 (`-tags integration`) selects
only packages where the tag makes a test file appear. Do not add `//go:build unit`. Reserve
`//go:build integration` for tests that need real infrastructure; this repository has none today.

A test that cannot run in parallel says so in a comment above it — "is deliberately not
parallel: it mutates package-level globals", or `t.Setenv`, which the runtime forbids in a
parallel test. Do not add `t.Parallel()` to one of those without reading why it is absent.

## Architecture

Clean Architecture with Hexagonal (Ports & Adapters) design using `go.uber.org/dig` for dependency injection.

- **`cmd/autobump/`** — Entry point (`main.go`) and DI wiring (`dig.go`)
- **`internal/domain/`** — Business logic and contracts (no framework dependencies)
  - `commands/` — Core use cases in `service.go` (`ProcessRepo`, `IterateProjects`, `DiscoverAndProcess`, `DetectProjectLanguage`) plus `VersionCommand` and `SelfUpdateCommand`
  - `entities/` — Domain types: `GlobalConfig`, `ProjectConfig`, `LanguageConfig`, `Controller` interface, plus `config_layers.go` (the layering engine)
- **`internal/infrastructure/`** — Implementations
  - `controllers/` — Cobra CLI handlers: `RootController` (single-repo, backs `autobump .`), `RunController` (batch + discover engine)
  - `repositories/` — Git provider adapters wrapping `gitforge`'s `ProviderRegistry`
- **`internal/support/`** — Shared utilities (file I/O, HTTP, URL helpers)
- **`test/domain/entitybuilders/`** — testkit-based Builder pattern for test data

Dependencies always point inward: infrastructure → domain, never the reverse.

### Key External Libraries

- **`gitforge`** (`github.com/rios0rios0/gitforge/v4`) — Git provider adapters, changelog processing, PR creation, and the credential chain (`pkg/credentials`) that supplies the API token when none is configured
- **`langforge`** (`github.com/rios0rios0/langforge`) — Language detection via marker files
- **`cliforge`** (`github.com/rios0rios0/cliforge`) — CLI framework: self-update, version commands, startup update checks
- **`testkit`** (`github.com/rios0rios0/testkit`) — Test builder base classes

### CLI Modes

| Command                          | Controller        | Use Case                                                    |
|----------------------------------|-------------------|-------------------------------------------------------------|
| `autobump .` or `autobump <path>` | `RootController`  | Process a single repository (the `local` subcommand is a hidden deprecated alias) |
| `autobump run`                   | `RunController`        | Process repos from config (auto-detects batch vs discover) |
| `autobump version`               | `VersionController`    | Print the build-time version                               |
| `autobump self-update`           | `SelfUpdateController` | Download and install the latest release from GitHub, verified by its checksums and, with `gh`, its build provenance (`selfUpdateAttestation`, `AUTOBUMP_ATTESTATION`) |

The `run` command auto-detects the mode: if the config has a `providers` section, it discovers repos via APIs; if it has a `projects` section, it iterates the static list. Both can run together.

A failure is the exit status. `Controller.Execute` returns the command's error, and `main` logs it
and exits 1; `silenceRunFailure` keeps cobra from printing the usage text or a second copy of an
error that arrives after the command line was validated. `IterateProjects` and
`DiscoverAndProcess` never stop at a failed repository: they return every failure joined, each
prefixed with what failed, and `RunController.Execute` returns them under `ErrRunFailed` as the
run's final summary. Keep the log lines `Failed to initialize provider`, `Failed to discover repos
in` and `Discovery complete: N repos processed, M errors` as they are: the scheduled workflow in
rios0rios0/autobump-automation parses them.

## Testing Conventions

- BDD structure with `// given`, `// when`, `// then` comment blocks
- Test names: `t.Run("should ... when ...", ...)` format
- Unit tests call `t.Parallel()` at both the parent and subtest level (exceptions: see above)
- Assertions via `testify/assert` and `testify/require`
- Test data via Builder pattern in `test/domain/entitybuilders/`
- White-box testing via `export_test.go` files that expose unexported functions

## Configuration

Configuration is **layered**; each layer overrides only the keys its document declares:
built-in defaults (`configs/autobump.yaml`, embedded via `go:embed` in `configs/embed.go`) ->
published defaults (the same file fetched from `main`, best effort) -> the operator's file
(`-c`, else `~/` or `~/.config/`) -> the repository's own `.autobump.yaml`.
`internal/domain/entities/config_layers.go` is the engine; `configLoader` in
`internal/infrastructure/controllers/config_helpers.go` assembles the first three, and
`loadProjectConfigOverrides` (`service.go`) applies the fourth after the clone. The embedded
defaults and the operator's file decode strictly; the fetched and project layers do not.
Credentials are resolved once, by `FinalizeGlobalConfig` over the *folded* configuration, never
per layer.

The trust rules below are security boundaries. The reasoning lives in the doc comments of the
functions named; read it before changing one.

- Only the operator's layer is `ScopeOperator`. The others decode through `RestrictedConfig`,
  which has **no field** for `providers`, `projects`, any credential, or `bump_branch_prefix`.
  The schema is the enforcement; never add one. `operatorOnlyKeys` only reports what was ignored.
- `${ENV_VAR}` expansion reads the operator's environment, so `FinalizeGlobalConfig` applies
  it to operator-only keys alone (`providers[].token` and the three top-level access tokens).
  Never expand a key a restricted layer can set, nor a passphrase (`gpg_key_passphrase`,
  `ssh_key_passphrase`: free text that may contain `${...}`).
- `handleTokenFile` reads a path only when `os.Stat` accepts it, and no log line there may carry
  a value it did not read as a path, since that value may be the passphrase (`pathErrorCause`).
- `cleanup_stale_branches` may be switched **off** by a restricted layer, never on
  (`acceptSwitchOff`): an enable would arrive after `applySkipCleanupFlag` and override
  `--skip-cleanup`.
- `refresh` is judged by `acceptRefresh`: off is honoured from any layer; on only from the
  repository's own file (`LayerProjectConfig`), never from `LayerPublishedDefaults`.
- The operator's veto is **not** the layer order: the project layer folds after the operator's.
  `resolveRefreshVeto` records an explicit operator `refresh: false` (from the document's keys,
  not the decoded pointer), and both `acceptRefresh` and `applyToProject` refuse a project
  enable against it. An omitted key is not a veto.
- `bump_branch_prefix` is operator-only *and* validated by `ValidateBumpBranchPrefix`, because
  cleanup deletes what it matches. `filterStaleBumpBranches` selects only the prefix followed by
  a version `createBumpBranch` produces (`bumpBranchVersionRegex`), never the default branch; a
  prefix match alone is not ownership.
- A token the credential fallback finds goes to the forge **API** alone. `collectTokens` and
  `collectAuthMethods` (clone, push, branch listing and deletion) must never include it:
  gitforge matches a forge by a substring of the remote URL, and an HTTP(S) push sends Basic
  auth to the remote's own host, so a lookalike host would receive the operator's `gh` token.
  `TestForgeAPICallsUseCredentialFallback` pins it.
- `CI_JOB_TOKEN` goes only to destinations on the job's own GitLab server
  (`gitLabCIJobTokenFor`, using `GlobalConfig.GitLabCIServerHost` from the reader `main.go`
  installs with `entities.SetGitLabCIServerHostReader`; `TestInstallGitLabCIServerHostReader`
  pins the wiring). An unknown server, including no reader installed, withholds it everywhere.

The forge API calls (`openPullRequest`, `checkPullRequestExists`, `resolveCleanupProvider`) take
their token from `resolveAPIToken` (`api_token.go`): the configured token first, and only when
the configuration holds none for the forge, `RepoContext.CredentialFallback` (gitforge's
`NewDefaultCredentialResolver()`, installed in `main.go` through `SetCredentialFallback`). Log a
fallback credential's `Source`, never its `Token`. The package default is nil, so tests never
run gh or az: set `CredentialFallback` on the context to gitforge's
`doubles.CredentialResolverStub`, or call `SetCredentialFallback` (and reset it) in a test that
goes through `ProcessRepo`.

Pushes run on go-git's **pure-Go** SSH client: `collectSSHAuthMethods` can only use a key file
or a Unix socket it can dial, and `core.sshCommand` or an `ssh` wrapper on `PATH` is never run
(commit signing does shell out to `gpg.ssh.program`). `ssh_diagnostics.go` explains push
failures; `originPushURL` mirrors gitforge's unexported `originPushTarget`. The SSH client
configuration (ssh_config aliases, known_hosts discovery, agent auth) lives in **gitforge**
(`pkg/git/infrastructure`, `ssh_*.go`), shared with autoupdate and installed once in `main.go`
by `gitInfra.InstallSSHTransportWith`: change that behaviour in gitforge, not here. Give every
SSH auth method `KnownHostsCallback`, because the transport reads the host key types it pins
from the same files.

Versioning modes: `semver` (default), `fork-dot`, `fork-dash` (`fork_version.go`). Fork modes
increment only the trailing fork digit (`3.3.0.16` → `3.3.0.17`), skip the refresh, and rewrite
only the `version_files` the repository's own `.autobump.yaml` declares
(`ProjectConfig.DeclaredVersionFiles`, `configuredVersionFiles`). `getVersionFiles` applies that
rule for every caller, so the files a release rewrites, stages and names in its PR are the same.

A repository's own `.autobump.yaml` may set `refresh`, `changelog_path`, `versioning`,
`detect_chlog`, `cleanup_stale_branches`, `exclude_forks`, `exclude_archived`, `languages`,
`skip` and `reason`, and wins over the operator's `projects[]` entry (`ApplyProjectLayer`). The
entry pass reads what *that document* declared, not the folded result, so a global default never
overwrites the entry written beside it. `skip` is the one key only the project layer may set;
`ProcessRepo` calls `honourSkipRequest` right after `loadProjectConfigOverrides`, before any
changelog, cleanup, branch, commit, push or PR, in every mode.

## Release Pipeline

- **Refresh** (opt-in): recipes in `refresh_recipes.go`, run by `refresh_commands.go`.
  **AutoBump owns the argv**: recipes are compile-time constants, and configuration only says
  *whether* to run. Only `typescript`/`javascript`/`node` have recipes; `nodeMarkers` is ordered
  (`packageManager` before lockfiles); Yarn Classic is skipped. Keep every resolution-only flag,
  including `--ignore-pnpmfile` and `YARN_IGNORE_PATH=1`, which block repository-supplied
  JavaScript that `--ignore-scripts` does not reach. A missing package manager aborts that
  repository's release (`ErrRefreshManagerMissing`) instead of skipping.
- **Changelog reads** all go through `readChangelogLines` (`service.go`), which splices chlog
  fragments and then runs `entities.NormalizeUnreleasedSection` (`changelog_normalize.go`,
  `[Unreleased]` only, idempotent). Put new changelog rules there so chlog fragments and fork
  mode get them. Heading repair matters: the renderer buckets by the exact string `### Added`.
- **chlog** (`chlog.go`): re-implemented, not imported (command-only module). Consumed fragments
  are deleted and staged with the `.gitkeep` from `KeepChlogUnreleasedDirectory`, so chlog
  detection survives. `ChlogFragment.Breaking` goes through
  `entities.NormalizeBreakingChangeMarker`, never a prepend. A pending `.changes/v*.md` aborts
  with `ErrChlogPendingVersionFiles`.
- **Entries are single lines; released history is never rewritten.** The normaliser folds
  everything under a bullet in `[Unreleased]` onto its line before any other rule, because
  gitforge counts, deduplicates and reclassifies every line on its own. `UnreleasedBounds` ends
  the section; `releaseChangelog` sorts only the section the release wrote and holds the
  trailing link block (`ChangelogFooterStart`) back from gitforge. **Never hand-wrap a
  `CHANGELOG.md` entry or a chlog fragment body, nor nest a list or a code block under one**;
  write each as one line.
- **Go module major versions** (`go_module_path.go`): `prepareGoModulePathChange` runs first in
  `updateChangelogAndVersionFiles`, only for repositories with a `vX.Y.Z` tag. It touches
  tracked files only and never the changelog or chlog directory. The repair note is merged in
  `updateChangelogFile`, not at `readChangelogLines`, so an AutoBump-written entry never
  triggers a release.
- **Workspace** (`workspace.go`): `ProcessRepo` defers `removeWorkspace` *before* checking the
  clone's error, so every outcome removes it. `refreshCacheVariables` moves caches only (never
  `YARN_CACHE_FOLDER` or `npm_config_store_dir`); a new recipe adds its cache variables there.
  `CleanupStaleWorkspaces` deletes only names `isWorkspaceName` accepts; never widen it to a glob.
- **Missing changelog**: in AutoBump's own clone, `proposeInitialChangelog` opens a PR from
  `initialChangelogBranch` (outside the bump prefix) and never commits to the starting branch;
  `autobump .` commits it in place (`commitInitialChangelogInPlace`).
- **Stale branch cleanup** (`cleanup.go`): runs before `createBumpBranch`, only when a bump is
  needed, and is best-effort and opt-out. `entities.ResolveBumpBranchPrefix` drives both
  creation and cleanup. `removeStaleBumpBranch` deletes the branch *before* closing its PR/MR,
  and closes nothing when the deletion is refused; side effects come in through
  `staleBranchActions` so the order is testable without a forge.

<!-- chlog:start -->
## Changelog (chlog) — MANDATORY

If the repository you are working in uses chlog (a `.chlog.yaml` or `.chlog.yml`
config file, or a `.changes/` directory, exists at the project root), the
following is binding and ALWAYS applies: whenever you make ANY change, you MUST
create a changelog fragment as part of the same change — automatically, without
being asked, before committing.

- Do NOT edit CHANGELOG.md directly; it is generated from fragments.
- Create the fragment with:
  `chlog new --kind <Kind> --body '<past-tense description>'`
- Write an apostrophe inside the single-quoted body as `'\''`.
- Valid kinds: Added, Changed, Deprecated, Removed, Fixed, Security
- Choose the kind that best matches the change (e.g., new feature → Added,
  bug fix → Fixed, behavior change → Changed, removal → Removed, security fix → Security).
- If the change is backward-INCOMPATIBLE with the public API (a breaking
  change), you MUST add the `--breaking` flag:
  `chlog new --kind <Kind> --breaking --body '<past-tense description>'`.
  This is the ONLY thing that triggers a major version bump — the kind alone
  never does (per SemVer, major = incompatible change). When unsure whether a
  change breaks compatibility, ask the user instead of guessing.
- Fragments are YAML files in `.changes/unreleased/`; stage them with your commit.
- `chlog check` fails the build when a fragment is missing — never skip it.
<!-- chlog:end -->
