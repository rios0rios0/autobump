# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This file is not edited by hand. Every change writes its own fragment under
`.changes/unreleased/` with [chlog](https://github.com/luizjhonata/chlog), and a release compiles
the pending fragments into a version section here — so two branches each adding an entry no
longer touch the same lines, and a rebase that used to conflict on this file now conflicts on
nothing.

When a new release is proposed:

1. Create a new branch `bump/x.x.x` (this isn't a long-lived branch!!!);
2. The fragments pending under `.changes/unreleased/` are compiled into a version section by `chlog batch auto && chlog merge` (AutoBump does this for you — it reads the fragments directly);
3. Open a Pull Request with the bump version changes targeting the `main` branch;
4. When the Pull Request is merged, a new Git tag must be created using [GitHub environment](https://github.com/rios0rios0/autobump/tags).

Releases to productive environments should run from a tagged version.
Exceptions are acceptable depending on the circumstances (critical bug fixes that can be cherry-picked, etc.).

## [Unreleased]

## [3.9.1] - 2026-12-30

### Changed

- changed the Go module `dario.cat/mergo` from `v1.0.2` to `v1.1.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.6.0` to `v0.7.0`, `github.com/rios0rios0/gitforge/v4` from `v4.10.0` to `v4.11.0`, `github.com/rios0rios0/langforge` from `v1.1.16` to `v1.2.0`, `github.com/rios0rios0/testkit` from `v0.3.11` to `v0.4.0` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.70.1` to `v3.75.0`

### Fixed

- fixed `--language` and a project's `language` accepting only the exact configuration key, so that even the README's `language: "Java"` example failed: any case works now, and so do the common names `golang`, `csharp`, `javascript`, `node` and `flutter`
- fixed a release failing halfway when `--language` or a project's `language` names a language the configuration does not have: AutoBump warned that it would skip the version files, then stopped before the commit and left the checkout on the bump branch; it now releases the changelog alone, and the warning lists the languages the configuration has
- fixed the bump pull request calling the changelog `CHANGELOG.md` when the operator's `changelog_path` or the project's `.chlog.yaml` keeps it elsewhere: it now names the file the release wrote, such as `docs/CHANGES.md`
- fixed the bump pull request leaving the project name blank when `autobump .` found the bump branch already there without a pull request: it now uses the name of the folder
- fixed the bump pull request of a fork (`fork-dot`, `fork-dash`) listing version files the release had not changed: it now lists only the `version_files` the fork's own `.autobump.yaml` declares, and an uncommitted edit to any other version file no longer ends up in the release commit
- fixed the description of the bump pull request repeating the same line when several version files share a name, as every `package.json` of a workspace does: each file is now listed once, by its path from the repository root, such as `plugins/backend/package.json`

## [3.9.0] - 2026-12-23

### Added

- added `.github/CODEOWNERS` naming `@rios0rios0` the code owner of every path, so the code-owner review the default branch requires needs the owner's approval

### Changed

- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.9.4` to `v4.10.0`
- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.69.0` to `v3.70.1`

## [3.8.0] - 2026-12-17

### Added

- added a build provenance check to `install.sh`: when the GitHub CLI (`2.51.0` or later) holds a token for GitHub, `gh attestation verify` must prove that the shared Go binary workflow of `rios0rios0/pipelines` built the archive from this repository on a GitHub-hosted runner, or nothing is installed; `--attestation` (or `AUTOBUMP_ATTESTATION`) is `auto` by default, which warns and relies on the checksum alone when `gh` is missing, too old or holds no token, and for a release before `3.7.0` named with `--version`, while `require` fails in those cases and `skip` turns the check off
- added the build provenance check to `self-update`: from `3.8.0` on, `autobump self-update` installs a release only once `gh attestation verify` proves that the Go binary workflow of `rios0rios0/pipelines` built it, from the `attestation.jsonl` of the release with no token, or through the GitHub API when `gh` holds one; `AUTOBUMP_ATTESTATION` sets what happens when `gh` cannot verify it, as it does for `install.sh`
- added the release's `attestation.jsonl` to the build provenance check of `install.sh`: `gh attestation verify --bundle` reads the attestation from the file the release publishes beside its archives, so the check needs no token and sends no request to the GitHub API. A release published without that file is still verified through the API when `gh` holds a token, and otherwise warned about (`auto`) or refused (`require`)

### Changed

- changed the Go module `github.com/rios0rios0/cliforge` from `v0.5.6` to `v0.6.0`
- changed the Go modules `github.com/go-git/go-git/v5` from `v5.19.4` to `v5.19.5` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.68.0` to `v3.69.0`

### Security

- stopped `install.sh` from installing a release of `3.8.0` or later on its checksum alone when its `attestation.jsonl` could not be downloaded and `gh` held no token: every such release publishes the file, so attestation mode `auto` now refuses it as `require` does, and the error names `gh auth login` and `GH_TOKEN`, which let `gh` verify the archive through the GitHub API instead

## [3.7.0] - 2026-12-16

### Added

- added the `id-token: write` and `attestations: write` grants to the CI/CD workflow, so the shared Go binary pipeline can attest the build provenance of each release's archives with GitHub artifact attestations (verifiable with `gh attestation verify <archive> --repo rios0rios0/autobump --signer-workflow rios0rios0/pipelines/.github/workflows/go-binary.yaml`) once the pipeline supports it; until then the grants are unused

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.5` to `v0.5.6`, `github.com/rios0rios0/langforge` from `v1.1.15` to `v1.1.16` and `github.com/rios0rios0/testkit` from `v0.3.10` to `v0.3.11`
- changed the SHA-256 helper of `install.sh` to print nothing for an unknown hash tool, so the checksum check fails instead of depending on how the tool was chosen, and to name the file it hashes

### Fixed

- fixed `autobump run` exiting 0 when a repository failed: every repository is still processed, and the run now ends with a summary naming each failed repository and its error and exits 1; `autobump <path>` and `autobump self-update` exit 1 when they fail too
- fixed `install.sh` failing with HTTP 403 when many installs shared one address, such as the jobs of a CI runner pool: it now finds the latest release on github.com instead of the GitHub REST API, whose anonymous limit is 60 requests an hour per address

### Security

- changed `install.sh` to install the downloaded archive only when its SHA-256 matches the `checksums.txt` published with the release, failing when it does not match, the release publishes no checksums, or no SHA-256 tool is available

## [3.6.2] - 2026-12-15

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.4` to `v0.5.5`, `github.com/rios0rios0/langforge` from `v1.1.14` to `v1.1.15`, `github.com/rios0rios0/testkit` from `v0.3.9` to `v0.3.10`, `gitlab.com/gitlab-org/api/client-go/v3` from `v3.62.0` to `v3.68.0` and `golang.org/x/crypto` from `v0.60.0` to `v0.61.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.9.3` to `v4.9.4` and `golang.org/x/crypto` from `v0.61.0` to `v0.62.0`: gitforge `v4.9.4` lists a user's private repositories to the token of another account they are shared with, such as `rios0rios0-bot`, and leaves out the repositories the user only collaborates on, so AutoBump on the bot's token no longer skips the private ones
- changed the Go modules `golang.org/x/mod` from `v0.43.0` to `v0.44.0`, `golang.org/x/net` from `v0.63.0` to `v0.65.0`, `golang.org/x/sys` from `v0.50.0` to `v0.51.0` and `golang.org/x/term` from `v0.48.0` to `v0.49.0`
- changed the Go version from `1.27.4` to `1.27.5`

## [3.6.1] - 2026-12-09

### Changed

- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.9.2` to `v4.9.3`, which keeps entries under `### Security` when release changelogs are reclassified by their leading verb

## [3.6.0] - 2026-12-07

### Added

- added the fork modes rewriting the `version_files` the repository's own `.autobump.yaml` declares, with the full fork version (`3.3.0.17`, `1.21.0-10`), so a fork whose release pipeline checks a version field of its own, such as a `forkVersion` field in `package.json`, gets it bumped; the built-in, published and operator version files are still skipped in fork modes, so a fork that declares none behaves as before

### Changed

- changed a release to leave the released sections of `CHANGELOG.md` exactly as they were written: AutoBump no longer sorts them or joins their wrapped and nested entries, and sorts only the section it has just released
- changed the Go module `golang.org/x/crypto` from `v0.59.0` to `v0.60.0`
- changed the Go modules `github.com/go-git/go-git/v5` from `v5.19.3` to `v5.19.4` and `github.com/pjbgf/sha1cd` from `v0.7.0` to `v0.8.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.9.1` to `v4.9.2`, `github.com/rios0rios0/langforge` from `v1.1.13` to `v1.1.14` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.59.0` to `v3.62.0`
- corrected `.github/copilot-instructions.md`, which listed a nonexistent `injectRunController` helper and said there was no `local` subcommand, though `main.go` still registers it as a hidden alias
- updated the shared ignore rules of `rios0rios0/pipelines` in `.gitignore`

### Fixed

- fixed a first release joining the block of reference links that ends `CHANGELOG.md` onto the last entry of the new version; the links now stay at the end of the file, and chlog fragments are spliced in above them
- fixed an entry in `[Unreleased]` with a wrapped line, a nested list, a paragraph or a code block under it being released across several lines, which `gitforge` reads as separate entries: a nested item opening with a verb was published under the section of that verb and raised the version, and identical code fences collapsed into one. Everything under a bullet, including a paragraph or code block left unindented below it, now joins the line of the bullet before the changelog rules run, in every versioning mode

## [3.5.2] - 2026-12-02

### Changed

- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.9.0` to `v4.9.1` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.56.1` to `v3.59.0`

## [3.5.1] - 2026-11-25

### Changed

- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.8.0` to `v4.9.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.7.0` to `v4.7.1` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.53.0` to `v3.56.1`
- read `GH_TOKEN` before `GITHUB_TOKEN`, gh's own order, so when both hold different tokens `GH_TOKEN` now wins (gitforge v4.9.0)

### Fixed

- fixed the SSH push diagnosis reading origin's first URL, the one fetches use, instead of the URL the push dialed: with a `pushurl` beside it, an SSH push beside an HTTPS fetch URL went unexplained, and an HTTPS push beside an SSH fetch URL was explained as a missing SSH credential or an unresolvable SSH host. The diagnosis now reads the last of origin's URLs, as gitforge's push does, and names that URL's host when it finds no SSH credential
- fixed the unresolvable SSH host diagnosis asking to define a host alias that was already defined: when the alias origin's push URL names has a `HostName` that does not resolve, the push fails on that `HostName`, and the diagnosis now says the alias is defined and names its `HostName` as the name that does not resolve

### Security

- stopped sending a GitHub token from the environment to github.com when `GITHUB_SERVER_URL`, `GITHUB_API_URL` or a `*.ghe.com` `GH_HOST` names another GitHub server, ran `gh` without the token variables so it reports only its own login, and recognised an HTTPS remote's forge only by its exact host, so a lookalike such as `github.com.evil.example` or `github.company.com` no longer passes as github.com (gitforge v4.9.0)
- stopped sending a GitLab CI job's `CI_JOB_TOKEN` to a GitLab server other than the one the job runs on: AutoBump fell back to it for the GitLab API, which is gitlab.com's, and offered it to git for any URL gitforge recognises as GitLab, which `gitlab.company.com` is too, so a self-managed runner's job token reached gitlab.com. The job token now goes only to the server the job's own `CI_SERVER_*` variables name (gitforge's `GitLabCIServerHost`): the API only when that is gitlab.com, git only for a remote there, and nowhere when no server can be read

## [3.5.0] - 2026-11-19

### Added

- added a credential fallback for the pull request API calls: when no token is configured for the forge, AutoBump now takes it from `GITHUB_TOKEN` or `GH_TOKEN`, `GITLAB_TOKEN` or `GL_TOKEN`, `AZURE_DEVOPS_EXT_PAT` or `SYSTEM_ACCESSTOKEN`, then from `gh auth token` or `az account get-access-token`, instead of skipping the pull request; the source is logged, the warning for a missing token names the forge, its setting and every source tried, and pushes over HTTPS and provider discovery still use only configured tokens

### Changed

- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.6.0` to `v4.7.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.3` to `v0.5.4`, `github.com/rios0rios0/langforge` from `v1.1.12` to `v1.1.13`, `gitlab.com/gitlab-org/api/client-go/v3` from `v3.52.0` to `v3.53.0` and `golang.org/x/net` from `v0.62.0` to `v0.63.0`

## [3.4.0] - 2026-11-18

### Added

- added an explanation to an SSH push whose host does not resolve, naming the host and the `ssh_config` files AutoBump reads host aliases from
- added support for SSH host aliases: AutoBump now dials the `HostName` and `Port` an alias names in `ssh_config`, read under WSL from the Windows profile's `.ssh/config` too when git runs `ssh.exe`, and offers the SSH agent key its `IdentityFile` names first (only that key with `IdentitiesOnly`), so a remote such as `git@github.com-work:org/repo.git` pushes with that account's key
- added support for unencrypted `IdentityFile` keys the SSH agent does not hold, offered after the agent's keys as OpenSSH does, so a host alias with `IdentitiesOnly` pushes with a key kept on disk

### Changed

- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.4.0` to `v4.6.0`
- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.51.0` to `v3.52.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.2` to `v0.5.3`, `github.com/rios0rios0/gitforge/v4` from `v4.3.2` to `v4.4.0`, `github.com/rios0rios0/langforge` from `v1.1.11` to `v1.1.12`, `github.com/rios0rios0/testkit` from `v0.3.8` to `v0.3.9` and `github.com/sergi/go-diff` from `v1.4.0` to `v1.4.5`
- changed the SAST tools the agent and contributor instructions list for `make sast` to CodeQL, Semgrep, Hadolint, ShellCheck and Gitleaks, dropping the deprecated Trivy
- changed the SSH client configuration (host aliases, key selection, host key negotiation and agent signing) to come from `gitforge`'s SSH transport, which autoupdate now shares, leaving AutoBump's behaviour unchanged

### Fixed

- fixed an SSH agent that refused to list its keys and then closed the connection being asked up to twice more, as if a relay had dropped the connection before the agent answered
- fixed SSH agent authentication, which closed the agent connection before the handshake could sign with it and so failed every time, leaving each SSH push to gitforge's fallback; a listing the agent drops is also retried, which a WSL `npiperelay` bridge does right after a connection that closed without a request
- fixed SSH pushes failing with `knownhosts: key mismatch` when `known_hosts` records only some of a server's host key types, such as GitHub's Ed25519 key, by negotiating only the types `known_hosts` records
- fixed SSH pushes giving up on the SSH agent when a relay such as a WSL `npiperelay` bridge dropped the connection before the key listing request was written, failing with `broken pipe`; that listing is now retried like one dropped before the agent answers
- fixed the top-level `github_access_token`, `gitlab_access_token` and `azure_devops_access_token` sending a `${ENV_VAR}` reference to the forge literally, although the example configuration documented it; they now resolve it as `providers[].token` does, while `gpg_key_passphrase` and `ssh_key_passphrase` still take only an inline value or a file path, since a passphrase may contain `${...}`

### Security

- stopped writing a `gpg_key_passphrase` or `ssh_key_passphrase` that could not be checked as a file path, such as one longer than 255 bytes, to the log in an error message; it is now used as written and the warning names only the setting and the cause

## [3.3.4] - 2026-11-16

### Changed

- changed the Go module `github.com/spf13/pflag` from `v1.0.10` to `v1.1.0`
- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.43.0` to `v3.51.0`
- changed the Go module `golang.org/x/crypto` from `v0.58.0` to `v0.59.0`
- changed the Go modules `github.com/rios0rios0/gitforge/v4` from `v4.3.1` to `v4.3.2`, `github.com/rios0rios0/langforge` from `v1.1.10` to `v1.1.11` and `github.com/rios0rios0/testkit` from `v0.3.7` to `v0.3.8`
- changed the Go modules `golang.org/x/mod` from `v0.42.0` to `v0.43.0`, `golang.org/x/oauth2` from `v0.37.0` to `v0.38.0`, `golang.org/x/sys` from `v0.49.0` to `v0.50.0` and `golang.org/x/term` from `v0.47.0` to `v0.48.0`
- changed the Go version from `1.27.3` to `1.27.4`

## [3.3.3] - 2026-11-04

### Changed

- changed the `RepoContext.Cloned`, `setupChangelog` and `proposeInitialChangelog` comments and `CLAUDE.md` to give the reason the operator's own checkout still commits a new changelog in place now that gitforge 4.3 no longer forces its branch switch: the way back is a plain checkout, which go-git refuses over uncommitted edits after it has already moved HEAD, leaving the proposed changelog staged on the operator's branch
- changed the Go module `go.yaml.in/yaml/v3` from `v3.0.5` to `v3.0.6`
- changed the Go module `golang.org/x/net` from `v0.61.0` to `v0.62.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.1` to `v0.5.2`, `github.com/rios0rios0/langforge` from `v1.1.9` to `v1.1.10` and `github.com/rios0rios0/testkit` from `v0.3.6` to `v0.3.7`
- moved the agent instructions from `CLAUDE.md` to `AGENTS.md`, keeping a `CLAUDE.md` that imports it, and refreshed `AGENTS.md`, `.github/copilot-instructions.md`, the code-review skill and `CONTRIBUTING.md` to fix stale references and condense the agent guidance

## [3.3.2] - 2026-10-21

### Changed

- changed the Go module `github.com/rios0rios0/gitforge/v4` from `v4.2.11` to `v4.2.12-0.20261016194601-d75625fcc767` so gitforge's default SSH agent fallback verifies host keys with AutoBump's own known_hosts discovery instead of go-git's default lookup
- changed the Go modules `github.com/Microsoft/go-winio` from `v0.6.3` to `v0.6.4`, `github.com/rios0rios0/cliforge` from `v0.5.0` to `v0.5.1`, `github.com/rios0rios0/gitforge/v4` from `v4.2.10` to `v4.3.1`, `github.com/rios0rios0/langforge` from `v1.1.8` to `v1.1.9` and `github.com/rios0rios0/testkit` from `v0.3.5` to `v0.3.6`
- changed the Go version from `1.27.2` to `1.27.3`
- changed the line saying a language `does not have a language interface` into a debug line saying which name stands in for `{project_name}`: it was printed at info level for every language but Python, twice per repository, and read as if Helm, Go or TypeScript were unsupported while their version files were being bumped

### Fixed

- documented the known_hosts tests fixture directory modes (0o700 and 0o755) with nosemgrep annotations, the suite's convention for the file-permission rule, so a future semgrep rule change cannot flip the scan between passing and failing
- fixed `autobump run` opening the release pull request of a cloned repository whose default branch is neither `main` nor `master`, such as a fork working on `custom`, against `main`, and then reporting the repository as failed because it could not switch back: the clone now records the remote's default branch, and the run returns to it after opening the pull request
- fixed a newly created changelog getting a `## [<nil>]` version header when the latest tag of the repository is not a semantic version, such as the four-part tags of a fork's upstream, which made every later release of that repository fail to parse the changelog: such a tag is now skipped, as a repository without tags already was
- fixed a repository without a changelog getting a new one created and lost on every `autobump run`: AutoBump pushed it straight to the default branch, which refuses a direct push once it requires pull requests, so the run now proposes the changelog through a pull request from the `chore/add-changelog` branch and leaves an open proposal alone on later runs, while `autobump .` still commits it to the branch the operator is on
- fixed every forge API call of an `autobump run` with `providers` warning that the repository ID was empty and falling back to the repository name: the ID discovery reports is now carried to the calls that open, find and close pull requests
- fixed SSH pushes and remote branch listings failing on WSL with "unable to find any valid known_hosts file" before any credential was tried: host key verification now also discovers the Windows user profiles' known_hosts through the WSL automount root, honouring /etc/wsl.conf, and honours the SSH_KNOWN_HOSTS environment variable when set
- fixed the CI style check failing on golangci-lint paralleltest findings: the parallel-safe tests (GitOperations stub and version-file tests) now run with t.Parallel(), and the genuinely sequential ones — tests that mutate package-level globals or use t.Setenv — document that with nolint directives
- fixed the CI test stage failing since the gitforge `4.3.1` update by expecting the changelog AutoBump creates for a repository without one to record the latest release when its tag is annotated, which gitforge now resolves instead of skipping
- fixed the stale branch cleanup abandoning a pull request whose branch it was then refused permission to delete, which left a closed pull request and a duplicate opened from the same branch on every run: the branch is now deleted first, and its pull request is closed only once the branch is gone
- fixed the stale branch cleanup deleting branches AutoBump never created: it now selects only the bump prefix followed by a version the bumper produces (`X.Y.Z`, or the fork forms `X.Y.Z.N` and `X.Y.Z-N`), so a branch a person named under the prefix, such as `chore/bump-runner-images`, keeps its pull request open and is never deleted
- repaired chlog fragments whose single-quoted values carry unescaped apostrophes, which used to fail the whole release with "mapping values are not allowed", by doubling the apostrophes and parsing the fragment again with a warning naming the file

## [3.3.1] - 2026-10-14

### Changed

- changed the Go modules `github.com/Microsoft/go-winio` from `v0.6.2` to `v0.6.3` and `golang.org/x/net` from `v0.59.0` to `v0.61.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.4.7` to `v0.5.0`, `github.com/rios0rios0/langforge` from `v1.1.7` to `v1.1.8` and `github.com/rios0rios0/testkit` from `v0.3.4` to `v0.3.5`
- changed the Go modules `golang.org/x/crypto` from `v0.57.0` to `v0.58.0`, `golang.org/x/mod` from `v0.41.0` to `v0.42.0`, `golang.org/x/sys` from `v0.48.0` to `v0.49.0` and `golang.org/x/term` from `v0.46.0` to `v0.47.0`
- changed the Go version from `1.27.1` to `1.27.2`

### Fixed

- fixed `autobump run` leaving files behind on the machine it runs on as it moved through an organization: every cloned repository now gets one working directory holding the clone and the npm, pnpm, Yarn and corepack caches and temporary files of the lockfile refresh, and it is deleted on every outcome, a failed clone included, which used to leave its directory in the temporary directory; directories left by a killed run are swept by the next `autobump run` once they are 30 minutes old
- re-exported the gitforge service types as constants and covered the unhandled services in the token lookup switches, clearing the exhaustive lint failures

## [3.3.0] - 2026-10-07

### Added

- added the Go module major version rewrite: a release of a Go library (a repository with `vX.Y.Z` tags) whose module path names an older major than the version it publishes now moves `go.mod`, the module's own imports and the references to it in the docs, build scripts and linker flags to the `/vN` path Go requires of a v2+ release, and announces it in the release notes, as a breaking change for a new major and under Fixed for a path that fell behind an earlier one, so consumers can resolve the release instead of being stuck on pseudo-versions

### Changed

- changed `install.sh` to stop using `local`, which POSIX `sh` does not define, so the script runs under any POSIX shell and passes ShellCheck
- changed the Go module dependencies to their latest versions

### Fixed

- fixed `install.sh` ending in a 404 on 32-bit x86 and ARM machines, for a release asset that is never built: it now stops with a message that releases are published for amd64 and arm64 only
- fixed `install.sh` failing with a 404 for every pinned version: it prefixed the version given with `--version` or `AUTOBUMP_VERSION` with a `v` that the release tags do not carry, so it now accepts `1.0.0` and `v1.0.0` alike, and pointed the README example at a release that has assets
- fixed `install.sh` installing the Windows binary without its `.exe` extension, which left it unrunnable from PowerShell and cmd: it now installs `autobump.exe` and checks for `unzip` before downloading
- fixed a release dropping a changelog entry whose words a longer entry about other libraries happened to contain, such as a one-library dependency bump next to a line naming that library and another: the release deduplication now compares two entries word by word only when they name the same backticked identifiers, through gitforge moving from `github.com/rios0rios0/gitforge` `v1.0.1-0.20260827000225-8c05a4730240` to `github.com/rios0rios0/gitforge/v4` `v4.2.10`, the first release Go resolves at its major version
- fixed shell completion checking for a newer release: `completion`, which a shell runs from its startup file, and the `__complete` requests behind every TAB press each started a lookup that never answered before they exited, spending the day's update check where nobody could see it

## [3.2.0] - 2026-09-30

### Added

- added a diagnostic explaining that an SSH push failed because AutoBump never executes the `ssh` binary, naming the WSL named-pipe case and the credential shapes it does accept
- added a per-project `skip` opt-out to `.autobump.yaml`: a repository that sets `skip: true`, with an optional `reason`, is left exactly as it was found (no changelog is created, no stale branch is cleaned up, and no branch, commit, push or pull request is made), and only the repository's own file can declare it, so the same key in the built-in or published defaults is ignored with a warning

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed the SSH push diagnosis suppressing its WSL explanation and its dead-socket line when an agent socket existed but answered nothing, which is the only state that call site can observe

## [3.1.2] - 2026-09-10

### Changed

- changed the Go module dependencies to their latest versions

## [3.1.1] - 2026-09-09

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed a wrapped changelog entry being torn apart by ordering or by fragment insertion: `SortChangelogEntries` reorders every contiguous run of `- ` lines in the whole document on every run, including released history, and a continuation line breaks that contiguity, so sorting a wrapped entry could reorder its bullet away from its own continuation -- exactly what corrupted the `[2.34.0]` `### Changed` section in this project's own history. `UnwrapChangelogEntries` now joins every entry onto a single physical line across the whole file, not only `[Unreleased]`, before either ordering runs or a new release section is written, and AutoBump never wrote a wrapped line itself to begin with. The corrupted historical entry, and every other wrapped entry inherited from before this rule existed, has been corrected in this release. Only a wrapped sentence is joined: a nested list, a fenced code block and an indented issue reference under an entry are structure a writer put there, so they are left as they are

## [3.1.0] - 2026-09-08

### Added

- added `openapi.json` and `openapi.yaml` beside the Go `swagger.json`/`swagger.yaml` version files under `docs/`, `cmd/docs/` and `cmd/*/docs/`, so `swag` output renamed to the OpenAPI 3 file names is bumped together with the `@version` annotation instead of failing the project's spec sync gate

### Changed

- changed both `chlog new` examples in the AI-assistant instruction block of `CLAUDE.md` and `.github/copilot-instructions.md` to `--body '<past-tense description>'`: changelog bodies here are written in simple past tense, and the body is single-quoted because it carries backticks that a double-quoted shell argument would command-substitute, and added the line telling the reader to write an apostrophe inside the single-quoted body as `'\''`, since bodies here carry possessives, and switched the 4 other hand-written `chlog new` examples in `CONTRIBUTING.md`, `.github/pull_request_template.md`, `.github/pull_request_template/default.md`, and `.github/skills/code-review/SKILL.md` to the same single-quoted body argument
- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to record the Go module version as `1.27.1`

### Fixed

- regenerated 1 hand-written changelog fragment with `chlog new`, keeping its kind and body, so the filename prefix and the `time` field come from chlog's own clock like every other fragment's

## [3.0.5] - 2026-09-07

### Fixed

- declared test files as test sources for SonarCloud Automatic Analysis in `.sonarcloud.properties`, so duplicated setup in `**/*_test.go` and the support packages under `test/` no longer fails the "Duplication on New Code" quality gate

## [3.0.4] - 2026-09-04

### Changed

- changed the Go module dependencies to their latest versions

## [3.0.3] - 2026-09-03

### Changed

- changed the Go module dependencies to their latest versions
- let a repository turn its own refresh on. `refresh: true` in the project's own `.autobump.yaml` -- top-level or under a language -- is now honoured, where before it was warned about and dropped and only the operator's file could enable it. A lockfile that goes stale on a version bump is a fact about that repository's build, and the repository is the party that reliably knows it: a TypeScript workspace whose packages declare caret ranges on each other rewrites a resolution descriptor `yarn.lock` keys on, and the next `yarn install --immutable` answers YN0028 -- so the release that most needed the refresh was the one that could not ask for it, and every such repository had to be repaired by hand after the fact. The old rule treated the three restricted layers as one population; they are not. `acceptRefresh` now honours an enable from the project layer and still refuses one from the defaults fetched over the network, which is a document nobody in the room wrote. Turning the refresh *off* is unchanged and still honoured from any layer, and the operator keeps the veto: their own configuration is a later layer than the defaults. What made the old boundary necessary has not come back -- AutoBump owns the argv, and the recipes still suppress pnpm's `.pnpmfile.cjs`, Yarn Berry's `yarnPath` and npm's lifecycle scripts -- so the toggle decides only whether a package manager runs, never what it runs.

### Fixed

- gave the operator a real veto over a repository's refresh. The first cut of the project-layer opt-in claimed one and did not have it: the repository's `.autobump.yaml` is folded *after* the operator's file, and `RefreshEnabled` reads the project entry before either field on the global config, so an operator's `refresh: false` was overwritten and then never consulted. An operator whose release host has no pnpm could not stop a repository turning the refresh on, and there is no `--skip-refresh` to fall back on. `resolveRefreshVeto` now records an explicit operator `false` separately, read from the document's own keys rather than the decoded pointer, because only the key's presence separates a refusal from an inherited value; `acceptRefresh` and `applyToProject` both refuse a project enable against it, at the top level and per language. Omitting the key is still not a veto -- silence leaves the repository free to enable its own refresh, which is the point of the feature. This matters most under `providers:` discovery, where the operator names an org rather than each repository and anyone who can land a config file in anything the API returns could otherwise start a package manager on the release host; the README now says so where an operator will read it before adding a providers block.

## [3.0.2] - 2026-09-02

### Changed

- changed the Go version to `1.27.1` and updated all module dependencies

## [3.0.1] - 2026-09-01

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to correct the configuration-struct list in `internal/domain/entities/settings.go`: `ProviderConfig` is a re-export alias for gitforge's type and there is no `RefreshCommand` struct — `refresh` is a `*bool` and the recipes are compile-time constants

## [3.0.0] - 2026-08-29

### Added

- layered the configuration. AutoBump now folds four sources, each overriding only the keys its own document declares: the built-in defaults it ships with (embedded in the binary, so it knows every language it supports with no configuration and no network), the same file fetched from `main` on a best effort so a language fix reaches an installed binary without a release, the operator's own file, and the `.autobump.yaml` inside the repository being released. Only the operator's file may name a credential, a `providers`/`projects` list or the bump branch prefix; the other three decode through a schema that has no field for them, so those keys have nowhere to land rather than being caught by a check that has to run at the right moment.
- validated `bump_branch_prefix` before anything uses it. The prefix decides which branches stale-branch cleanup deletes, and an operator's typo is as capable of a mass deletion as a hostile repository would be, so it must name a branch git accepts, must contain a `/`, and must not stop at one — `chore/` matches `chore/autoupdate-*`, which is how one tool ends up deleting another's branches and closing its pull requests. A bad prefix fails at startup, before a single branch has been listed. `filterStaleBumpBranches` carries the second lock: it never deletes a branch equal to the prefix itself.

### Changed

- **BREAKING CHANGE:** narrowed what a repository's own `.autobump.yaml` may set. `providers`, `projects` and every credential key now decode through a struct that has no field for them, and so does `bump_branch_prefix` — which is not a naming preference but the argument to a destructive operation, since stale-branch cleanup deletes every remote branch carrying it and closes each attached pull request. A repository that sets one is told it was ignored and why. Everything else layers freely, which is new: a project's file now wins over the `projects[]` entry an operator wrote for it, where before it could only fill in what that entry left empty.
- **BREAKING CHANGE:** replaced `refresh_commands` with a boolean `refresh`. AutoBump now owns the command: a configuration says *whether* to regenerate what the version files derive, never *what to run*, and the recipes are compile-time constants of the program. That is what made the layering above possible. An argv read from configuration is an executable run with the release credentials, so a repository's own file could never be trusted with it — and that single exception is what stopped a project's configuration from simply overriding things the way every other layer does. Set `refresh: true` at the top level or under a language; the package manager is detected from the repository (`packageManager` first, then the lockfiles) and only JavaScript workspaces have a recipe, because nothing AutoBump rewrites elsewhere invalidates a lockfile. Yarn Classic is skipped with a warning: it has no install mode that resolves without also linking and running install scripts. An operator carrying the old key is told by name what to write instead.
- **BREAKING CHANGE:** split `configs/autobump.yaml` into the defaults AutoBump ships and `configs/autobump.example.yaml`. The shipped file is now merged into every run, so it can no longer carry the placeholder credentials and the example `projects` list it used to: `gitlab_access_token: 'glpat-TOKEN'` would have become the *effective* token for every operator who keeps none of their own, shadowing `CI_JOB_TOKEN` in GitLab CI, and the three example paths would have made `autobump run` walk directories that belong to the documentation. Copy the example file instead.
- changed the Go module dependencies to their latest versions

### Fixed

- honoured the global `changelog_path`. It was decoded and never read, so the setting the README documented as applying to every project did nothing; `resolveChangelogPath` now falls back to it when the project entry does not name one.
- stopped refreshing a Yarn Classic project with npm. Detecting Classic now ends the search rather than falling through to the next lockfile marker: a repository carrying a v1 `yarn.lock` beside a stale `package-lock.json` is still a Yarn project, and the refresh would have written it a lockfile it has no business carrying.
- stopped resolving the global configuration from the working directory. AutoBump normally runs with the repository it is releasing as the working directory, and that repository may carry its own `.autobump.yaml` for per-project overrides — so when the operator kept no configuration in their home directory, the project's file was adopted as the *global* one. That is not a reordered preference, it is a substitution, and three things followed from it. The project's overrides stopped being overrides: they are meant to be layered onto the global configuration, and as the global configuration they replaced AutoBump's published defaults for every other language along with them. `SanitizeUntrustedLanguages` never ran, so refresh commands declared by the project were honoured — they are executables run with the release credentials, and the project path strips them for exactly that reason. And the file was decoded with `KnownFields`, although a project file is allowed to be partial, so a valid project-only key aborted the release rather than being ignored. The global configuration now comes from `-c`, then the operator's home directory, then AutoBump's published default; a per-project `.autobump.yaml` is merged on top of it through the path that sanitizes it, and is never read as the global configuration. An operator who kept theirs in the working directory rather than in `$HOME` should name it with `-c`.

### Removed

- **BREAKING CHANGE:** removed the `local` subcommand. `autobump .` and `autobump /path/to/repo` are the single-repository form, and `autobump` with no arguments still prints help. `autobump local` is kept hidden and deprecated rather than deleted outright: without it the bare word would fall through to the root command's positional argument and be read as a path, so the error would say that `./local` does not exist rather than that the command is gone.
- removed a nil dereference in the default-configuration fallback, reachable when the published default was named with `-c` and carried no `languages` key. The branch that held it is gone: the built-in defaults are the base of every run, so the languages map can no longer be empty by the time it is read.

### Security

- kept the decision to run a package manager with the operator. `refresh` and `cleanup_stale_branches` are read from a repository's own `.autobump.yaml` only when they are `false`: a project may switch either **off**, never on. Owning the argv was only half of what made `refresh_commands` untrusted — the other half is whether anything is executed at all, and a package manager resolving a lockfile still runs what the cloned repository supplies. The recipes now say so too: pnpm calls `.pnpmfile.cjs` hooks during resolution (`--ignore-pnpmfile`) and Yarn's launcher execs whatever `yarnPath` in the project's own `.yarnrc.yml` names (`YARN_IGNORE_PATH=1`), and no `--ignore-scripts` reaches either. The cleanup half is a bug in its own right: `--skip-cleanup` is applied before the project layer, so an enable arriving there silently overrode the flag and deleted branches the operator had asked to keep.

## [2.38.1] - 2026-08-28

### Changed

- changed the Claude workflows to call the reusable workflows in `rios0rios0/pipelines` instead of `rios0rios0/.github`, which is where every other reusable workflow and composite action already lives, and renamed them to `claude-review.yaml` and `claude-mention.yaml`, matching the `reusable-claude-review.yaml` / `reusable-claude-mention.yaml` definitions they call
- changed the Go module dependencies to their latest versions

### Fixed

- fixed the global configuration being read out of the repository being released. The config search checked the working directory before the home one, and AutoBump normally runs with the repository it is releasing as the working directory -- a repository that may legitimately carry its own `.autobump.yaml` for per-project overrides. That file was therefore picked as the *global* config, and every setting AutoBump honours only from the operator's own file was dropped with nothing to notice: the project file's `version_files` still applied, so the bump rewrote the version files and the release looked correct. What went missing was `refresh_commands`, so the lockfile that derives from those version files was never regenerated, and the first CI job running an immutable install rejected the very release the pull request existed to validate. The operator's home directory is now searched first and on its own, through gitforge's `FindGlobalConfigFile`; the previous wider search is kept as a fallback, so an operator who keeps no config in their home directory -- and therefore has no operator-level settings to lose -- sees no change
- kept the `.changes/unreleased/` directory in the release commit by staging a `.gitkeep` alongside the consumed fragments. Git tracks files rather than directories, so removing the last fragment also removed the directory — and with it the layout AutoBump detects [chlog](https://github.com/luizjhonata/chlog) by, leaving the next run to read the permanently empty `[Unreleased]` section as "nothing to release" and a contributor to recreate the directory before `chlog new` would work again.
- restored the `id-token: write` permission on both Claude workflow callers. Without it the caller grants less than the reusable workflow declares, which GitHub rejects before the job starts -- runs ended in `startup_failure`. The action needs the scope because `setupGitHubToken()` exchanges a GitHub OIDC token for the GitHub App token it posts with, unless a `github_token` is passed explicitly.

### Removed

- removed the unused `id-token: write` permission from the Claude workflow callers, and changed `claude-review.yaml`'s display name to `Claude Review` so it matches its file name and its `Claude Mention` sibling. `anthropics/claude-code-action` needs `id-token: write` only for workload identity federation or the Bedrock / Vertex / Foundry OIDC paths; these authenticate with `claude_code_oauth_token`, so the scope allowed minting OIDC tokens for any audience without ever being used.

## [2.38.0] - 2026-08-26

### Added

- added a tailored `code-review` skill under `.github/skills/` so GitHub Copilot reviews changes against the [rios0rios0/guide](https://github.com/rios0rios0/guide/wiki) standards and this repository's own load-bearing invariants

### Changed

- changed the changelog to [chlog](https://github.com/luizjhonata/chlog) fragments: a change now writes its own YAML file under `.changes/unreleased/` through `chlog new --kind <Kind> --body "..."`, and `CHANGELOG.md` is GENERATED from them at release time by `chlog batch auto && chlog merge`. That is the one thing a single shared file cannot do — two branches each adding an entry no longer touch the same lines, so a rebase that used to conflict on `CHANGELOG.md` now conflicts on nothing. The `[Unreleased]` section was empty, so nothing had to be carried across. AutoBump already reads the fragments directly, so the release flow is unchanged.
- changed the Go module dependencies to their latest versions
- changed the repeated test bodies of the changelog rules into tables. The rule tests differ only in what goes in and what has to come out, and SonarCloud normalises literals before comparing token streams — so a dozen structurally identical subtests read as duplicated code no matter how different their content was. Duplication on the new code goes from `13.4%` to none

### Fixed

- fixed `DefaultChlogConfig()` returning `major` for `Changed` and `Removed` while its own doc comment promised "chlog's own defaults". chlog moved both kinds to `minor` and no longer has an `autoMajor` constant at all, so the mirror had drifted from the tool it mirrors. No behaviour changes -- AutoBump derives the bump from the rendered Keep a Changelog sections and never reads the `auto` field -- but a stale mirror is exactly the kind of thing the next reader trusts
- fixed a fragment created with `chlog new --breaking` releasing as a minor version. chlog stores the flag only to force a major bump when it picks the version itself and never renders a marker, while AutoBump reads the bump off the rendered Keep a Changelog lines — so the flag was read by nobody. The entry is now written as `**BREAKING CHANGE:** <body>`, and a body that already opens with a breaking-change marker — in any spelling, including a doubled one — is not given a second one
- fixed a section heading written at the wrong depth or in the wrong casing — `#### added` — silently dropping every entry underneath it from the release, since the renderer buckets entries by the exact string `### Added`
- fixed an entry spanning several lines being torn apart by the release. Continuation lines were judged as entries of their own, so a wrapped sentence whose second line opened with a verb was published as an orphan under another section, and the ordering of the section it left was broken as well. An entry now moves as a unit
- fixed the `main` pipeline, which every repository's `sast:gitleaks` job had been failing since the code-review skill landed: the skill's own security bullet listed credential prefixes verbatim to warn against writing them, and the scanner's second pass matches those prefixes on their own, so the warning tripped the rule it was describing. The bullet now names the vendors instead, and the commit that carried the original wording is allowlisted by fingerprint in `.gitleaksignore`, because the scan walks the whole history reachable from `HEAD` and no edit at the tip can clear a past commit. No credential was ever committed.
- fixed the changelog rules — deduplication, near-duplicate collapsing, verb-based reclassification, heading repair and ordering — running only on the SemVer path. They now run at `readChangelogLines`, the single boundary every changelog read passes through, which is what applies them to the two cases that never had them: chlog fragments, where each change is written alone in its own file and nothing else ever sees the pending set side by side, and fork versioning, which rewrites the section without consulting the SemVer pipeline the rules used to live inside
- fixed the pull request checklist, which told contributors to run `go test` even though the repository documentation says to never call `go test` directly and to validate with `make lint`, `make test` and `make sast`

## [2.37.0] - 2026-08-25

### Added

- added `refresh_commands` to the language configuration, so a project can regenerate the files that derive from its version files — a lockfile above all — inside the bump commit. AutoBump rewrites version files by regex and never ran a package manager, so a bump that moved the range one workspace package declares on its sibling left `yarn.lock` holding the old resolution descriptor, and the first CI job running `yarn install --immutable` rejected the release the pull request was opened to validate. The commands run after the rewrite, only the files they declare are staged, and a failure aborts the release rather than opening a pull request that cannot pass

### Changed

- changed 300 subtests to call `t.Parallel()`, matching the parent that already declared it. `tparallel` had been reporting every one of them the moment the files stopped being hidden behind the tag
- changed the Go module dependencies to their latest versions
- changed the repeated setup across the test suite into tables and helpers — the run-controller, project-override, config-discovery, fork-versioning, chlog-ordering, URL-parsing, provider-validation and version-file cases. Those blocks were duplicated before this branch touched them; adding one line inside each is what made SonarCloud count them as new. Several now assert more than they did: every `BuildGitforgeRepo` case checks `Project` and `RemoteURL` rather than only the fields it happened to remember, and every chlog case checks kind and body together

### Fixed

- fixed `refresh_commands: []` reading as an omission rather than as a deliberate clear, which left a project unable to opt out of a refresh its language configured for everyone
- fixed `TestFindProjectConfigFile` asserting with `assert.YAMLEq` on two file *paths*, which parses each as a YAML scalar and therefore passed regardless of what `FindProjectConfigFile` returned. It is `assert.Equal` now, and preference is checked against all three alternative names rather than two
- fixed `TestVersionCommand` racing against itself. Both of its cases assign the `AutobumpVersion` package global and swap `os.Stdout`, which is process-wide, while the function declared `t.Parallel()`; the race detector reports it as soon as the file is visible. It is serial at both levels now, and every other test that cannot be parallel says why in a comment on the function rather than in a `//nolint:tparallel` or `//nolint:paralleltest` directive, where no reader looks — `paralleltest` is not even an enabled linter here, so those two directives were inert
- fixed a refresh command being able to outlive its timeout. The 10-minute context only ever governed the process AutoBump started, so a command that left a descendant running — one `sh -c` away — kept the output pipe open and blocked the call for as long as that descendant lived. The command now runs in its own process group and the group is killed on cancellation, with `WaitDelay` bounding the read at 10 seconds after the command itself exits
- fixed the `errcheck`, `testifylint`, `unparam`, `usetesting`, `reassign`, `unlambda` and `nolintlint` findings the tag had been hiding from `make lint`: the four builders' unchecked type assertions now go through one `cloneBase` helper that panics on a mismatch instead of returning a nil builder, error assertions use `require`, two helpers no longer return a value nobody reads, and a temporary directory is `t.TempDir()`

### Removed

- removed the `//go:build unit` constraint from every unit test and the `integration || unit || test` one from the `entitybuilders`, so `go test ./...` and an IDE's run button execute the suite the pipeline has been executing all along. The tag never gated anything: an untagged file compiles under a `-tags` build too, so phase 1 (`-tags test,unit`) is unaffected, and phase 2 selects only the packages where the `integration` tag makes a test file *appear*, so nothing runs twice. `//go:build integration` remains the right tag for a test that needs real infrastructure

### Security

- restricted `refresh_commands` to the operator's global configuration. `loadProjectConfigOverrides` reads `.autobump.yaml` out of the repository being released, which in `run` mode is one AutoBump discovered rather than one anybody vetted, so a command declared there would have executed with the runner's provider credentials. `SanitizeUntrustedLanguages` drops any non-empty list arriving on that path; an empty list still passes, because clearing only ever removes execution and a project has to be able to opt out

## [2.36.3] - 2026-08-24

### Changed

- changed struct literals and `errors.As` calls to the Go 1.27 forms required by the `modernize` linter
- changed the Go module dependencies to their latest versions
- changed the Go version to `1.27.0` and updated all module dependencies
- refreshed `.github/copilot-instructions.md` to reflect the Go `1.27.0` version bump

### Fixed

- fixed `make test` and `make sast` leaving generated reports (`reports/`, `coverage.txt`, `coverage.xml`, `cobertura.xml`, `junit.xml`) as untracked files by adding them to `.gitignore`

## [2.36.2] - 2026-08-17

### Changed

- changed the Go module dependencies to their latest versions

## [2.36.1] - 2026-08-16

### Changed

- changed the Go module dependencies to their latest versions

## [2.36.0] - 2026-08-15

### Added

- added Dart and Flutter support, detecting a project by its `pubspec.yaml` and bumping the `version` field there. A Flutter build number is carried across the release and incremented (`1.2.3+7` → `1.3.0+8`), preserving zero padding, because Google Play and App Store Connect reject an upload whose build number did not increase — dropping it would turn a version bump into a release that cannot ship. A manifest without one keeps none, which is what pub.dev packages want. The `^version:` anchor is what protects the SDK constraint and the dependency constraints, every one of which is indented while the package's own version is not

### Changed

- changed the `langforge` dependency from a commit pseudo-version to the released `v1.0.0`. The Dart support above needed `pkg/infrastructure/languages/dart`, which no published version carried, so the pin had to name a commit until langforge cut a release; it now names a tag like every other dependency. `v1.0.0` removes the per-ecosystem `Provider` structs and the two Java runtime managers, neither of which this repository ever named — it uses `NewDefaultRegistry`, `ClassifyFileByExtension`, the `Language` constants and `dart.BumpBuildNumber`, all unchanged
- changed the Go version to `1.26.6` and updated all module dependencies
- changed the version-file rewrite to resolve its exceptions through a `versionFileHooks` table keyed by file name, instead of branching inside the substitution loop. `pom.xml` keeps masking its `<parent>` block exactly as before and `pubspec.yaml` joins it, so the next exception is a map entry rather than another condition in the engine

## [2.35.6] - 2026-08-13

### Changed

- changed the Go module dependencies to their latest versions

## [2.35.5] - 2026-08-12

### Changed

- changed the Go module dependencies to their latest versions

## [2.35.4] - 2026-08-11

### Changed

- changed the Go module dependencies to their latest versions

## [2.35.3] - 2026-08-07

### Changed

- changed the Go module dependencies to their latest versions

## [2.35.2] - 2026-08-04

### Changed

- refreshed `.github/copilot-instructions.md` to document chlog detection support, list `chlog.go` and `cleanup.go` in the repository structure, and correct the Go version to 1.26.5

## [2.35.1] - 2026-07-30

### Changed

- changed the Go module dependencies to their latest versions

## [2.35.0] - 2026-07-28

### Added

- added detection and release support for projects using [chlog](https://github.com/luizjhonata/chlog), which keeps pending changes as one YAML file per change under `.changes/unreleased/` instead of in `CHANGELOG.md`. Those repositories have a permanently empty `[Unreleased]` section, so AutoBump used to skip them silently while real unreleased work was waiting. The fragments are now folded into the release, merged with anything already written by hand in `[Unreleased]`, and deleted in the same commit that publishes their content. Detection needs no configuration and no `chlog` binary on the runner, and the `changelogPath` declared in `.chlog.yaml` is honoured
- added the `detect_chlog` configuration key to turn that detection off. Detection is opt-out, so it runs unless it is explicitly disabled, and the key works at both the global and per-project level

## [2.34.0] - 2026-07-27

### Added

- added an automatic cleanup of the bump branches left behind by earlier runs: before creating the branch for a release, AutoBump now deletes every remote branch carrying the bump prefix and closes (on Azure DevOps, abandons) the pull request attached to each one. Unattended runs no longer pile up abandoned release branches when nobody reviews and merges them. Merged and unmerged branches are treated alike, because the branch needed for the current release is recreated immediately afterwards
- added the `bump_branch_prefix` configuration key to customise the `chore/bump-` branch prefix. The same value drives branch creation and cleanup, so the two can never match different branches
- added the `cleanup_stale_branches` configuration key and the `--skip-cleanup` flag to turn that cleanup off. Cleanup is opt-out, so it runs unless it is explicitly disabled; the flag overrides the configuration for a single run

### Changed

- changed cleanup to run only once a bump is known to be needed, so a pull request is never closed without a replacement being opened for it
- changed the Go module dependencies to their latest versions
- changed the sample configuration to show `cleanup_stale_branches: false`, since the key is opt-out and `true` is the one value that has no effect

### Fixed

- fixed cleanup deleting a stale branch even when closing its pull request had failed, which stranded an open pull request whose source branch no longer existed. Because cleanup only considers branches that still exist, no later run would have seen it to retry the close; the branch is now kept so the pair stays retryable. Only a genuine close failure keeps a branch: one with no pull request at all is still deleted, since having nothing to close is a no-op rather than a failure, and a missing token also still deletes, because without one no pull request was ever opened to strand
- fixed the Gitleaks stage failing every build on `main`. The allowlisted fingerprints in `.gitleaksignore` embed the hash of the commit a finding came from, so when a rebase moved the commit holding the `README.md` token placeholder, the entries stopped matching and the long-suppressed false positive came back. Re-pointed both of them at the commit's current hash
- fixed the pull request close call running without a deadline, so an unresponsive provider could stall a release behind cleanup. Each close is now bounded, keeping cleanup best-effort

## [2.33.2] - 2026-07-16

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed the `delivery:binary` pipeline job failing and publishing a release with no binaries attached, by pointing GoReleaser at `./cmd/autobump` explicitly. The shared pipeline detects the entry point by grepping for a line starting with `func main()` and taking the first hit, which since the Swagger version-bumping tests is the sample program embedded in `internal/domain/commands/update_version_test.go` rather than `cmd/autobump/main.go`. It built `internal/domain/commands`, a package with no `main` function, so release `2.33.1` shipped with zero assets and `autobump self-update` had nothing to download

### Security

- hardened test-fixture directory permissions from `0o755` to owner-only `0o700` in the update-version and process-repo tests, resolving the Semgrep `incorrect-default-permission` CI failures (a directory needs the owner execute bit, so the rule's `0o600` file threshold is documented as inapplicable and suppressed per line)

## [2.33.1] - 2026-07-14

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed the `sast:gitleaks` pipeline job failing on every `main` build by allowlisting the GitLab token placeholder documented in `README.md` for both detection passes: it was suppressed only under the rule id used by the default ruleset, while the second pass reports the same match under a different rule id

## [2.33.0] - 2026-07-13

### Added

- added Swagger/OpenAPI version bumping for Go projects: when an API documented with `swaggo` carries an `@version` annotation in its entrypoint (`main.go`, `cmd/main.go`, or `cmd/*/main.go`) or generated docs artifacts (`docs.go`, `swagger.json`, `swagger.yaml` under `docs/`, `cmd/docs/`, or `cmd/*/docs/`), the new version is now written to those files alongside the changelog

### Changed

- changed the Go module dependencies to their latest versions
- changed the Go version to `1.26.5` and updated all module dependencies
- changed version file discovery to skip files whose content does not match any configured version pattern, so files without a version marker (e.g. a `main.go` without Swagger annotations) are no longer rewritten in place nor listed in the pull request description
- refreshed `.github/copilot-instructions.md` to document `langforge` as the primary language-detection dependency and correct the three-stage `DetectProjectLanguage` fallback

## [2.32.14] - 2026-07-03

### Changed

- changed the Go module dependencies to their latest versions

## [2.32.13] - 2026-07-02

### Changed

- changed the Go module dependencies to their latest versions

### Security

- replaced `secrets: inherit` with an explicit `CLAUDE_CODE_OAUTH_TOKEN` pass-through in the Claude Code workflows to satisfy the `secrets-inherit` least-privilege check

## [2.32.12] - 2026-06-24

### Changed

- changed the Go module dependencies to their latest versions

## [2.32.11] - 2026-06-22

### Fixed

- fixed the commit author identity in `autobump local` (and `autobump .`): `user.name` and `user.email` are now read from the repository's local Git config first, falling back to the global `~/.gitconfig`, instead of always using the global identity
- fixed the release pipeline being blocked by a Gitleaks false positive on an example GitLab token in the `README.md` Git history, which had prevented new releases (and therefore `self-update`) from being published

## [2.32.10] - 2026-06-18

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed SSH commit signing ignoring a configured `gpg.ssh.program` (such as 1Password's `op-ssh-sign-wsl`): the value was read as a flat `gpg.ssh` section instead of the `[gpg "ssh"]` subsection, so signing always fell back to `ssh-keygen` and failed where the private key is only reachable through the configured signer

## [2.32.9] - 2026-06-09

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to correct the Go version to `1.26.4`

## [2.32.8] - 2026-06-03

### Changed

- changed the Go version to `1.26.4` and updated all module dependencies
- refreshed `CLAUDE.md` to correct the version-file list (Go and Terraform rely on git tags, Python bumps `__init__.py`; `go.mod`/`pyproject.toml` are detection markers, not bumped files)

## [2.32.7] - 2026-05-25

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to remove phantom `DeduplicateEntries` and `UpdateSection` functions, add real changelog functions (`ProcessNewChangelog`, `SortChangelogEntries`, `IsChangelogUnreleasedEmpty`), and correct `changelog.go` description

## [2.32.6] - 2026-05-22

### Changed

- changed the Go module dependencies to their latest versions

## [2.32.5] - 2026-05-20

### Changed

- changed the Go module dependencies to their latest versions

## [2.32.4] - 2026-05-19

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to correct Go version, add `fork_version.go` to repo structure, and update test files section
- refreshed `CLAUDE.md` to document fork versioning modes and per-project `.autobump.yaml` overrides

## [2.32.3] - 2026-05-08

### Changed

- changed the Go version to `1.26.3` and updated all module dependencies

## [2.32.2] - 2026-05-03

### Changed

- changed the Go module dependencies to their latest versions

## [2.32.1] - 2026-05-01

### Changed

- changed the Go module dependencies to their latest versions

## [2.32.0] - 2026-04-30

### Added

- added `versioning` configuration key (global and per-project) supporting `semver`, `fork-dot`, and `fork-dash` modes for fork repositories that follow the Forking Technique
- added fork-aware changelog bumper that increments only the trailing fork digit (e.g. `3.3.0.16` → `3.3.0.17`, `1.21.0-9` → `1.21.0-10`) and skips language-specific version-file rewrites in fork mode
- added per-project propagation of `versioning` through `.autobump.yaml` so forks can opt in without touching the global config

### Changed

- changed `loadProjectConfigOverrides` to also merge the `versioning` field from per-project `.autobump.yaml`, mirroring the existing `changelog_path` merge behavior
- changed the Go module dependencies to their latest versions

## [2.31.6] - 2026-04-29

### Changed

- changed the Go module dependencies to their latest versions

## [2.31.5] - 2026-04-28

### Changed

- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to document `cliforge` dependency, `version`/`self-update` commands, Helm and Terraform language support, and corrected Go version-file handling

## [2.31.4] - 2026-04-24

### Changed

- changed the Go module dependencies to their latest versions

## [2.31.3] - 2026-04-19

### Changed

- changed the Go module dependencies to their latest versions

## [2.31.2] - 2026-04-17

### Changed

- changed the Go module dependencies to their latest versions

## [2.31.1] - 2026-04-16

### Changed

- changed the Go module dependencies to their latest versions

## [2.31.0] - 2026-04-15

### Added

- added Terraform support for detecting `*.tf` and `versions.tf` marker files; versions are managed through git tags (no version file update, same pattern as Go)

### Changed

- changed the Go version to `1.26.2` and updated all module dependencies

### Fixed

- fixed `exhaustive` lint failure by adding the `LanguageRuby` key (introduced in langforge `v0.6.0`) to the `langforgeAliases` lookup map

## [2.30.0] - 2026-04-14

### Added

- added automatic version check on CLI startup using `CheckForUpdates`

### Changed

- changed the Go module dependencies to their latest versions

## [2.29.0] - 2026-04-03

### Added

- added `self-update` command that downloads and installs the latest release from GitHub
- added `version` command that prints the build-time version to stdout

### Changed

- changed `cliforge` import paths to match the new `pkg/` restructured package layout
- changed the Go module dependencies to their latest versions

## [2.28.0] - 2026-03-31

### Added

- added Helm chart support for detecting `Chart.yaml` and updating the `version` field during release

### Changed

- changed the Go module dependencies to their latest versions

## [2.27.0] - 2026-03-30

### Added

- added `exclude_forks` and `exclude_archived` configuration options to skip fork and archived repositories during discovery

## [2.26.0] - 2026-03-26

### Added

- added comprehensive unit test suite covering domain commands, entities, support utilities, infrastructure repositories, controllers, and DI wiring (276 tests, 64% coverage)
- added configurable changelog file path via `changelog_path` in project config and per-project `.autobump.yaml`
- added extended test coverage for controllers, repositories, commands, and CLI packages (57.7% to 74.9% overall coverage)

### Fixed

- fixed alphabetical sorting of changelog entries within each section
- fixed Gradle `build.gradle` version updates: `regex` is anchored to line start to avoid matching plugin version declarations, and handles both quote styles with or without `=` sign
- fixed Maven `pom.xml` version updates: regex now matches versions with suffixes (e.g., `-SNAPSHOT`, `-RELEASE`), skips the `<parent>` block, and only replaces the first project-level `<version>` tag

## [2.25.1] - 2026-03-24

### Changed

- changed the Go module dependencies to their latest versions

## [2.25.0] - 2026-03-23

### Added

- added auto-detection of common SSH agent sockets (1Password, standard `ssh-agent`) when `SSH_AUTH_SOCK` is not set
- added SSH authentication configuration with `ssh_key_path`, `ssh_key_passphrase`, and `ssh_auth_sock` fields for push operations

### Fixed

- fixed `setupChangelog()` so that it commits and pushes a newly created `CHANGELOG.md` before continuing, then exits cleanly for that run
- fixed changelog template to remove bare `-` placeholder lines that previously confused `IsUnreleasedEmpty()`
- fixed handling of missing `CHANGELOG.md` across all tag scenarios (no tags, lightweight tags, annotated tags) to avoid crashes

## [2.24.0] - 2026-03-20

### Added

- added per-project `.autobump.yaml` override support for batch mode (`autobump run`), allowing individual projects to customize language detection and version file patterns

## [2.23.1] - 2026-03-19

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed changelog processing truncating older version history when an entry mentions `[Unreleased]` as text (e.g., comparison links or changelog validation entries)

## [2.23.0] - 2026-03-17

### Added

- added deep-merge for the `languages` configuration key, allowing project-level configs to extend defaults instead of replacing them

## [2.22.2] - 2026-03-17

### Changed

- changed `gitforge` dependency to `v0.6.2`, adding support for SSH config aliases in GitHub URL parsing
- changed `langforge` dependency to `v0.3.1`

## [2.22.1] - 2026-03-16

### Changed

- changed `gitforge` dependency to `v0.6.0`, picking up fixes for GPG passphrase prompt in CI and branch checkout with unstaged changes

## [2.22.0] - 2026-03-13

### Added

- added Maven `pom.xml` version file support for Java projects

### Changed

- changed the Go module dependencies to their latest versions

## [2.21.0] - 2026-03-12

### Added

- added `--verbose` / `-v` persistent flag and `DEBUG` env var support for debug log level
- added colorful logging with `ForceColors` and `FullTimestamp` configuration

### Changed

- changed `logrus` import alias from `log` to `logger` across all files to follow Go logging conventions
- changed `serviceTypeName()` to use `gitforge`'s shared `ServiceTypeToProviderName()`, eliminating duplicated provider name mapping
- changed CLI structure to match `autoupdate` pattern: `local` for single-repo, `run` for batch/discover
- changed commit signing resolution to use `gitforge`'s shared `ResolveSignerFromGitConfig()`, eliminating duplicated GPG/SSH signer logic
- changed PR creation logging to include PR ID and URL
- changed PR description from plain text to structured Markdown with Summary, Changes, and Review Checklist sections
- changed push logic to use `gitforge`'s shared `PushWithTransportDetection()`, eliminating duplicated SSH/HTTPS detection and auth retry loop
- changed root command to show help by default (use `autobump local` or `autobump .` for single-repo)
- changed the Go version to `1.26.1` and updated all module dependencies
- merged `batch` and `discover` into unified `run` command that auto-detects mode from config

### Deprecated

- deprecated `batch` subcommand (use `run` instead; hidden alias with warning)
- deprecated `discover` subcommand (use `run` instead; hidden alias with warning)

## [2.20.0] - 2026-03-09

### Added

- added `gpg_key_passphrase` config option and `GPG_PASSPHRASE` env var support for non-interactive GPG key decryption in CI environments

### Changed

- updated `gitforge` dependency with fixes for GPG key format detection, Azure DevOps PR creation, and passphrase support
- updated `langforge` dependency to `v0.2.0` with Dockerfile and pipeline detection support

## [2.19.1] - 2026-03-06

### Changed

- changed all `gitforge` import paths to the new DDD `pkg/` structure (e.g. `infrastructure/git` → `pkg/git/infrastructure`)
- changed the Go module dependencies to their latest versions
- replaced inline `buildGitforgeRepo` URL parsing logic with `gitforge`'s `ParseRemoteURL` to consolidate duplicated code
- replaced local `ProviderConfig` struct and `resolveToken()` with `gitforge`'s `configEntities.ProviderConfig` type alias and `ResolveToken()` method
- replaced local changelog processing functions (~550 lines) with thin wrappers delegating to `gitforge`'s `Changelog` struct
- replaced local language detection logic (extension matching, `HasMatchingExtension`) with `langforge`'s `ClassifyFileByExtension` and `LanguageRegistry.Detect` to centralize language abstractions
- replaced raw struct literals in tests with `testkit` builders for consistent test data construction
- updated `GitOperations` initialization from global `SetAdapterFinder` to constructor injection via `NewGitOperations`
- updated commit signing code from `SigningOptions` struct to `CommitSigner` interface pattern using `NewSSHSigner` and `NewGPGSigner`

### Fixed

- fixed `exhaustive` finding by adding missing `Language` keys to `langforgeAliases` map
- fixed `typecheck` finding by removing stale `export_test.go` that referenced functions moved to `gitforge`

## [2.19.0] - 2026-02-14

### Added

- added `AdapterFinder` interface in git utilities to break import cycles between infrastructure packages
- added `github.com/rios0rios0/testkit` dependency for test builders
- added `go.uber.org/dig` dependency for dependency injection
- added entity builders (`RepositoryBuilder`) following `testkit` `BaseBuilder` pattern in `test/domain/entitybuilders/`
- created `SingleController`, `BatchController`, and `DiscoverController` as cobra CLI adapters
- introduced `AppInternal` to aggregate all controllers via DIG injection
- introduced `Controller` interface with `GetBind()` and `Execute()` following separation of concerns principles

### Changed

- extracted `ProcessRepo`, `IterateProjects`, and `DiscoverAndProcess` into `internal/domain/commands/`
- moved all code under `internal/` package for proper Go encapsulation
- moved config types (`GlobalConfig`, `ProjectConfig`, etc.) into `internal/domain/entities/`
- moved entry point from `main.go` to `cmd/autobump/main.go` with separate `dig.go` for DI bootstrap
- refactored entire project to follow DDD/Clean Architecture patterns
- replaced manual registry-based dependency injection with `go.uber.org/dig` container
- restructured domain layer into `entities/`, `commands/`, and `repositories/` packages
- restructured infrastructure layer into `controllers/` and `repositories/` packages

## [2.18.0] - 2026-02-12

### Added

- added `discover` CLI command that automatically queries GitHub, GitLab, and Azure DevOps APIs to find all repositories in configured organizations, removing the need to manually list projects in the YAML file
- added `providers` configuration section with support for `type`, `token` (inline, `${ENV_VAR}`, or file path), and `organizations` fields
- added `RepositoryDiscoverer` domain interface and factory-based `DiscovererRegistry` for provider-agnostic repository discovery
- added Azure DevOps discoverer that lists all projects then all repositories per project via REST API
- added changelog entry deduplication that removes exact duplicates and merges semantically overlapping entries using token-based similarity
- added comprehensive unit tests for changelog processing and deduplication logic following BDD standards
- added GitHub discoverer with `ListByOrg` pagination and `ListByUser` fallback
- added GitLab discoverer with `ListGroupProjects` pagination (including subgroups) and user projects fallback

### Changed

- moved CLI commands to use `RunE` instead of `Run` with `log.Fatalf`, centralizing exit behavior in `main`
- refactored `ProcessNewChangelog` to deduplicate entries before generating the initial release section
- refactored the entire project from a flat `cmd/autobump/` monolith into a layered architecture (`domain`, `config`, `application`, `infrastructure`, `cmd`, `internal/support`), fixing the GoReleaser "missing main function" error
- replaced `panic` in provider registry with lazy initialization of an empty registry
- replaced `regexp.MustCompile` with `regexp.Compile` for user-configurable version file patterns to fail gracefully instead of panicking

### Fixed

- fixed `CHANGELOG.md` template download to return an error instead of silently writing an empty file
- fixed potential nil pointer dereference in `CommitObject` error path when retrieving the latest tag date

### Removed

- removed redundant `branchExists` helper in Azure DevOps adapter, using `gitutil.CheckBranchExists` instead

## [2.17.3] - 2026-02-10

### Changed

- corrected the issue without having the `main.go` file in the root

## [2.17.2] - 2026-02-09

### Changed

- upgraded Go version to `1.25.7` and all dependencies

## [2.17.1] - 2026-02-07

### Fixed

- fixed GitLeaks false positives on the documentation files

## [2.17.0] - 2026-02-07

### Added

- added testing for Azure DevOps package and functions

### Changed

- upgraded Go version to `1.25.6` and all dependencies

### Removed

- removed the file version YAML configuration from GoLang since it doesn't have it

## [2.16.0] - 2025-12-16

### Added

- added `PullRequestExists` method to Azure DevOps, GitLab, and GitHub adapters
- added a feature to check if PR exists when the branch already exists and create PR if missing

### Changed

- changed branch existence check to include remote branches (not just local)
- changed changelog processing to bump directly to `1.0.0` when no previous version exists (instead of calculating)
- changed version file handling to warn instead of error when no version files are found for detected language
- corrected lint issues within the repository

### Fixed

- fixed Azure DevOps URL parsing to correctly extract repository name from `/_git/{repo}` path
- fixed context timeout in Azure DevOps API calls (was using nanoseconds instead of seconds)
- fixed GPG key file handling that caused the "file already closed" error by reading the entire file into memory
- fixed shallow clone issue by removing `Depth: 1` option that caused "object not found" push errors

## [2.15.1] - 2025-12-16

### Changed

- corrected Azure DevOps cloning strategy to avoid errors while using tokens

## [2.15.0] - 2025-12-16

### Added

- added a feature to enable pull request creation using personal access tokens with GitHub
- added unit and integration tests for core components

### Changed

- changed the configuration merging method to correctly merge nested fields and avoid unintended overwrites
- updated code to satisfy `golangci-lint` linters and improve code style

### Fixed

- fixed to ensure changelog section ordering: `Fixed` now appears before `Removed`
- fixed to prevent nil pointer dereference when opening repositories
- fixed typo in authentication method selection

### Removed

- remove redundant release pipeline

## [2.14.0] - 2024-03-01

### Added

- added the feature to automatically fix incorrect section heading levels

## [2.13.0] - 2024-02-13

### Added

- added the workflow to have a complete pipeline with security and quality checks

### Changed

- changed to increment the version number only by one since it is the most common practice and eliminates discontinuity in the version numbers

### Fixed

- fixed the error where `-` characters are not replaced with `_` in the project names
- fixed the issue where some sections are left out in the `CHANGELOG.md` file

## [2.12.0] - 2024-01-25

### Added

- added the feature to read project names from the language's configuration file

### Changed

- refactored the project to remove warnings from `golangci-lint`

## [2.11.0] - 2024-01-23

### Added

- automatically try all authentication methods for Git cloning and pushing
- exit with an error code when batch processing fails

### Fixed

- fixed incorrect logic in the project processing phase that causes the program to quit early

## [2.9.1] - 2024-01-18

### Fixed

- downgraded `go-git` to v5.9.0 so the GitHub Actions pipeline can compile the program

## [2.9.0] - 2024-01-15

### Added

- created the feature to add the new version when the `CHANGELOG.md` doesn't have a previous version

### Changed

- changed the main method to create the `CHANGELOG.md` file if it doesn't exist
- corrected the breaking change prefix (it hasn't been detected before)
- made changelog processing adhere to keep a changelog version 1.1.0 standard
- upgraded all libraries to the latest version avoiding security issues

## [2.8.3] - 2023-10-03

### Changed

- corrected the issue with the regex for C# projects in the `.vdproj` files (final fix)

## [2.8.2] - 2023-10-03

### Changed

- corrected the issue with the regex for C# projects in the `.vdproj` files

## [2.8.1] - 2023-10-01

### Changed

- corrected the configuration merging without the `reflect` library

## [2.8.0] - 2023-10-01

### Added

- added Go support with a nonexistent version file (because Go doesn't have a version file)
- added support to Azure DevOps and support to have Azure DevOps token in a file
- added the `.editorconfig` file to handle the file formatting
- added the `CHANGELOG.md` file to clarify the releases
- added the feature to download the default configuration when the language detection is not present
- added the feature to read the configuration from the default repository URL
- added the feature to read the GPG keys from the default keyring

### Changed

- changed the `Makefile` to use build when the installation command is called
- changed the configuration file finding and reading to accept from the repository default configuration

### Removed

- removed the `Makefile` unnecessary `install` command

## [2.1.0] - 2023-09-06

### Added

- added feature to append the next version to bump branch name

### Changed

- fixed `CHANGELOG.md` patch number calculations

## [2.0.0] - 2023-09-05

### Added

- added the feature to avoid empty bumps

### Changed

- **BREAKING CHANGE**: changed to add support for C# and JavaScript/TypeScript

## [1.5.1] - 2023-08-09

### Changed

- fixed the errors in incrementing the version numbers

## [1.5.0] - 2023-08-04

### Added

- added support for per-file version patterns

### Changed

- fixed `CHANGELOG.md` key section orders

## [1.4.1] - 2023-08-03

### Changed

- fixed the error when a wrong version file path is given

## [1.4.0] - 2023-08-03

### Added

- added support for `DCO sign-off` to commit messages

## [1.3.0] - 2023-08-03

### Added

- added support for reading GitLab tokens from a file

## [1.2.1] - 2023-08-03

### Changed

- changed to assume an empty GPG key password when the interactive terminal is unavailable

## [1.2.0] - 2023-08-02

### Added

- added support for the project access token

## [1.1.1] - 2023-08-02

### Changed

- fixed the issue of not using `CI_JOB_TOKEN` while pushing over HTTPS

## [1.1.0] - 2023-07-31

### Added

- added the feature to load version files and patterns from the configuration

## [1.0.3] - 2023-06-30

### Changed

- fixed GitLab CI job token authentication

## [1.0.2] - 2023-06-30

### Changed

- fixed configuration argument for batch subcommand

## [1.0.1] - 2023-06-30

### Changed

- fixed configuration finder conflicting with the argument parser and corrected pipeline commands

## [1.0.0] - 2023-06-30

### Added

- added CI token reading, auto cloning, and a release pipeline for use in the scheduled pipeline
- added configuration validation
- added documentation in the configuration file and `README.md`
- added Java support and fixed package version update
- added language detection and batch processing mode
- added the feature to allow GPG signing
- added the feature to create GitLab Merge Request
- added the Git commit and push functions

### Changed

- changed to use `Cobra` to parse arguments
- fixed newline creation in `CHANGELOG.md`
- fixed the issue of getting the incorrect GitLab project ID
- fixed the skipping of signing if the signing format is SSH
- updated `.gitignore` from GitHub reference file
- updated configuration example to match the new parser
- updated the MR title to comply with naming standards

### Removed

- removed Git commit author overwrite
- removed unnecessary GitLab username and email definition
