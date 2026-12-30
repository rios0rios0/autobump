# AutoBump

AutoBump is a Go CLI tool that automatically updates CHANGELOG.md files according to [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html) standards, commits changes, pushes commits, and creates merge/pull requests on GitHub, GitLab, and Azure DevOps. It supports C#, Dart/Flutter, Go, Helm, Java, Python, Terraform and TypeScript (`configs/autobump.yaml` is the source of truth).

## Working Effectively

### Bootstrap, Build, and Test

- Install dependencies: `go mod download` -- takes <1 second (after first download)
- Build the binary: `make build` -- takes ~35 seconds first time, <1 second after.
- Run tests: `make test` -- NEVER run `go test` directly.
- Run linting: `make lint` -- NEVER run `golangci-lint` directly.
- Run security analysis: `make sast` -- NEVER run `gitleaks`, `semgrep`, `hadolint`, or `codeql` directly.
- Tidy dependencies: `go mod tidy`

### Linting, Testing, and SAST with Makefile

This project uses the [rios0rios0/pipelines](https://github.com/rios0rios0/pipelines) repository for shared CI/CD scripts. The `Makefile` imports these scripts via `SCRIPTS_DIR`. Always use `make` targets:

```bash
make lint    # golangci-lint via pipeline scripts
make test    # full test suite via pipeline scripts (no integration-tagged tests exist today)
make sast    # CodeQL, Semgrep, Hadolint, ShellCheck, Gitleaks
```

Note: The CI/CD pipeline automatically uses these scripts via the reusable workflow `rios0rios0/pipelines/.github/workflows/go-binary.yaml@main`.

### Running the Application

- Run via Makefile: `make run`
- Run directly: `go run ./cmd/autobump`
- Run built binary: `./bin/autobump`
- Test help: `./bin/autobump --help`
- Run mode help: `./bin/autobump run --help`

### Installation

- Build first: `make build`
- Install to user bin: `make install` (copies to `~/.local/bin/autobump`)

## Architecture

The project follows **Clean Architecture** with dependencies always pointing inward toward the domain layer. Dependency injection is handled by [go.uber.org/dig](https://github.com/uber-go/dig). Provider and Git forge abstractions are sourced from the [rios0rios0/gitforge](https://github.com/rios0rios0/gitforge) library. CLI utilities (self-update, version commands, startup update checks) come from [rios0rios0/cliforge](https://github.com/rios0rios0/cliforge). Language detection is driven by [rios0rios0/langforge](https://github.com/rios0rios0/langforge) (marker-file registry + classifier).

### Repository Structure

```
autobump/
├── cmd/
│   └── autobump/
│       ├── main.go                      # Entry point: wires DI, builds Cobra commands
│       └── dig.go                       # DIG injection helpers: injectAppContext,
│                                        #   injectRootController, injectProviderRegistry
├── internal/
│   ├── app.go                           # AppInternal: aggregates all controllers
│   ├── container.go                     # RegisterProviders: wires all DIG layers
│   ├── self_update_attestation.go       # selfUpdateAttestation: build-provenance policy
│   │                                    #   for self-update (AUTOBUMP_ATTESTATION)
│   ├── domain/
│   │   ├── commands/
│   │   │   ├── service.go               # Use cases: ProcessRepo, IterateProjects,
│   │   │   │                            #   DiscoverAndProcess, DetectProjectLanguage
│   │   │   ├── fork_version.go          # Fork versioning: fork-dot/fork-dash modes,
│   │   │   │                            #   fork-aware changelog bumping
│   │   │   ├── chlog.go                  # chlog layout detection; parses
│   │   │   │                            #   .changes/unreleased/ fragments into
│   │   │   │                            #   Keep a Changelog entries, marking the
│   │   │   │                            #   ones flagged --breaking
│   │   │   ├── chlog_fragment_repair.go # Repairs a fragment's unescaped apostrophe
│   │   │   ├── go_module_path.go         # Moves a Go library's module path, imports
│   │   │   │                            #   and references to the released major
│   │   │   ├── cleanup.go                # cleanupStaleBumpBranches: deletes stale
│   │   │   │                            #   remote bump branches and closes their PRs
│   │   │   ├── api_token.go              # resolveAPIToken: the forge API token, the
│   │   │   │                            #   configured one first, then gitforge's
│   │   │   │                            #   credential chain (env vars, gh/az CLI)
│   │   │   ├── refresh_recipes.go       # refreshRecipes: compile-time refresh argv
│   │   │   ├── refresh_commands*.go     # runRefreshCommands; per-OS process groups
│   │   │   ├── ssh_diagnostics.go       # Explains SSH push failures
│   │   │   ├── version_file_hooks.go    # versionFileHooks: per-file rewrite exceptions
│   │   │   ├── workspace.go             # Clone workspace, refreshEnv,
│   │   │   │                            #   CleanupStaleWorkspaces
│   │   │   ├── self_update.go           # SelfUpdate interface and SelfUpdateRunnerFunc type
│   │   │   ├── self_update_command.go   # SelfUpdateCommand implementation (via cliforge)
│   │   │   ├── version.go              # Version interface
│   │   │   ├── version_command.go      # VersionCommand implementation
│   │   │   ├── container.go             # RegisterProviders for command implementations via DIG
│   │   │   ├── export_test.go           # Exports unexported functions for white-box testing
│   │   │   └── service_test.go          # BDD unit tests for command functions
│   │   └── entities/
│   │       ├── changelog.go             # Changelog delegates to gitforge: version
│   │       │                            #   calculation, processing, entry sorting
│   │       ├── changelog_normalize.go   # Changelog rules over the [Unreleased] section:
│   │       │                            #   one line per entry, heading repair,
│   │       │                            #   deduplication, verb-based reclassification,
│   │       │                            #   ordering; section bounds and the link footer
│   │       ├── changelog_breaking.go    # One canonical breaking-change marker per entry
│   │       ├── config_layers.go         # Config layering engine and trust rules
│   │       ├── controller.go            # Controller interface and ControllerBind struct
│   │       ├── repository.go            # Re-exports gitforge entities: ServiceType,
│   │       │                            #   LatestTag, BranchStatus, Repository,
│   │       │                            #   RepositoryDiscoverer, Language interface
│   │       ├── settings.go              # GlobalConfig, ProjectConfig, ProviderConfig,
│   │       │                            #   LanguageConfig, VersionFile; config
│   │       │                            #   reading/validation/token resolution
│   │       ├── container.go             # No-op RegisterProviders (entities are runtime-loaded)
│   │       └── export_test.go           # Exports unexported changelog functions for testing
│   ├── infrastructure/
│   │   ├── controllers/
│   │   │   ├── root_controller.go       # backs `autobump .` and the hidden `local` alias (main.go)
│   │   │   ├── run_controller.go        # "run" subcommand (batch + discover engine)
│   │   │   ├── self_update_controller.go # "self-update" subcommand
│   │   │   ├── version_controller.go    # "version" subcommand
│   │   │   ├── config_helpers.go        # configLoader: assembles + folds the config layers
│   │   │   └── container.go             # RegisterProviders for all controllers via DIG
│   │   └── repositories/
│   │       ├── provider_registry.go     # ProviderRegistry wrapping gitforge's registry
│   │       ├── container.go             # Registers GitHub/GitLab/Azure DevOps adapters
│   │       │                            #   and discoverer factories with the registry
│   │       └── python/
│   │           └── python.go            # Python Language implementation (pyproject.toml)
│   └── support/
│       └── utils.go                     # File I/O, HTTP downloads, URL utils
├── test/
│   └── domain/
│       └── entitybuilders/
│           ├── clone.go                  # cloneBase helper shared by the builders
│           ├── global_config_builder.go  # Test builder for GlobalConfig
│           ├── project_config_builder.go # Test builder for ProjectConfig
│           ├── provider_config_builder.go # Test builder for ProviderConfig
│           └── repository_builder.go    # Test builder for Repository entities
├── configs/
│   ├── autobump.yaml                    # Shipped defaults (embedded via configs/embed.go)
│   ├── autobump.example.yaml            # Annotated example for operators
│   ├── embed.go                         # go:embed of the shipped defaults
│   └── CHANGELOG.template.md           # Default CHANGELOG template
├── Makefile                             # Build: build, debug, build-musl, run, install
├── go.mod                               # Module: github.com/rios0rios0/autobump
└── .github/
    └── workflows/default.yaml           # CI/CD pipeline (go-binary reusable workflow)
```

### Layer Responsibilities

| Layer | Directory | Responsibility |
|---|---|---|
| **Entities** | `internal/domain/entities/` | Business entities, interfaces, changelog logic, config structs. Re-exports gitforge types. |
| **Commands** | `internal/domain/commands/` | Use-case orchestration (process repo, batch, discover, language detection). |
| **Controllers** | `internal/infrastructure/controllers/` | CLI entry points (Cobra). Wires config reading and command invocation. |
| **Repositories** | `internal/infrastructure/repositories/` | Provider registry (wraps gitforge), language implementations. |
| **Support** | `internal/support/` | Shared utilities: file I/O, HTTP downloads, URL manipulation. |
| **CMD** | `cmd/autobump/` | Binary entry point. Wires DIG containers and builds Cobra command tree. |

### Key Design Patterns

- **Dependency Injection**: `go.uber.org/dig` wires all layers; each package exposes `RegisterProviders(container)`
- **Adapter pattern**: `ForgeProvider`/`LocalGitAuthProvider` interfaces (from gitforge) with GitHub/GitLab/Azure DevOps implementations
- **Registry pattern**: `ProviderRegistry` wraps gitforge's registry for adapter and discoverer lookup
- **Factory pattern**: Discoverer and provider creation from token string via registered factories
- **Strategy pattern**: Language detection is a three-stage fallback in `DetectProjectLanguage` — (1) langforge registry marker files, (2) config-driven special patterns, (3) langforge extension classifier
- **Controller pattern**: Each CLI subcommand is a `Controller` implementing `GetBind()` and `Execute()`

### Key Domain Interfaces

- `Language` (in `internal/domain/entities/`) -- `GetProjectName() (string, error)`
- `Controller` (in `internal/domain/entities/`) -- `GetBind() ControllerBind`, `Execute(cmd, args) error`; the error is the exit status: `main` logs it and exits 1. `run` never stops at a failed repository: `IterateProjects` and `DiscoverAndProcess` return every failure joined, and `RunController.Execute` returns them under `ErrRunFailed` as the run's final summary
- `RepositoryDiscoverer` -- re-exported from gitforge; `Name() string`, `DiscoverRepositories(ctx, org) ([]Repository, error)`
- `ForgeProvider`/`LocalGitAuthProvider` -- gitforge interfaces for Git hosting provider adapters

### Key Domain Functions

- `ProcessChangelog(lines) (*semver.Version, []string, error)` -- normalises `[Unreleased]`, delegates to gitforge, calculates next version, sorts the new release's entries; released sections and the trailing link block come back unchanged
- `ProcessNewChangelog(lines) (*semver.Version, []string, error)` -- same as ProcessChangelog but uses gitforge's ProcessNew path
- `FindLatestVersion(lines) (*semver.Version, error)` -- finds highest version in changelog
- `SortChangelogEntries(lines) []string` -- sorts bullet entries alphabetically (case-insensitive) within contiguous runs; a release hands it only the section it has just written (`sortReleaseEntries`)
- `UnwrapChangelogEntries(lines) []string` -- joins everything CommonMark keeps under a bullet onto one physical line, in the lines it is given; `NormalizeUnreleasedSection` gives it the `[Unreleased]` section only. A wrapped line, a nested list item, a paragraph indented past a blank line and a fenced code block (as inline code) all join; an indented `#` is part of the entry, but a version header or section heading never is
- `UnreleasedBounds(lines) (int, int)` -- the `[Unreleased]` header and the line that ends the section: the first version header no entry's code block holds, else the trailing link block, else the end of the file. The normaliser and chlog's splice both use it
- `ChangelogFooterStart(lines) int` -- where the block of reference links that ends the file starts (after a blank line), or `len(lines)`
- `IsChangelogUnreleasedEmpty(lines) (bool, error)` -- checks whether the unreleased section has any entries
- `ProcessRepo` clones a remote repository into a workspace (`workspace.go`: `autobump-<digits>` under the temporary directory, clone in `repo/`, refresh caches in `tooling/`) and defers `removeWorkspace` before checking the clone's error, so every outcome -- release, nothing to release, skip, failure -- removes it. `refreshEnv` points the refresh's package managers at `tooling/` (caches only; never `YARN_CACHE_FOLDER` or `npm_config_store_dir`), and `CleanupStaleWorkspaces` sweeps what a killed run left behind -- only directories named exactly `autobump-<digits>` (`isWorkspaceName`), never a glob match, since it deletes whatever it selects

## CLI Commands

| Command | Description |
|---|---|
| `autobump` | Shows help |
| `autobump .` / `autobump <path>` | Single repository: detects language, bumps version, creates PR |
| `autobump local` | **Removed in 3.0.0** — kept hidden and deprecated so the word is not read as a path |
| `autobump run` | Engine mode: auto-detects batch (static project list) and/or discover (provider APIs) from config |
| `autobump batch` | **Deprecated**: hidden alias for `run` (shows deprecation warning) |
| `autobump discover` | **Deprecated**: hidden alias for `run` (shows deprecation warning) |
| `autobump version` | Prints the build-time version |
| `autobump self-update` | Downloads and installs the latest release from GitHub, once its checksums match and `gh attestation verify` proves its build provenance (`AUTOBUMP_ATTESTATION`) |

### CLI Flags

- `--config/-c` -- config file path (persistent, available on all commands)
- `--verbose/-v` -- enable verbose output (persistent, available on all commands)
- `--skip-cleanup` -- keep stale bump branches and their PRs for this run (persistent, available on all commands)
- `--language/-l` -- override detected language (root command only)

## Configuration

- **Configuration is layered.** Four sources, each overriding only the keys its document declares: built-in defaults (`configs/autobump.yaml`, embedded via `configs/embed.go`) → published defaults (the same file fetched from `entities.DefaultConfigURL`, best effort) → the operator's file (`-c <path|URL>`, else `~/` then `~/.config/`, names `.autobump.yaml`, `.autobump.yml`, `autobump.yaml`, `autobump.yml`) → the repository's own `.autobump.yaml`
- `internal/domain/entities/config_layers.go` is the engine (`ConfigLayer`, `ApplyLayer`, `ApplyProjectLayer`, `ResolveGlobalConfig`, `FinalizeGlobalConfig`); `configLoader` in `internal/infrastructure/controllers/config_helpers.go` assembles the first three (its `fetch` field is the seam that keeps the tests offline), and `loadProjectConfigOverrides` in `service.go` applies the fourth after the clone
- The mechanism is `yaml.v3` decoding into a *non-zero* struct: absent keys are never assigned, so absent-versus-`false` needs no pointer fields. Maps are the exception — each value decodes into a fresh zero element — so `LanguagesConfig` is blanked before the decode and re-merged with `MergeLanguagesConfig` afterwards
- The working directory is never searched for the operator's configuration; finding none there is not an error, because the built-in defaults are the base of every run (`FindOperatorConfig` returns `""`)
- Only the operator's layer is `ScopeOperator`. The other three decode through `RestrictedConfig`, which has **no field** for `providers`, `projects`, any credential, or `bump_branch_prefix` — enforcement by schema, not by a check that has to run at the right moment. `operatorOnlyKeys` only reports what was ignored
- `cleanup_stale_branches` is accepted from a restricted layer **only when it turns the behaviour off** (`acceptSwitchOff`): off can only ever remove an action, and — because `applySkipCleanupFlag` runs before the project layer — an enable would override `--skip-cleanup`
- `refresh` is judged by `acceptRefresh`, which distinguishes *which* restricted layer is speaking. Off is honoured from any layer. On is honoured from `LayerProjectConfig` (the repository's own committed `.autobump.yaml` — the party that knows whether its lockfile goes stale on a bump) and refused from `LayerPublishedDefaults` (fetched over the network). AutoBump owns the argv either way, so the toggle decides only whether a package manager runs, never what it runs
- The operator's veto is `GlobalConfig.refreshVetoed` (unexported), set by `resolveRefreshVeto` when an operator-scope document declares `refresh: false` at the top level — read from the document's keys, not the decoded pointer, because only presence separates an explicit refusal from an inherited value. It is **not** the layer order: the project layer is folded after the operator's, and `RefreshEnabled` reads `projectConfig.Refresh` first, so `applyToProject` has to enforce the veto as well as `applyTo`. Omitting the key is not a veto
- `bump_branch_prefix` is operator-only *and* validated (`entities.ValidateBumpBranchPrefix`): it aims a destructive operation, so it must name a branch git accepts, contain a `/`, and not stop at one — `chore/` would match `chore/autoupdate-*`. `filterStaleBumpBranches` never deletes a branch equal to the prefix
- Config structs live in `internal/domain/entities/settings.go`: `GlobalConfig`, `ProjectConfig`, `LanguageConfig`, `VersionFile`, plus the `ProviderConfig` re-export alias for gitforge's type. There is no `RefreshCommand` struct — `refresh` is a `*bool`; the recipes are compile-time constants
- Supports `projects` list and/or `providers` list (both processed by `run` command)
- Credential resolution runs once, in `FinalizeGlobalConfig`, over the folded configuration: `providers[].token` and the top-level `github_access_token`, `gitlab_access_token` and `azure_devops_access_token` take an inline string, a `${ENV_VAR}` reference, or a file path (gitforge's `ResolveToken`); `gpg_key_passphrase` and `ssh_key_passphrase` take an inline string or a file path and are never expanded, since a passphrase is free text that may contain `${...}` (`GPG_PASSPHRASE` fills an empty GPG passphrase). `handleTokenFile` reads a path only when `os.Stat` accepts it and never logs a value it did not read as one: a Stat failure other than not-exist is warned about by the setting and the `*fs.PathError`'s cause alone. Expansion reads the operator's environment, so it is applied only to operator-only keys — never expand a key a restricted layer can set
- The forge API token (`resolveAPIToken` in `internal/domain/commands/api_token.go`, used by `openPullRequest`, `checkPullRequestExists` and `resolveCleanupProvider`) is the configured one when there is one; otherwise `RepoContext.CredentialFallback`, gitforge's `NewDefaultCredentialResolver()` chain installed in `main.go` with `SetCredentialFallback`: the forge's token environment variables, then `gh auth token --hostname github.com` or `az account get-access-token` (in the tenant of origin's Azure DevOps organization). The answer is kept per repository and request, its `Source` is logged at INFO, and the token never is. **Git operations never use it** (`collectTokens`/`collectAuthMethods`): gitforge matches a forge by a substring of the remote URL and an HTTP(S) push sends Basic auth to the remote's own host, so a lookalike host would receive the operator's token. Discovery never reaches it, since every discovered repository carries its provider's token. Tests keep the package default (nil, so gh and az never run) and inject gitforge's `doubles.CredentialResolverStub`
- SSH push auth: `ssh_key_path`, `ssh_key_passphrase`, `ssh_auth_sock` fields; auto-detects common SSH agent sockets (1Password, standard `ssh-agent`) when not explicitly set
- SSH host aliases and known_hosts: gitforge's `InstallSSHTransportWith` (`pkg/git/infrastructure`, called in `main.go` with an `ssh_key_path` `MissingKeyRemedy`) applies ssh_config (`HostName`, `Port`, `IdentityFile`, `IdentitiesOnly`; under WSL the Windows profile's `.ssh/config` only when git runs `ssh.exe`) and the known_hosts discovery to every go-git SSH connection, gitforge's fallback included, negotiating only the host key types known_hosts records. `collectSSHAuthMethods` builds agent methods with gitforge's `NewSSHAgentAuthFromSocket` and `DetectSSHAgentSockets`, and gives every method `KnownHostsCallback`
- Per-project `.autobump.yaml` discovered via `entities.FindProjectConfigFile`; `loadProjectConfigOverrides` in `internal/domain/commands/service.go` applies it as the fourth layer through `entities.ApplyProjectLayer`. It may set `refresh`, `changelog_path`, `versioning`, `detect_chlog`, `cleanup_stale_branches`, `exclude_forks`, `exclude_archived`, `languages`, `skip` and `reason`, and it **wins over the operator's `projects[]` entry**. The project-entry pass reads what *that document* declared, not the folded configuration — otherwise a global default would overwrite the entry written beside it
- `skip: true` (plus an optional `reason`) takes a repository out of every release. Only the repository's own `.autobump.yaml` can set it: `applyToProject` carries it onto the unexported `ProjectConfig.skip`/`skipReason` (read via `IsSkipped`/`SkipReason`), `applyTo` warns when the built-in or published defaults carry it, and the operator's strict `projects[]` decode has no key for it. `ProcessRepo` checks it through `honourSkipRequest` right after `loadProjectConfigOverrides`, before any changelog creation, stale-branch cleanup, branch, commit, push or pull request, so a skipped repository is left untouched in every mode
- `versioning` mode (`semver`, `fork-dot`, `fork-dash`) drives `getNextVersionString` and `updateChangelogFileString`; fork modes preserve the upstream `X.Y.Z` and rewrite only the `version_files` the repository's own `.autobump.yaml` declares (`configuredVersionFiles`), skipping the built-in, published and operator ones. See `internal/domain/commands/fork_version.go`
- `cleanup_stale_branches` (opt-out, default enabled) and the persistent `--skip-cleanup` flag control stale bump-branch cleanup: `cleanupStaleBumpBranches` in `internal/domain/commands/cleanup.go` runs before `createBumpBranch` (only when a bump is needed) to delete the remote branches named the bump prefix plus a version (`filterStaleBumpBranches`; any other branch under the prefix belongs to a person and is never touched) and close their PRs/MRs via the gitforge `ForgeProvider.ClosePullRequest`. `entities.CleanupEnabled` resolves the toggle; `applySkipCleanupFlag` in `internal/infrastructure/controllers/config_helpers.go` lets the flag override the config
- `refresh` (boolean, top-level or per-language, opt-in, settable in any layer) regenerates what the version files derive — lockfiles above all. `entities.RefreshEnabled` resolves project → language → top level → false. `runRefreshCommands` in `internal/domain/commands/refresh_commands.go` runs the recipe after `updateVersion` and returns what it wrote, which `addFilesToWorktree` stages. A non-zero exit aborts the release with the command output attached, and fork versioning skips the whole step
- **AutoBump owns the argv.** `internal/domain/commands/refresh_recipes.go` holds the recipes as compile-time constants; a configuration says *whether* to refresh, never *what to run*. Do not reintroduce a configurable command: owning the argv is what lets a repository's own file enable the refresh at all
- The recipes suppress more than lifecycle scripts: `--ignore-pnpmfile` (pnpm calls `.pnpmfile.cjs` hooks during resolution) and `YARN_IGNORE_PATH=1` (Yarn's launcher execs the file `yarnPath` in the project's own `.yarnrc.yml` names). Neither is reached by `--ignore-scripts`, and both run repository-supplied JavaScript with AutoBump's environment
- `refreshRecipes` covers `typescript`/`javascript`/`node` only: a lockfile goes stale only when the rewrite changes a string it keys on, which outside a JavaScript workspace it never does. `nodeMarkers` is ordered — `packageManager` before any lockfile, because a repository mid-migration carries two and only that field says which is current. Yarn Classic is detected (`# yarn lockfile v1` vs Berry's `__metadata:`) and skipped: it has no install mode that resolves without linking. A missing binary returns `ErrRefreshManagerMissing` and aborts that repository rather than skipping
- Each refresh command is bounded twice: a 10-minute context, and `cmd.WaitDelay` (10s) so a descendant holding the output pipe cannot extend the call. `configureProcessGroup` (`refresh_commands_unix.go` / `_windows.go`) puts the command in its own process group and kills the group on cancellation, so a shell's children die with it
- A Go module released at v2 or later must carry `/vN` in its path, so `prepareGoModulePathChange` (`internal/domain/commands/go_module_path.go`) runs first in `updateChangelogAndVersionFiles`. It rewrites `go.mod`, the module's own imports and context-anchored references (install commands, quoted imports, inline code, `pkg.go.dev` links, `-X` flags) whenever the path names an older major than the release. It only fires for repositories with a `vX.Y.Z` tag, since applications tagged `X.Y.Z` are never fetched by version, and it only touches tracked files, never the changelog or the chlog directory. A new major is announced as a breaking change; a path that fell behind an earlier major is repaired under `Fixed`
- `bump_branch_prefix` (default `chore/bump-`, via `entities.ResolveBumpBranchPrefix`) drives both branch creation in `createBumpBranch` and the cleanup match, so they can never diverge
- `detect_chlog` (opt-out, default enabled via `entities.ChlogEnabled`) toggles [chlog](https://github.com/luizjhonata/chlog) support: repos that keep pending changes as YAML fragments under `.changes/unreleased/` (detected by a `.chlog.yaml` or the fragment directory) have a permanently empty `[Unreleased]`. `internal/domain/commands/chlog.go` parses the fragments and `readChangelogLines` in `service.go` splices them in as Keep a Changelog `### <Section>` entries — the single boundary every changelog read passes through, so emptiness checks, SemVer calculation, and fork mode all still see plain lines. Consumed fragments are deleted and staged in the release commit; a pending `.changes/v*.md` aborts with `ErrChlogPendingVersionFiles`. chlog is re-implemented, not imported (command-only module)
- `ChlogFragment.Breaking` mirrors `chlog new --breaking`. chlog keeps the flag only to force a major bump when *it* picks the version and never renders a marker, while AutoBump reads the bump off the rendered lines — so `renderChlogBody` writes the entry through `entities.NormalizeBreakingChangeMarker` instead of prepending, because a writer who passes `--breaking` usually opens the body with a breaking-change marker too and prepending would announce it twice
- `entities.NormalizeUnreleasedSection` (`internal/domain/entities/changelog_normalize.go`) holds the changelog rules — one line per entry, heading repair, breaking-marker canonicalisation, deduplication, verb-based reclassification, ordering — and runs at the end of `readChangelogLines`. Putting it at that boundary is what extends the rules to chlog fragments (each written alone, so nothing else sees the pending set together) and to fork versioning (`rewriteUnreleasedAsForkRelease` does not go through the SemVer pipeline). It is idempotent and touches `[Unreleased]` only; released sections come back verbatim
- The rules move an entry as a unit, and every entry is folded onto its bullet's line first (`foldContinuation`), so they judge the line a release publishes. gitforge's `DeduplicateEntries` and `ReclassifyEntriesByVerb` are still the deciders (called with the bullets, paired back by order; and one entry at a time)
- **AutoBump never publishes a multi-line changelog entry, and never rewrites released history.** `NormalizeUnreleasedSection` joins everything under a bullet in `[Unreleased]` onto the bullet's line before any other rule runs, because the release pipeline is line-based: gitforge counts, deduplicates and reclassifies every `[Unreleased]` line on its own, so a nested item opening with a verb would be published under that verb's section and move the version, and the identical fences of two code blocks would collapse into one; and `SortChangelogEntries` reorders contiguous `- ` runs, which a continuation line breaks. `UnwrapChangelogEntries` joins what CommonMark keeps in the entry: a wrapped line, a nested list item (its `-`, `*` or `+` dropped, an ordered item's number kept), a paragraph indented past a blank line, and a fenced code block as inline code, one span per line. `foldContinuation` then folds what a writer left at column 0 under the entry, so the first read already holds one line per entry; fork mode releases that read. A list item or code block joins after `; ` and a paragraph after `. `, unless the entry already ends in punctuation. A version header or section heading closes the entry at any indentation, since gitforge reads both as structure wherever they sit; any other `#` closes it only at column 0 (an indented one is an issue reference such as `#123`), and a fenced block at column 0 or one that never closes is copied verbatim. Released sections come back exactly as they were, wrapped or nested entries included, provided versions are listed newest first (gitforge's `Process` ends `[Unreleased]` at the highest version's header and folds any section above it into the release, which AutoBump does not change): `UnreleasedBounds` ends `[Unreleased]` at the first version header no entry's code block holds, and `releaseChangelog` (behind `ProcessChangelog`/`ProcessNewChangelog`) sorts only the section the release wrote (`sortReleaseEntries`, found by the new version's header). The block of reference links that ends the file (`ChangelogFooterStart`: definitions past a blank line) belongs to no section: `releaseChangelog` holds it back from gitforge and appends it again, because on a first release gitforge's `ProcessNew` reads everything under `[Unreleased]` as entries, links included. gitforge's `InsertChangelogEntry` (dependency-bump automation) has the same line-based blind spot from the insertion side: it stops looking for a section's last bullet at the first non-`- ` line. It is idempotent

### Provider Configuration (run mode with providers)

```yaml
providers:
  - type: "github"           # "github", "gitlab", "azuredevops"
    token: "${GITHUB_TOKEN}" # inline, ${ENV_VAR}, or file path
    organizations:
      - "my-org"
```

## Language Support

The tool auto-detects and supports:

- **Dart/Flutter**: Detects via `pubspec.yaml`, updates its `version` field, carrying a Flutter build number across the bump and incrementing it
- **Go**: Detects via `go.mod`; versions managed through git tags; APIs documented with Swagger (`swaggo`) also get the `@version` annotation in the entrypoint (`main.go`, `cmd/main.go`, or `cmd/*/main.go`) and the generated `docs.go`/`swagger.json`/`swagger.yaml` — or `openapi.json`/`openapi.yaml`, the OpenAPI 3 names the `swag` output is commonly renamed to — (under `docs/`, `cmd/docs/`, or `cmd/*/docs/`) updated; a library released at v2 or later (one carrying `vX.Y.Z` tags) also has its module path moved to the new major
- **Helm**: Detects via `Chart.yaml`, updates the `version` field in `Chart.yaml`
- **Java**: Detects via `build.gradle`, `pom.xml`; updates `build.gradle`, `lib/build.gradle`, `pom.xml` (project version only, not `<parent>`) and `src/main/resources/application.yaml`
- **Python**: Detects via `pyproject.toml`, `setup.cfg`, `setup.py`; updates `{project_name}/__init__.py`
- **Terraform**: Detects via `*.tf`, `versions.tf`; versions managed through git tags (no version file)
- **TypeScript**: Detects via `package.json`, `tsconfig.json`, updates `package.json`
- **C#**: Detects via `*.sln`, `*.csproj`, updates project files

`configs/autobump.yaml` is the source of truth for these lists.

## Testing

### Standards

- All tests follow **BDD** structure with `// given`, `// when`, `// then` comment blocks
- Test descriptions use `"should ... when ..."` format via `t.Run()` subtests
- Tests use `testify/assert` and `testify/require` for assertions
- Tests use `t.Parallel()` at both parent and subtest level. A test that mutates package-level globals, swaps `os.Stdout`, or calls `t.Setenv` is not parallel at either level and carries a comment saying why
- Unit test files carry **no** build tag, so `go test ./...` runs them; the shared pipeline still runs them under `-tags test,unit` in phase 1, and phase 2 (`-tags integration`) skips every package because no file appears under that tag. Reserve `//go:build integration` for tests needing real infrastructure

### Test Files

Tests are co-located with source files using `_test.go` suffix. Key patterns:
- `service_test.go`, `fork_version_test.go`, `process_repo_test.go`, etc. — use-case tests across `commands/`
- `export_test.go` — in each package, exposes unexported functions for white-box testing
- `test/domain/entitybuilders/` — testkit-based builders for `GlobalConfig`, `ProjectConfig`, `ProviderConfig`, `Repository`

### Running Tests

```bash
make test               # Full test suite via pipeline scripts (ALWAYS use this)
go test ./internal/...  # Quick internal-only check during development (acceptable)
```

## Validation

### After Making Changes

1. `make lint` -- must report 0 issues
2. `make test` -- all tests must pass
3. `make build` -- must complete successfully
4. `./bin/autobump --help` -- must show help text with the `run`, `version` and `self-update` commands, and no `local`
5. `make sast` -- should report no new findings

### Pre-commit

- Always run `make lint` before committing (CI will fail otherwise)
- Always run `make test` to ensure no regressions
- Always run `make sast` to catch security issues

## Build and Test Timing Expectations

- **Build**: ~35 seconds first time, <1 second subsequent.
- **Tests**: <1 second cached, ~7 seconds clean.
- **Lint**: ~5-15 seconds.
- **SAST**: ~1-3 minutes; allow at least 5 minutes before treating it as hung.
- **Go mod operations**: <1 second after first download.

## Common Development Commands

```bash
# Full validation cycle
make lint && make test && make build && ./bin/autobump --help

# Quick test cycle during development
go test ./internal/... && make build

# Clean rebuild
rm -rf bin && make build

# Full security + quality gate
make lint && make test && make sast
```

Always validate any changes by building and testing the actual binary functionality, not just unit tests.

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
