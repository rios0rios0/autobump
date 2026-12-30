<h1 align="center">AutoBump</h1>
<p align="center">
    <a href="https://github.com/rios0rios0/autobump/releases/latest">
        <img src="https://img.shields.io/github/release/rios0rios0/autobump.svg?style=for-the-badge&logo=github" alt="Latest Release"/></a>
    <a href="https://github.com/rios0rios0/autobump/blob/main/LICENSE">
        <img src="https://img.shields.io/github/license/rios0rios0/autobump.svg?style=for-the-badge&logo=github" alt="License"/></a>
    <a href="https://github.com/rios0rios0/autobump/actions/workflows/default.yaml">
        <img src="https://img.shields.io/github/actions/workflow/status/rios0rios0/autobump/default.yaml?branch=main&style=for-the-badge&logo=github" alt="Build Status"/></a>
    <a href="https://sonarcloud.io/summary/overall?id=rios0rios0_autobump">
        <img src="https://img.shields.io/sonar/coverage/rios0rios0_autobump?server=https%3A%2F%2Fsonarcloud.io&style=for-the-badge&logo=sonarqubecloud" alt="Coverage"/></a>
    <a href="https://sonarcloud.io/summary/overall?id=rios0rios0_autobump">
        <img src="https://img.shields.io/sonar/quality_gate/rios0rios0_autobump?server=https%3A%2F%2Fsonarcloud.io&style=for-the-badge&logo=sonarqubecloud" alt="Quality Gate"/></a>
    <a href="https://www.bestpractices.dev/projects/12020">
        <img src="https://img.shields.io/cii/level/12020?style=for-the-badge&logo=opensourceinitiative" alt="OpenSSF Best Practices"/></a>
</p>

Automatically update CHANGELOG.md according to the [Keep a Changelog (version 1.1.0)](https://keepachangelog.com/en/1.1.0/) standard and the [Semantic Versioning (version 2.0.0)](https://semver.org/spec/v2.0.0.html) standard,
commit the changes, push the commits, and create a merge request/pull request on GitLab, Azure DevOps, or GitHub.

## Supported Languages

AutoBump supports automatic language detection and version updates for:

- **Dart/Flutter**: Detects via `pubspec.yaml`, updates its `version` field. A Flutter build number is carried across the bump and incremented (`1.2.3+7` → `1.3.0+8`), preserving zero padding, because stores reject an upload whose build number did not increase
- **Go**: Detects via `go.mod`; versions managed through git tags; APIs documented with Swagger (`swaggo`) also get the `@version` annotation in the entrypoint (`main.go`, `cmd/main.go`, or `cmd/*/main.go`) and the generated `docs.go`/`swagger.json`/`swagger.yaml` — or `openapi.json`/`openapi.yaml`, the OpenAPI 3 names the `swag` output is commonly renamed to — (under `docs/`, `cmd/docs/`, or `cmd/*/docs/`) updated; a library released at v2 or later also has its [module path](#go-module-major-versions) moved to the new major
- **Helm**: Detects via `Chart.yaml`, updates the `version` field in `Chart.yaml`
- **Java**: Detects via `build.gradle`, `pom.xml`, updates `build.gradle` and `application.yaml`
- **Python**: Detects via `pyproject.toml`, `setup.py`, updates `__init__.py`
- **Terraform**: Detects via `*.tf`, `versions.tf`; versions managed through git tags (no version file)
- **TypeScript**: Detects via `package.json`, `tsconfig.json`, updates `package.json`
- **C#**: Detects via `*.sln`, `*.csproj`, updates project files

## Installation

### Quick Install

Install `autobump` with a single command:

```bash
curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh
```

Or using wget:

```bash
wget -qO- https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh
```

The script finds the latest release on github.com instead of the GitHub API, so it needs no token,
and it installs the archive only when its SHA-256 matches the `checksums.txt` published with the
release. When the GitHub CLI is installed, it also verifies the archive's build provenance (see
[Build Provenance](#build-provenance)). To read the script before it runs, download it first:

```bash
curl -fsSLO https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh
less install.sh
sh install.sh
```

#### Installation Options

```bash
# Install specific version
curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh -s -- --version 3.2.0

# Install to custom directory
curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh -s -- --install-dir /usr/local/bin

# Show what would be installed without doing it
curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh -s -- --dry-run

# Force reinstallation
curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh -s -- --force

# Install only when the build provenance is verified too
curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh -s -- --attestation require
```

#### Build Provenance

From `3.7.0` on, every release archive carries a GitHub artifact attestation, signed by the
shared Go binary workflow of [rios0rios0/pipelines](https://github.com/rios0rios0/pipelines)
that built it. When the [GitHub CLI](https://cli.github.com/) (`2.51.0` or later) is installed,
the script runs `gh attestation verify` on the archive after the checksum, and installs nothing
unless it proves that this workflow built the archive from `rios0rios0/autobump` on a
GitHub-hosted runner.

`gh` reads the attestation from the `attestation.jsonl` published with the release, so it needs
no token and sends no request to the GitHub API. Every release from `3.8.0` on publishes that
file, and when it cannot be downloaded the script installs nothing, in every mode but `skip`,
unless `gh` holds a token to fetch the attestation from the API instead. Releases published
before the workflow attached the file, `3.7.0` among them, carry none, and for them `gh`
fetches the attestation from the API. The script lets it do that only with a token for
github.com, from `gh auth login` or `GH_TOKEN`: without one, `gh` would draw on the API's
anonymous limit of 60 requests an hour per address, which the jobs of a CI runner pool share. In
GitHub Actions, give the step `GH_TOKEN: ${{ github.token }}` for those releases.

`--attestation` (or `AUTOBUMP_ATTESTATION`) sets what happens when the script cannot verify the
archive:

- `auto` (the default) warns and relies on the checksum alone when `gh` is missing or older than
  `2.51.0`, when a release older than `3.8.0` carries no `attestation.jsonl` and `gh` holds no
  token, and for a release older than `3.7.0` named with `--version`. The latest release is
  never exempted for its age; without a token, though, one older than `3.8.0` is installed on
  its checksum alone, which `require` refuses.
- `require` fails in each of those cases instead, before downloading the archive.
- `skip` never verifies the attestation.

#### Self-Update

From `3.8.0` on, `autobump self-update` verifies the release it installs as the script does. It
checks the archive's SHA-256 against the release's `checksums.txt` and the digest GitHub reports,
and then has `gh attestation verify` prove its build provenance: from the release's
`attestation.jsonl` with no token, or through the API when `gh` holds one. `AUTOBUMP_ATTESTATION`
sets what happens when `gh` cannot verify the archive, with the values `--attestation` takes
above: `auto` warns and relies on the digests alone when `gh` is missing or older than `2.51.0`,
`require` refuses, and `skip` never verifies. A release from `3.8.0` on whose
`attestation.jsonl` cannot be downloaded is refused when `gh` holds no token, in `auto` too. An
archive `gh` does not verify is never installed, and every refusal leaves the running binary
untouched.

### Download with the GitHub CLI

Without the script, for example in CI, the [GitHub CLI](https://cli.github.com/) downloads the
latest release, `sha256sum` checks the archive against the release's `checksums.txt`, and
`gh attestation verify` checks its build provenance (pick the archive for your platform):

```bash
gh release download --repo rios0rios0/autobump --pattern 'autobump-*-linux-amd64.tar.gz' --pattern checksums.txt
sha256sum --check --ignore-missing checksums.txt
gh attestation verify autobump-*-linux-amd64.tar.gz --repo rios0rios0/autobump \
  --signer-workflow rios0rios0/pipelines/.github/workflows/go-binary.yaml --deny-self-hosted-runners
tar -xzf autobump-*-linux-amd64.tar.gz autobump
```

`gh` authenticates its requests, so they do not share the GitHub API's anonymous limit of 60
requests an hour per address; in GitHub Actions, give the step `GH_TOKEN: ${{ github.token }}`.

For a release that publishes `attestation.jsonl`, add `--pattern attestation.jsonl` to the
download and `--bundle attestation.jsonl` to `gh attestation verify`, which then reads the
attestation from that file rather than from the API.

### Download Pre-built Binaries

Download pre-built binaries from the [releases page](https://github.com/rios0rios0/autobump/releases),
and before running one, check its archive against the `checksums.txt` of its release and, from
`3.7.0` on, its build provenance with `gh attestation verify`, as above: with the release's
`attestation.jsonl` and `--bundle`, that needs no token.

## Configuration

### Configuration Layers

AutoBump folds four configuration sources, each overriding only the keys it declares:

| # | Layer | Where it comes from | May set |
|---|-------|---------------------|---------|
| 1 | **built-in defaults** | `configs/autobump.yaml`, compiled into the binary | languages and behaviour |
| 2 | **published defaults** | the same file fetched from `main`, best effort | languages and behaviour |
| 3 | **operator configuration** | `-c <path\|URL>`, else `~/.autobump.yaml` or `~/.config/autobump.yaml` | **everything** but `skip` |
| 4 | **project configuration** | `.autobump.yaml` in the repository being released | languages and behaviour, and `skip` |

Layer 1 always exists, so AutoBump knows every language it supports with no configuration
and no network. Layer 2 lets a language fix reach an installed binary without a release;
when it cannot be fetched, the run says so and carries on. Layer 3 is the only one that
may name a credential, a `providers`/`projects` list, or the bump branch prefix -- the
other three decode through a schema that has no field for them, so a repository cannot
hand AutoBump credentials or aim its branch deletion. [`skip`](#skipping-a-repository)
runs the other way: only layer 4 may set it. A repository may take *itself* out of a
release, while a skip shipped in the binary or fetched over the network would stop every
release at once -- so layers 1 and 2 are answered with a warning, and layer 3 has no key
for it.

Set the same key at several levels and the last one wins:

```yaml
# configs/autobump.yaml (built in)      -> versioning defaults to 'semver'
# ~/.autobump.yaml                      -> versioning: 'fork-dash'
# the repository's .autobump.yaml       -> versioning: 'fork-dot'
# effective                             -> fork-dot
```

The working directory is never searched for the operator's configuration. AutoBump
normally runs with the repository it is releasing as the working directory, and that
repository may carry its own `.autobump.yaml`; reading it as the operator's configuration
would substitute a project's overrides for the operator's rather than layering them.

### Getting started

Copy [`configs/autobump.example.yaml`](configs/autobump.example.yaml) to
`~/.config/autobump.yaml` and fill in what you need.
Configure an access token for each Git platform you release to. It opens the release's pull request
and closes stale ones, and authenticates a push over HTTPS. If you are signed in to `gh` or `az`, the
pull requests need no configured token: see [Forge API token](#forge-api-token).

- **GitLab**: Set `gitlab_access_token` field with your GitLab personal access token (e.g., `glpat-TOKEN`)
- **Azure DevOps**: Set `azure_devops_access_token` field with your Azure DevOps personal access token
- **GitHub**: Set `github_access_token` field with your GitHub personal access token (e.g., `ghp_TOKEN`)

Each of these fields supports the same three formats as a provider's [`token`](#provider-discovery):

- **Inline**: the token value directly
- **Environment variable**: `"${ENV_VAR}"` -- reads the token from an environment variable
- **File path**: `"/path/to/file"` -- reads the token from a file on disk

```yaml
# Inline (not recommended for security)
gitlab_access_token: "???"

# Or an environment variable (recommended)
github_access_token: "${GITHUB_TOKEN}"

# Or a path to a file holding the token (recommended)
azure_devops_access_token: ".secure_files/azure_devops_access_token.key"
```

The reference is expanded before the path is checked, so `"${CREDENTIALS_DIRECTORY}/github.token"`
reads a file too. Only the braced form is expanded (`$GITHUB_TOKEN` is taken literally). A
variable that is unset or empty expands to an empty token and logs a warning naming it, and the
run then behaves as if the field were not set. These fields are read only from your own
configuration (no other [layer](#configuration-layers) can set a credential), so a reference is
only ever expanded from your environment, at your request.

### Forge API token

The pull request calls — opening the release's pull request, checking whether one is already open,
and closing the pull requests of [stale bump branches](#stale-branch-cleanup) — use the first token
found, in this order:

1. the project's `project_access_token` (a [`projects`](#static-project-list) entry; every repository
   [discovered](#provider-discovery) through `providers` carries its provider's `token` here)
2. the platform's key: `github_access_token`, `gitlab_access_token` (then `CI_JOB_TOKEN`, only when the
   GitLab CI job runs on gitlab.com, as the job's own `CI_SERVER_*` variables say), or
   `azure_devops_access_token`. Cloning, pushing and cleaning up offer `CI_JOB_TOKEN` to git only for a
   remote on the server the job runs on: only that server accepts it
3. the platform's token environment variables: `GH_TOKEN`, then `GITHUB_TOKEN`, unless `GITHUB_SERVER_URL`, `GITHUB_API_URL` or a `*.ghe.com` `GH_HOST` names another GitHub server; `GITLAB_TOKEN`, then
   `GL_TOKEN`, unless a variable names a GitLab server other than gitlab.com (that token belongs to
   the other server): glab's `GITLAB_HOST`, `GITLAB_URI`, `GL_HOST`, `GITLAB_API_HOST` and
   `GITLAB_REPO`, semantic-release's `GL_URL` and `GITLAB_URL`, Lerna's `GL_API_URL`, Terraform's
   `GITLAB_BASE_URL`, or a GitLab CI job's `CI_SERVER_URL`, `CI_SERVER_HOST`, `CI_SERVER_FQDN` and
   `CI_API_V4_URL`; `AZURE_DEVOPS_EXT_PAT`, then `SYSTEM_ACCESSTOKEN`
4. the platform's CLI, when you are signed in to it: `gh auth token --hostname github.com` for GitHub,
   and `az account get-access-token` for Azure DevOps, issued in the Microsoft Entra tenant of the
   organization the repository belongs to. GitLab has no step 4: `glab` has no `auth token`
   command.

So someone signed in to `gh` or `az` whose remote is SSH can run `autobump .` without a configuration
file and still get the pull request. Steps 3 and 4 are tried only when no token is configured for the
platform, at most once per repository, and AutoBump logs which one supplied the token, never the token
itself:

```text
INFO No github_access_token configured; calling the GitHub API with the token from the gh CLI
```

When no step has a token, the branch is still pushed, and the warning names everything that was tried:

```text
WARN Cannot create the pull request: no API token for GitHub: github_access_token is not set, and no GitHub credential available: GITHUB_TOKEN and GH_TOKEN are not set; the gh CLI is not installed
```

Steps 3 and 4 serve these API calls alone, which go to the platform's fixed API host
(`api.github.com`, `gitlab.com`, `dev.azure.com`): the platform that issued the token. **A push,
clone or branch listing over HTTPS uses only the tokens you configured** (steps 1 and 2), never one
AutoBump found on its own. AutoBump recognises a platform by a substring of the remote URL, and a push
over HTTPS sends its token to the remote's own host, so a lookalike host such as
`github.com.example.net` would receive your `gh` token. To push over HTTPS, configure the token, or
use an SSH remote, which needs none.

The fallback serves `autobump .` and every repository listed under [`projects`](#static-project-list)
in `autobump run`, so an unattended run on a machine signed in to `gh` or `az` opens its pull requests
as that account. [Provider discovery](#provider-discovery) is unchanged: it still requires each
provider's `token`, and every repository it finds uses that token.

### Optional GPG Key Signing

You can optionally configure GPG key signing for commits:

```yaml
gpg_key_path: "/home/user/.gnupg/autobump.asc"

# Passphrase for the key (optional): inline, or a path to a file holding it
gpg_key_passphrase: "/home/user/.gnupg/autobump-passphrase.txt"
```

When `gpg_key_passphrase` is not set, AutoBump reads the passphrase from the `GPG_PASSPHRASE`
environment variable. Unlike the access tokens, a passphrase never expands `${ENV_VAR}`: it is
free text that may contain `$` or `${...}` itself, and expanding it would silently change a
passphrase that works today. To keep it out of the configuration, point the field at a file, or
leave it unset and export `GPG_PASSPHRASE`. `ssh_key_passphrase` follows the same rule, with no
environment variable of its own. A passphrase that cannot even be checked as a file path, such
as one longer than 255 bytes, is used as written with a warning that names only the setting and
the reason, never the passphrase.

To export your GPG key:

```bash
gpg --export-secret-key --armor $(git config user.signingkey) > ~/.gnupg/autobump.asc
```

### Optional SSH Authentication

When pushing to SSH remotes, AutoBump auto-detects the SSH agent from `SSH_AUTH_SOCK` and common socket paths (e.g., 1Password at `~/.1password/agent.sock`). For environments without an SSH agent, you can configure an explicit SSH key:

```yaml
# Path to SSH private key (supports ~ expansion)
ssh_key_path: '~/.ssh/id_ed25519'

# Passphrase for the key (optional): inline or a file path; `${...}` is kept as written
ssh_key_passphrase: ''

# Or point to a custom SSH agent socket (e.g., 1Password)
ssh_auth_sock: '~/.1password/agent.sock'
```

Host keys are verified against the `known_hosts` files AutoBump discovers — `~/.ssh/known_hosts`, the machine-wide file, and under WSL the Windows profiles' files; set `SSH_KNOWN_HOSTS` to point somewhere else explicitly. See [SSH Authentication on WSL](#ssh-authentication-on-wsl) for the full discovery order.

#### Host aliases (ssh_config)

AutoBump never runs the `ssh` binary, so it reads the SSH client configuration itself, and a host alias — the usual way to keep one key per account on the same forge — works for the push as it does for `git`:

```
Host github.com-work
  HostName ssh.github.com
  Port 443
  IdentityFile ~/.ssh/work.pub
  IdentitiesOnly yes
```

With `origin` set to `git@github.com-work:org/repo.git`, AutoBump dials `ssh.github.com:443` and offers only the SSH agent key `~/.ssh/work.pub` names.

- **Files.** `~/.ssh/config`, `/etc/ssh/ssh_config` and, under WSL when git runs Windows' `ssh.exe`, the Windows profile's `.ssh/config`, read as one configuration in that order: for each keyword the first file that sets it wins, and `IdentityFile` accumulates, as in OpenSSH.
- **The Windows profile (WSL).** git runs `ssh.exe` when `GIT_SSH_COMMAND`, `core.sshCommand` or `GIT_SSH` names it, or when the `ssh` on `PATH` is `ssh.exe` or a script calling it; the first of these that is set decides, as it does for git. The profile read is the one the Windows entries of `PATH` sit under — the user `ssh.exe` runs as — or every profile's under `/mnt/c/Users/` when `PATH` holds none (`appendWindowsPath = false`). A WSL machine whose git runs the Linux `ssh` reads no Windows file, so AutoBump resolves its hosts exactly as git does.
- **Keywords.** `HostName`, `Port`, `IdentityFile` and `IdentitiesOnly` are applied; a port written in the remote URL wins over `Port`. Other keywords (`ProxyCommand`, `ProxyJump`, `IdentityAgent`, `User`, …) are not. A file using a `Match` criterion other than `host` or `all` (`Match exec`, `Match final`) cannot be parsed and is skipped: with a warning for your own file, and at debug level for `/etc/ssh/ssh_config`, which your distribution ships.
- **`IdentityFile` picks the key.** It may name the public key itself (the `.pub` form 1Password documents) or a private key, whose `.pub` sibling, or the public half an OpenSSH key file carries, identifies the key in the agent. As in OpenSSH, the named agent keys are offered first, in order, then the agent's others, then the unencrypted key files the agent does not hold; with `IdentitiesOnly yes`, only the named ones. An encrypted key the agent does not hold cannot be used, since AutoBump cannot ask for its passphrase, and AutoBump warns when `IdentitiesOnly` leaves it no key to offer. A key file configured as `ssh_key_path` is offered as configured.
- **Paths.** `~`, `%d`, `%h`, `%r` and `%%` expand as in OpenSSH. In a Windows profile's file they are read the way `ssh.exe` reads them: `~` is that profile, and `C:\Users\...` is the drive WSL mounts under the automount root.

A push to a host that does not resolve fails with an error naming the host and these files, since an alias defined anywhere else is invisible to AutoBump.

### SSH Authentication on WSL

AutoBump pushes with [go-git](https://github.com/go-git/go-git), a pure-Go SSH client. It **never executes the `ssh` binary**, so the usual WSL interop tricks do not apply to the push:

- `git config core.sshCommand ssh.exe` is never run — that setting only redirects git's own `ssh` invocations.
- An `ssh` wrapper earlier on `PATH` (a shell script calling `ssh.exe`) is never invoked.

Both are read, though, to tell where your host aliases live, and the aliases you defined for `ssh.exe` still apply: when git runs `ssh.exe`, AutoBump reads the Windows profile's `.ssh/config` itself (see [Host aliases](#host-aliases-ssh_config)). The keys are the part it cannot reach on its own.

Commit *signing* is the exception and works normally, because it shells out to whatever `gpg.ssh.program` names (for example 1Password's `op-ssh-sign-wsl`). That asymmetry is why signing succeeds while the push cannot find a key: they travel different code paths.

AutoBump needs either a private key file it can read, or a **Unix-domain socket** speaking the SSH agent protocol. Keys held by the *Windows* agent (1Password, Windows OpenSSH) live behind the named pipe `\\.\pipe\openssh-ssh-agent`, and Go cannot dial a Windows named pipe.

To keep using the Windows agent, bridge that pipe to a Unix socket with [npiperelay](https://github.com/jstarks/npiperelay). With systemd enabled in WSL, socket activation does the relaying and no extra daemon is needed:

```ini
# ~/.config/systemd/user/ssh-agent-bridge.socket
[Socket]
ListenStream=%h/.ssh/agent.sock
SocketMode=0600
Accept=yes

[Install]
WantedBy=sockets.target
```

```ini
# ~/.config/systemd/user/ssh-agent-bridge@.service
[Service]
ExecStart=%h/.local/bin/npiperelay.exe -ei -s //./pipe/openssh-ssh-agent
StandardInput=socket
StandardOutput=socket
```

```bash
systemctl --user daemon-reload
systemctl --user enable --now ssh-agent-bridge.socket
export SSH_AUTH_SOCK="$HOME/.ssh/agent.sock"   # add to ~/.zshenv or ~/.bashrc
ssh-add -l                                      # should list the Windows agent's keys
```

Without systemd, `socat UNIX-LISTEN:$SSH_AUTH_SOCK,fork,mode=600 EXEC:'npiperelay.exe -ei -s //./pipe/openssh-ssh-agent'` achieves the same thing.

If you would rather not bridge, either point `ssh_key_path` at a key stored inside WSL, or use an HTTPS remote so the push authenticates with the platform token you configured instead (a push never uses a token AutoBump [found on its own](#forge-api-token)).

#### Host key verification (known_hosts)

Before any credential is tried, go-git verifies the server's host key against a `known_hosts` file. AutoBump discovers the files in this order:

1. `SSH_KNOWN_HOSTS` (a colon-separated list) — when set it replaces discovery entirely, the same semantics go-git itself applies;
2. `~/.ssh/known_hosts` inside WSL;
3. `/etc/ssh/ssh_known_hosts` (machine-wide);
4. every Windows profile's `known_hosts` reachable through the WSL automount root — `/mnt/c/Users/*/.ssh/known_hosts` by default, honouring `[automount] root` and `enabled` in `/etc/wsl.conf`.

So when your SSH life happens on the Windows side (`ssh.exe`, Git for Windows, a bridged Windows agent), the host keys it already trusts are picked up automatically — no need to duplicate the file into WSL, and Windows-written CRLF files parse fine. The same discovery backs gitforge's default SSH agent fallback, so the push and the stale-branch listing verify against the same files instead of failing with "unable to find any valid known_hosts file".

AutoBump also asks the server for a host key of a type `known_hosts` records for it. OpenSSH usually records only the type it negotiated — Ed25519 for GitHub — and Go's SSH library would otherwise ask for ECDSA first, receive a key the file does not hold, and fail with `knownhosts: key mismatch` against a host it trusts. A host behind an alias is looked up under its `HostName` and port, as OpenSSH records it: `[ssh.github.com]:443`.

### Stale Branch Cleanup

Before creating the branch for a release, AutoBump deletes every remote branch it named for a release — the bump prefix followed by a version, such as `chore/bump-1.4.0`, or a fork version such as `chore/bump-3.3.0.17` or `chore/bump-1.21.0-13` — and closes the pull request attached to each one — on Azure DevOps the pull request is abandoned. Without this, running AutoBump repeatedly on a repository nobody reviews leaves a trail of abandoned release branches and open pull requests. A branch with anything else after the prefix, such as `chore/bump-runner-images`, was named by a person and is never touched.

Merged and unmerged branches are treated alike: a bump branch is disposable, because the branch needed for the current release is recreated immediately afterwards. Cleanup only runs once a bump is actually needed, so a pull request is never closed without a replacement being opened for it.

Each branch is deleted first, and its pull request is closed only once the branch is gone. A forge may refuse the deletion — Azure DevOps lets an identity delete only the branches it created unless it holds the **Force push** permission, so bump branches pushed by someone else are refused — and the branch and its pull request are then both left in place for their reviewers, with a warning naming the branch. Delete such a branch by hand, or grant AutoBump's identity that permission, to let the next run replace it.

Cleanup is **enabled by default**. Turn it off permanently in the config:

```yaml
# Keep the bump branches from previous runs
cleanup_stale_branches: false

# Customise the branch prefix used for both creation and cleanup
bump_branch_prefix: 'chore/bump-'
```

Or disable it for a single run with `--skip-cleanup`:

```bash
autobump run --skip-cleanup
```

> **Note:** closing pull requests needs a token for the platform, configured or found as described in [Forge API token](#forge-api-token). Without one, AutoBump still deletes the branches and logs a warning that the pull requests were left open.

## Usage

AutoBump has two modes: a **single repository** (`autobump .`) and the **run** engine.

These flags work with every mode:

| Flag                | Description                                                                              |
|---------------------|------------------------------------------------------------------------------------------|
| `-c`, `--config`    | Path to the config file (auto-detected when omitted)                                     |
| `-v`, `--verbose`   | Enable verbose output                                                                    |
| `--skip-cleanup`    | Keep the bump branches from earlier runs instead of deleting them and closing their PRs  |

### 1. Single Repository

Process a single repository. Run in the project directory or name a path:

```bash
autobump .                    # Current directory
autobump /path/to/repo        # Specific path
```

> The `local` subcommand was removed in 3.0.0. `autobump local` still works, hidden and
> deprecated, so that the word is not silently read as a path -- but it warns and will go.

AutoBump will automatically detect the project language, update the version files, update the CHANGELOG.md file, and create a merge request/pull request on your Git platform (GitLab, Azure DevOps, or GitHub). The pull request needs no configuration when you are signed in to `gh` or `az`; see [Forge API token](#forge-api-token).

When the repository cannot be processed, AutoBump logs why and exits with status 1.

You can manually specify the project language using the `-l` or `--language` flag:

```bash
autobump -l java .
```

Available languages: `cs`, `dart`, `go`, `helm`, `java`, `python`, `terraform`, `typescript`

Upper or lower case makes no difference, and other common names for these work too: `golang`, `csharp`, `javascript`, `node` and `flutter`. For any other language, unless your configuration defines it, AutoBump logs a warning and releases the changelog without updating a version file.

You can also specify a custom configuration file path:

```bash
autobump -c /path/to/custom/config.yaml .
```

### 2. Run Mode (Batch + Discover)

The `run` command processes repositories from a configuration file. It auto-detects the mode based on config content:

- If `projects` is configured, iterates the static project list
- If `providers` is configured, discovers repos via provider APIs
- If both are present, both are processed

#### Static Project List

Add a `projects` section to your configuration file:

```yaml
projects:
  # Local repository path with auto-detected language
  - path: "/home/user/repo1"

  # Local repository with manually specified language
  - path: "/home/user/repo2"
    language: "Java"

  # Git URL - AutoBump will clone automatically into a temporary directory
  - path: "git@github.com:example/repo3.git"

  # Project with specific access token (overrides global token)
  - path: "https://gitlab.com/user/repo4.git"
    project_access_token: "???"
```

#### Provider Discovery

Add a `providers` section to your configuration file:

```yaml
providers:
  # GitHub - discovers all repos in the specified organizations
  - type: "github"
    token: "ghp_TOKEN"
    organizations:
      - "my-github-org"

  # GitLab - discovers all projects in the specified groups (including subgroups)
  - type: "gitlab"
    token: "${GITLAB_TOKEN}"  # reads from environment variable
    organizations:
      - "my-gitlab-group"

  # Azure DevOps - discovers all repos in the specified organizations
  - type: "azuredevops"
    token: "/path/to/token/file"  # reads token from file
    organizations:
      - "my-azure-org"
```

The `token` field supports three formats:

- **Inline**: `"ghp_TOKEN"` -- the token value directly
- **Environment variable**: `"${ENV_VAR}"` -- reads the token from an environment variable
- **File path**: `"/path/to/file"` -- reads the token from a file on disk

Then run:

```bash
autobump run
```

AutoBump will process all configured sources (static project list and/or provider API discovery).

One repository failing does not stop the others: every configured project and every discovered
repository is still processed. When anything failed (a repository, or a provider or organization
that could not be reached), the run ends with a summary naming each failure and its error, and
exits with status 1, so the cron job or CI pipeline running it fails instead of passing. A run in
which nothing failed exits 0.

#### Disk Footprint

Every repository AutoBump clones gets one working directory under the system temporary
directory (`$TMPDIR`, `/tmp` by default), named `autobump-<digits>`. The clone goes there,
and so does everything the [refresh](#refresh) writes outside the repository: the npm, pnpm,
Yarn and corepack caches, and every temporary file.

That directory is deleted as soon as AutoBump is done with the repository, whether it
opened a pull request, found nothing to release, skipped the repository, or failed (a
failed clone included). A run therefore never holds more than one repository on disk,
however many it covers. Directories left behind by a run that was killed are removed by the
next `autobump run` on the same machine once they are 30 minutes old. Only directories named
exactly `autobump-` followed by digits are touched, so one of your own such as
`autobump-3.3.0` is left alone.

Only caches move. Your configuration is still read from where you keep it: `~/.npmrc`,
`~/.yarnrc.yml` and the registry credentials in them. A local project (`autobump .`, or a
local path in `projects`) is refreshed in your own checkout, with your own caches.

## Per-Project Configuration (`.autobump.yaml`)

Drop a `.autobump.yaml` (or `.autobump.yml`, `autobump.yaml`, `autobump.yml`) at the root
of any repository to override settings for that project only. It is the last
[configuration layer](#configuration-layers): AutoBump finds it in every mode, so your own
configuration does not need to know anything about it, and what it sets wins over what you
configured for that project.

The keys a per-project file may set:

| Key | Purpose |
|-----|---------|
| `refresh` | `true` or `false` — see [Refresh](#refresh). A repository may turn its own refresh on: it is the party that knows whether a version bump leaves its lockfile stale |
| `changelog_path` | Changelog filename relative to the project root (e.g. `CHANGELOG_PROPRIETARY.md`) |
| `versioning` | `semver` (default), `fork-dot`, or `fork-dash` |
| `detect_chlog` | `false` to ignore [chlog](#fragment-based-changelogs-chlog) fragments (on by default) |
| `cleanup_stale_branches` | Only `false`, to keep this project's bump branches. An enable here would arrive after `--skip-cleanup` had been applied and would override it |
| `exclude_forks`, `exclude_archived` | Accepted, but they filter what *discovery selects*; by the time this file is read the repository has already been selected and cloned, so they do nothing here |
| `languages` | Per-language `extensions`, `special_patterns`, `version_files`, and `refresh` under the same rule. In a fork mode, the `version_files` declared here are the only ones rewritten — see [Versioning Modes](#versioning-modes) |
| `skip` | `true` to take this repository out of every release — see [Skipping a repository](#skipping-a-repository). Honoured from this file and from no other layer |
| `reason` | Free text logged beside a `skip`, so whoever reads the run knows why the repository was left alone |

And the keys it may **not**, which are reported and ignored when a repository sets one:

| Key | Why it is yours alone |
|-----|------------------------|
| `gitlab_access_token`, `github_access_token`, `azure_devops_access_token` | A repository handing AutoBump a credential — or a *path* or `${VARIABLE}` to read one from — is a credential it chose |
| `gpg_key_path`, `gpg_key_passphrase`, `ssh_key_path`, `ssh_key_passphrase`, `ssh_auth_sock` | Same |
| `providers`, `projects` | Which repositories get released, and which servers are talked to, is not a repository's to decide |
| `bump_branch_prefix` | The prefix decides which branches stale-branch cleanup **deletes**, and whose pull requests it closes |

This is not a trust check that runs at the right moment — the three non-operator layers
decode through a struct that has no field for those keys, so there is nowhere for them to
land.

```yaml
# .autobump.yaml at the root of a fork repository
changelog_path: 'CHANGELOG_PROPRIETARY.md'
versioning: 'fork-dot'
```

### Skipping a repository

Some repositories must never be released by AutoBump — a mirror or a fork whose releases
are cut upstream, say — yet a run that discovers repositories through `providers` reaches
them anyway. Such a repository opts out with its own file:

```yaml
# .autobump.yaml at the root of a mirror whose releases are cut upstream
skip: true
reason: 'mirror of the upstream repository; releases are cut there'
```

AutoBump reads the file before it changes anything, logs the skip with its reason, and
leaves the repository exactly as it found it: no changelog is created, no bump branch is cut,
nothing is committed or pushed, and no pull request is opened. That includes
[stale branch cleanup](#stale-branch-cleanup) — a bump branch or pull request an earlier
run opened stays where it is, so close it by hand. The skip holds in every mode, and only
the repository's own file can declare it: the same key in the built-in or published
defaults is ignored with a warning, and the operator's configuration has no key for it.
A per-project file that cannot be parsed is ignored with a warning, as it always has been,
so a malformed one releases rather than skips -- check the run log for that warning when
a skip does not take.

## Refresh

AutoBump rewrites version files with regular expressions. It never runs a package manager,
so anything *derived* from a version file is left behind — and a lockfile is derived from
one. Bump the range a workspace package declares on its sibling and `yarn.lock` still
records the old resolution descriptor, at which point the first CI job running
`yarn install --immutable` rejects the very pull request the bump opened:

```
YN0028: The lockfile would have been modified by this install, which is explicitly forbidden.
```

`refresh` closes that gap. Turn it on and AutoBump regenerates the lockfile after the
version files are rewritten and before anything is committed, staging only the lockfile:

```yaml
refresh: true              # every language

languages:
  typescript:
    refresh: true          # or just this one
```

It can also be set on a `projects[]` entry, or in the repository's own `.autobump.yaml`.
The project wins over the language, which wins over the top level.

**AutoBump owns the command.** A configuration says *whether* to refresh, never *what to
run*: the recipes below are compile-time constants of the program. That is deliberate — an
argv read from configuration was an executable run with the release credentials, which
meant a repository's own file could never be trusted with it, which meant the project layer
could never simply override things the way every other layer does.

| Package manager | Detected by | Command | Stages |
|-----------------|-------------|---------|--------|
| Yarn Berry (2+) | `packageManager`, `.yarnrc.yml`, or a `yarn.lock` with `__metadata:` | `yarn install --mode=update-lockfile` (with `YARN_IGNORE_PATH=1`, `YARN_ENABLE_SCRIPTS=0`) | `yarn.lock` |
| npm | `packageManager` or `package-lock.json` | `npm install --package-lock-only --ignore-scripts` | `package-lock.json` |
| pnpm | `packageManager` or `pnpm-lock.yaml` | `pnpm install --lockfile-only --no-frozen-lockfile --ignore-scripts --ignore-pnpmfile` | `pnpm-lock.yaml` |

All three resolve without linking, so **no package lifecycle script runs** — and the flags
that say so are not decoration. npm has run the root package's `prepare` and `postinstall`
under `--package-lock-only` since npm 7. pnpm turns `frozen-lockfile` on by default in CI,
which is exactly where `run` mode lives, and a frozen install aborts on the out-of-date
lockfile the refresh exists to repair. Yarn needs no `--no-immutable`: `update-lockfile`
disables immutable installs itself from 3.2, and passing `--immutable` alongside it is an
error.

**Lifecycle scripts are not the only way a repository can supply code**, which is why two of
the recipes carry more than `--ignore-scripts`. pnpm loads `.pnpmfile.cjs` from the project
root and calls its hooks *during resolution* — `--ignore-pnpmfile` is what suppresses that.
Yarn's launcher honours `yarnPath` in the project's own `.yarnrc.yml` and execs the file it
names, which is checked-in JavaScript running with AutoBump's environment; `YARN_IGNORE_PATH`
is what stops it. Neither is a lifecycle script, so no `--ignore-scripts` reaches them.

Notes worth knowing before you turn it on:

- **Opt-in, and off by default.** The refresh starts a package manager, so upgrading
  AutoBump must never be what begins running programs on your machine. Nothing runs until
  some layer says `refresh: true`.
- **A repository may turn its own refresh on.** `refresh: true` in the project's own
  `.autobump.yaml` is honoured, because a lockfile that goes stale on a version bump is a
  fact about *that* repository's build, and the repository is the only party that reliably
  knows it. AutoBump still owns the argv — a configuration says *whether* to refresh, never
  *what to run*.
- **The fetched defaults may not.** `refresh: true` in the copy downloaded from
  `DefaultConfigURL` is warned about and ignored: it is a document that arrives over the
  network rather than one a repository committed, and that is a remote party choosing to
  start a process. Turning the refresh **off** is still honoured from any layer, since off
  can only ever remove an action.
- **You keep the veto, but you have to write it.** `refresh: false` in your own
  configuration is not merely a default a later layer replaces — it is recorded as an
  explicit refusal, and a repository's `refresh: true` cannot overturn it, at the top level
  or per language. The distinction is between saying no and saying nothing: omit the key
  and a repository may enable its own refresh, which is the point of the feature.
- **Read this before you add a `providers` block.** With `projects:` you name each
  repository, so the file that turns the refresh on was committed by people you chose to
  release. Discovery is not that: you name an org or group and AutoBump releases whatever
  the API returns, so *anyone who can land a four-line config file in any repository the
  provider can see* can start a package manager on your release host, with your
  environment. The recipes suppress `.pnpmfile.cjs`, `yarnPath` and lifecycle scripts, but
  a repository's own `.npmrc`/`.yarnrc.yml` is still read during resolution and can expand
  `${VAR}` out of that environment. If that is not a trust boundary you want, set
  `refresh: false` in your own configuration — the veto above — and turn it on per
  repository through `projects[]` instead.
- **Detection order matters.** A repository migrating between package managers carries two
  lockfiles, so `packageManager` is consulted first: it says which one is *current* rather
  than which one is *left over*.
- **Yarn Classic (1.x) is skipped, with a warning.** It has no install mode that resolves
  the lockfile without also linking and running install scripts, so there is no safe recipe
  for it. A `yarn.lock` alone does not mean Berry — the header is read, not the file name.
- **A missing package manager aborts that repository's release.** Skipping would open
  exactly the pull request the refresh prevents, and would look identical to a release that
  had nothing to refresh. In `run` mode the blast radius is one repository.
- **Only the lockfile is staged**, so a refresh cannot sweep unrelated work into the
  release commit — which matters when you release from your own worktree.
- **JavaScript is the only ecosystem with a recipe.** A lockfile only goes stale when the
  rewrite changes a string the lockfile keys on: `go.mod`/`go.sum` never record the
  module's own version, Python's version file is `{project_name}/__init__.py` while poetry
  and pdm exclude the root project, and `pom.xml`/`build.gradle`/`Chart.yaml`/`*.csproj`
  have no lockfile carrying it. `refresh: true` elsewhere warns and does nothing.
- **Fork versioning skips it**: the only version files a fork mode rewrites are the fork's own version fields, which no lockfile records.
- Each command is given 10 minutes before it is killed, so a resolution hanging on an
  unreachable registry cannot stall every repository queued behind it. It runs in its own
  process group and the whole group is killed, so a shell's children go with it; on top of
  that, AutoBump stops reading output 10 seconds after the command itself exits, which
  bounds the call even when something it spawned still holds the pipe open.

### Migrating from 2.x

`refresh_commands` was removed. Replace the block with the flag:

```yaml
# before
languages:
  typescript:
    refresh_commands:
      - run: ['yarn', 'install', '--mode=update-lockfile']
        files: ['yarn.lock']

# after
languages:
  typescript:
    refresh: true
```

AutoBump says so by name if it finds the old key rather than reporting an unknown field.
Two other changes are worth knowing about: the `local` subcommand is gone (use
`autobump .`), and a repository's own `.autobump.yaml` now overrides the `projects[]` entry
you wrote for it rather than only filling in what that entry left empty.

## Fragment-Based Changelogs (`chlog`)

[chlog](https://github.com/luizjhonata/chlog) removes changelog merge conflicts by giving
every change its own YAML file under `.changes/unreleased/` instead of having developers
edit a shared `CHANGELOG.md`. That leaves the `[Unreleased]` section permanently empty,
which would otherwise make AutoBump conclude there is nothing to release.

AutoBump detects the layout and handles it automatically — no configuration, and no
`chlog` binary required on the runner. A repository counts as a chlog user when it has a
`.chlog.yaml` (or `.chlog.yml`) **or** a `.changes/unreleased/` directory.

When fragments are pending, AutoBump:

- reads every fragment and turns it into ordinary `### <Kind>` entries, so chlog's six
  default kinds (`Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`) land in
  the matching Keep a Changelog sections. A custom kind is filed under `### Changed`
  rather than being dropped
- honours `chlog new --breaking` by writing the entry as `**BREAKING CHANGE:** <body>`,
  which is what makes the release a major one. chlog stores the flag but never renders it,
  and AutoBump reads the bump off the rendered lines. A body that already opens with a
  breaking-change marker — in any spelling, including a doubled one — is **not** given a
  second: the marker is announced exactly once
- repairs a fragment whose single-quoted value carries an unescaped apostrophe
  (`body: 'the sweep's notices'`), which YAML reads as the end of the string, by doubling
  the apostrophes and parsing it again, with a warning naming the file. The repair is only
  tried on a fragment that already failed to parse, so a valid one is read as written; a
  fragment it cannot repair still fails the release
- applies the [changelog rules](#changelog-rules) to the pending fragments as a set, which
  is where they matter most: every fragment is written alone, in its own file, so nothing
  else ever sees them side by side
- **merges** those entries with anything already written by hand in `[Unreleased]`, so
  nothing is lost while a repository is migrating to chlog
- computes the next version with its own SemVer rules, **not** chlog's `auto` mapping. An
  `Added` entry means a minor bump, a `**BREAKING CHANGE:**` entry means a major bump, and
  anything else means a patch — the same rules every other repository gets. A release may
  therefore differ from what `chlog batch auto` would have chosen, which caps major bumps
  below `1.0.0` and treats `Changed`/`Removed` as breaking
- honours the `changelogPath` declared in `.chlog.yaml`, unless `changelog_path` overrides it
- deletes the consumed fragments and stages the removals in the same commit that publishes
  their content, so the next run does not release them twice
- leaves a `.gitkeep` behind in `.changes/unreleased/` and stages it, because Git tracks
  files rather than directories: without it, the commit that removes the last fragment also
  removes the directory, and the next run clones a repository that no longer looks like a
  chlog user

If `chlog batch` has already produced a `.changes/v<version>.md` that was never merged,
AutoBump stops with an error instead of releasing on top of it: that file carries a version
chlog already decided. Run `chlog merge` (or delete the file) and try again.

Set `detect_chlog: false` — globally or per project — to switch the behaviour off.

## Changelog Rules

Every release normalises the `[Unreleased]` section before publishing it, whether its
entries were written by hand or compiled from [chlog](#fragment-based-changelogs-chlog)
fragments, and in every versioning mode:

| Rule                     | What it does                                                                                                                       |
|--------------------------|------------------------------------------------------------------------------------------------------------------------------------|
| **Heading repair**       | `#### added` and `### ADDED` become `### Added`, and a section opened twice is merged into one                                      |
| **Breaking-change form** | `BREAKING CHANGE:`, `**BREAKING CHANGE**:`, `BREAKING-CHANGE:` and a doubled marker all become one `**BREAKING CHANGE:**`           |
| **Deduplication**        | Identical entries collapse; entries whose significant words overlap almost entirely collapse into the fuller or higher-versioned one |
| **Reclassification**     | An entry is filed under the section its leading verb names, so `- removed the old flag` under `### Changed` moves to `### Removed`  |
| **Ordering**             | Sections come out in a fixed order and entries are sorted alphabetically inside each one                                            |

Every entry is one line. Before any rule runs, everything written under a bullet joins the
bullet's own line: a wrapped line, a nested list item (without its `-`; an ordered item keeps
its number), a paragraph, and a fenced code block, as inline code. A list item or code block
joins after `; ` and a paragraph after `. `, unless the text before it already ends in
punctuation, so

```markdown
- added multi-provider support:
  - GitHub
  - GitLab
```

is released as `- added multi-provider support: GitHub; GitLab`. A paragraph or a code block
left unindented under an entry belongs to that entry too; the next bullet or heading ends it.

The rules only ever touch `[Unreleased]`. Released sections are history: a release leaves
them exactly as they were written, wrapped or nested entries included, and leaves the block
of reference links that ends the file where it is, on a first release too. Keep versions
listed newest first: `gitforge` ends `[Unreleased]` at the header of the highest version, so
a section listed above that header is folded into the new release.

## Versioning Modes

AutoBump supports three versioning strategies, selectable via the `versioning`
key. All three honor the [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
format; only the way the next version is computed differs.

| Mode        | Pattern   | Example transition       | When to use                                      |
|-------------|-----------|--------------------------|--------------------------------------------------|
| `semver`    | `X.Y.Z`   | `1.0.0` → `1.1.0`        | Default. Standard Semantic Versioning            |
| `fork-dot`  | `X.Y.Z.N` | `3.3.0.16` → `3.3.0.17`  | Forks following the [Forking Technique](https://github.com/rios0rios0/guide/wiki/Forking-Technique) with a 4th increment digit |
| `fork-dash` | `X.Y.Z-N` | `1.21.0-9` → `1.21.0-10` | Forks where CI/CD does not accept four-segment versions |

In fork modes, AutoBump:

- Reads the current version from the **last non-`Unreleased` header** in the changelog
- Increments **only the trailing fork digit** (`N`); the upstream `X.Y.Z` is preserved
- **Skips** the built-in, published and operator version-file rewrites: their patterns target the field that holds the upstream `X.Y.Z` (`"version"` in `package.json`, for one), which must stay as it is
- Rewrites only the `version_files` the repository's **own** `.autobump.yaml` declares, writing the full fork version (`3.3.0.17`, `1.21.0-10`) into them; a fork that declares none gets no version file rewritten
- Skips the [refresh](#refresh)
- Still moves `[Unreleased]` content into a freshly dated `## [<next>] - YYYY-MM-DD` section; an empty one is skipped, and one that holds only a `---` separator or an HTML comment fails the run, since it has no entry to release

Example fork repository:

```yaml
# ~/.config/autobump.yaml
projects:
  - path: '~/Development/dev.azure.com/MyOrg/forks/opensearch-dashboards'
    changelog_path: 'CHANGELOG_PROPRIETARY.md'
    versioning: 'fork-dot'

  - path: '~/Development/dev.azure.com/MyOrg/forks/oui'
    changelog_path: 'CHANGELOG_PROPRIETARY.md'
    versioning: 'fork-dash'
```

Or, equivalently, place a `.autobump.yaml` in each fork's root:

```yaml
# .autobump.yaml inside the opensearch-dashboards fork
changelog_path: 'CHANGELOG_PROPRIETARY.md'
versioning: 'fork-dot'
```

A fork whose release pipeline checks a version field of its own declares it there. This one
carries its four-part version in a `forkVersion` field of the root `package.json`, beside the
upstream `version`; AutoBump writes `3.3.0.17` into `forkVersion` and leaves `version` alone.
The replacement keeps the pattern's first and second capture groups and writes the version
between them:

```yaml
# .autobump.yaml inside the opensearch-dashboards fork
changelog_path: 'CHANGELOG_PROPRIETARY.md'
versioning: 'fork-dot'
languages:
  typescript:
    version_files:
      - path: 'package.json'
        patterns: ['("forkVersion":\s*")[^"]+(")']
```

The declaration must sit in the repository's own file: a `version_files` entry in your
`~/.autobump.yaml` or in the defaults is not applied in a fork mode.

## Go Module Major Versions

Go requires a module released at v2 or later to carry its major version in its path:
`github.com/acme/lib` up to v1, then `github.com/acme/lib/v2`. Go rejects a `v2.0.0` tag whose
`go.mod` still declares the unsuffixed path, so `go get` never sees that release. Consumers stay
on the newest v1, or on a pseudo-version, and `go get -u` never moves them.

When a release crosses that line, AutoBump makes the change in the bump commit:

- **`go.mod`** declares the path for the released major. A breaking release moves
  `github.com/acme/lib/v4` to `github.com/acme/lib/v5`, and the first v2 release moves
  `github.com/acme/lib` to `github.com/acme/lib/v2`.
- **Imports** of the module's own packages move with it. Only the import paths change, and a
  gofmt-clean file stays gofmt-clean.
- **Other references** move too: install commands (`go get`, `go install`), quoted import paths
  and inline code in the docs, `pkg.go.dev` links, and linker `-X` flags. Repository links such as
  `https://github.com/acme/lib/releases` stay as they are. So do the changelog and the chlog
  fragments, which are history.
- **The release notes** say so. A new major gets a `**BREAKING CHANGE:**` entry naming the new path.
  Sometimes a path falls behind a major that was already released: the repository is tagged
  `v4.x`, but `go.mod` still declares the unsuffixed path. The next release repairs that, with an
  entry under `Fixed`, so the version it calls for doesn't change.
- **The pull request** lists the rewrite and reminds reviewers that consumers' imports change.

It applies only to modules whose versions Go actually resolves, which means repositories that
carry a `vX.Y.Z` tag. Go reads no other tag, so an application released as binaries under plain
`X.Y.Z` tags is never fetched by version, and renaming its module would rewrite every import for
no reader. Fork versioning modes are skipped too.

The rewrite only touches files the repository tracks. It skips vendored code, `testdata`,
`node_modules`, symlinks and submodules. A nested module (a directory with its own `go.mod`) is
versioned by its own tags, so it keeps its imports. If one still requires the old path, AutoBump
warns about it so it can be moved deliberately. A `gopkg.in` path encodes its major as `.vN`
through the gopkg.in redirector, so it is left alone.

## How It Works

1. **Repository Discovery** *(run mode with providers)*: Queries GitHub, GitLab, and Azure DevOps APIs to find all repositories in configured organizations
2. **Opt-out Check**: Leaves a repository exactly as it was found when its own `.autobump.yaml` sets [`skip: true`](#skipping-a-repository)
3. **Missing Changelog**: A repository without a changelog gets one. `autobump run` proposes it through a pull request from the `chore/add-changelog` branch rather than pushing it to the default branch, which a protected branch refuses, and releases the repository once that pull request is merged and changes are recorded under `[Unreleased]`. `autobump .` commits it to the branch you are on, without switching branches
4. **Language Detection**: AutoBump automatically detects the project language by looking for specific files (e.g., `go.mod`, `package.json`, `pom.xml`)
5. **Version Detection**: Reads the current version from CHANGELOG.md
6. **Version Update**: Determines the next version based on Semantic Versioning and updates language-specific version files
7. **Refresh**: Regenerates the lockfile when [`refresh`](#refresh) is on, so it travels in the same commit
8. **Go Module Path**: Moves a Go library's module path, imports and install instructions to the released major version when they name an older one (see [Go Module Major Versions](#go-module-major-versions))
9. **CHANGELOG Update**: Folds in any pending [chlog](#fragment-based-changelogs-chlog) fragments, applies the [changelog rules](#changelog-rules), and moves the result to the new version section with the current date
10. **Git Operations**: Commits changes, creates a new branch, and pushes to remote
11. **MR/PR Creation**: Creates a merge request (GitLab), pull request (GitHub), or pull request (Azure DevOps) for review
12. **Cleanup**: Deletes the repository's working directory, with the clone and the refresh's caches, whatever the outcome (see [Disk Footprint](#disk-footprint))

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

See [LICENSE](LICENSE) for details.
