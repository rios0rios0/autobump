#!/bin/sh
#
# AutoBump Installation Script
#
# Downloads and installs autobump from GitHub releases.
# Automatically detects your operating system and architecture. On Windows it
# runs from Git Bash, MSYS2 or Cygwin, and needs unzip.
#
# It finds the latest release on github.com instead of the GitHub REST API, so it
# needs no token, and it installs the archive only when its SHA-256 matches the
# checksums.txt published with the release. When the GitHub CLI (gh 2.51.0 or
# later) is installed, it also verifies the archive's build provenance with gh
# attestation verify: that the shared Go binary workflow of rios0rios0/pipelines
# built it from this repository on a GitHub-hosted runner. gh reads the
# attestation from the attestation.jsonl published with the release, with no
# token. For a release published without that file, gh fetches the attestation
# from the GitHub API, which the script lets it do only with a token for
# github.com. Every release from BUNDLED_SINCE on publishes the file: one whose
# file cannot be downloaded is installed only when gh holds that token.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh
#   wget -qO- https://raw.githubusercontent.com/rios0rios0/autobump/main/install.sh | sh
#
# Options:
#   --help              Show this help message
#   --version VERSION   Install specific version (e.g. 1.0.0)
#   --install-dir DIR   Custom installation directory (default: ~/.local/bin)
#   --force             Force reinstallation
#   --dry-run           Show what would be done without installing
#   --attestation MODE  Build provenance check: auto, require or skip (default: auto)
#
# Environment variables:
#   AUTOBUMP_INSTALL_DIR   Installation directory (default: ~/.local/bin)
#   AUTOBUMP_VERSION       Specific version to install (default: latest)
#   AUTOBUMP_FORCE         Force installation (true/false, default: false)
#   AUTOBUMP_DRY_RUN       Dry run mode (true/false, default: false)
#   AUTOBUMP_ATTESTATION   Build provenance check (auto/require/skip, default: auto)
#

set -e

# Project configuration
REPO_OWNER="rios0rios0"
REPO_NAME="autobump"
BINARY_NAME="autobump"
# The file the binary is installed as, which main() sets per platform.
BINARY_FILE="$BINARY_NAME"
# The file every release publishes with the SHA-256 of each of its archives.
CHECKSUMS_FILE="checksums.txt"
# The shared workflow that builds every release from ATTESTED_SINCE on, and attests
# the build provenance of each of its archives with a GitHub artifact attestation.
SIGNER_WORKFLOW="rios0rios0/pipelines/.github/workflows/go-binary.yaml"
# The first release whose archives carry an attestation.
ATTESTED_SINCE="3.7.0"
# The file a release publishes its attestation in, beside its archives: the Sigstore
# bundle gh verifies them with, with no token and no request to the GitHub API.
# Releases published before the shared workflow attached it carry none.
BUNDLE_FILE="attestation.jsonl"
# The first release that publishes it. When the file of a release from this one on
# cannot be downloaded and gh holds no token to fetch the attestation from the API,
# nothing is installed: a release that should carry its attestation and does not
# is never let through on its checksum alone.
BUNDLED_SINCE="3.8.0"

# Defaults
DEFAULT_INSTALL_DIR="$HOME/.local/bin"
INSTALL_DIR="${AUTOBUMP_INSTALL_DIR:-$DEFAULT_INSTALL_DIR}"
VERSION="${AUTOBUMP_VERSION:-latest}"
FORCE="${AUTOBUMP_FORCE:-false}"
DRY_RUN="${AUTOBUMP_DRY_RUN:-false}"
ATTESTATION="${AUTOBUMP_ATTESTATION:-auto}"
# Whether the build provenance of the archive is verified, which plan_attestation
# and find_attestation decide
VERIFY_ATTESTATION="false"
# Where gh reads the attestation from, which find_attestation decides: "bundle" for
# the release's own attestation.jsonl, "api" for the GitHub API
ATTESTATION_SOURCE=""

# The temporary files of an installation, which cleanup removes. Emptied here, so
# that none can come from the environment.
tmp_archive=""
tmp_checksums=""
tmp_attestation=""
tmp_dir=""
tmp_bundle_dir=""
tmp_bundle=""

# Releases on github.com. The script never calls the REST API at api.github.com
# anonymously: its unauthenticated limit of 60 requests an hour is shared by every
# machine behind one address, such as the jobs of a CI runner pool, and runs out.
# Only gh calls it, to fetch the attestation of a release published without
# attestation.jsonl, and only with a token.
GITHUB_RELEASE_BASE="https://github.com"
RELEASES_URL="${GITHUB_RELEASE_BASE}/${REPO_OWNER}/${REPO_NAME}/releases"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Logging
info()    { printf "${BLUE}INFO:${NC} %s\n" "$1"; }
warn()    { printf "${YELLOW}WARN:${NC} %s\n" "$1"; }
error()   { printf "${RED}ERROR:${NC} %s\n" "$1" >&2; }
success() { printf "${GREEN}SUCCESS:${NC} %s\n" "$1"; }

# Help
show_help() {
    cat << EOF
${BINARY_NAME} Installation Script

USAGE:
    $0 [OPTIONS]

OPTIONS:
    --help              Show this help message
    --version VERSION   Install specific version (e.g. v1.0.0 or 1.0.0)
    --install-dir DIR   Custom installation directory (default: ~/.local/bin)
    --force             Force reinstallation
    --dry-run           Show what would be done without installing
    --attestation MODE  Build provenance check: auto (default), require or skip

ENVIRONMENT VARIABLES:
    AUTOBUMP_INSTALL_DIR   Installation directory
    AUTOBUMP_VERSION       Specific version to install (default: latest)
    AUTOBUMP_FORCE         Force installation (true/false)
    AUTOBUMP_DRY_RUN       Dry run mode (true/false)
    AUTOBUMP_ATTESTATION   Build provenance check (auto/require/skip)

EXAMPLES:
    $0
    $0 --version 1.0.0
    $0 --install-dir /usr/local/bin
    $0 --dry-run
    $0 --force
    $0 --attestation require

The archive is installed only when its SHA-256 matches the ${CHECKSUMS_FILE}
published with the release. When the GitHub CLI (gh 2.51.0 or later) is
installed, gh attestation verify also checks its build provenance: that it was
built from ${REPO_OWNER}/${REPO_NAME}, on a GitHub-hosted runner, by the shared
workflow ${SIGNER_WORKFLOW}.
gh reads the attestation from the ${BUNDLE_FILE} published with the
release, with no token. For a release published without one, gh fetches it
from the GitHub API, which needs a token for github.com: gh auth login, or
GH_TOKEN. Every release from ${BUNDLED_SINCE} on publishes ${BUNDLE_FILE}:
without a token, one whose file cannot be downloaded is not installed, in
auto as in require. The modes:

    auto     verify when gh can; otherwise, and for a release older than
             ${ATTESTED_SINCE} named with --version, warn and rely on the checksum
    require  fail wherever auto would rely on the checksum alone
    skip     never verify the build provenance

EOF
}

# Parse arguments
parse_args() {
    while [ $# -gt 0 ]; do
        case $1 in
            --help|-h)   show_help; exit 0 ;;
            --version)   [ -z "$2" ] && { error "Version argument required"; exit 1; }; VERSION="$2"; shift 2 ;;
            --force)     FORCE="true"; shift ;;
            --dry-run)   DRY_RUN="true"; shift ;;
            --install-dir) [ -z "$2" ] && { error "Install directory argument required"; exit 1; }; INSTALL_DIR="$2"; shift 2 ;;
            --attestation) [ -z "$2" ] && { error "Attestation mode argument required (auto, require or skip)"; exit 1; }; ATTESTATION="$2"; shift 2 ;;
            *)           error "Unknown option: $1"; error "Use --help to see available options"; exit 1 ;;
        esac
    done
}

# Detect operating system
detect_os() {
    case "$(uname -s)" in
        Linux*)                   echo "linux" ;;
        Darwin*)                  echo "darwin" ;;
        CYGWIN*|MINGW*|MSYS*)    echo "windows" ;;
        *)  error "Unsupported operating system: $(uname -s). On Windows, run this script from Git Bash, MSYS2 or Cygwin."; exit 1 ;;
    esac
}

# The file name the binary is installed under: Windows only runs an executable
# through its .exe extension.
binary_file() {
    if [ "$1" = "windows" ]; then
        echo "${BINARY_NAME}.exe"
    else
        echo "${BINARY_NAME}"
    fi
}

# Detect architecture
detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64)    echo "amd64" ;;
        arm64|aarch64)   echo "arm64" ;;
        # Releases are built for amd64 and arm64 only, so a 32-bit x86 or ARM
        # machine would otherwise get a 404 for an asset that never existed.
        *)  error "Unsupported architecture: $(uname -m). Releases are published for amd64 and arm64 only."; exit 1 ;;
    esac
}

# Check if a command exists
command_exists() { command -v "$1" >/dev/null 2>&1; }

# Ensure curl or wget is available
check_download_tool() {
    if command_exists curl; then
        DOWNLOAD_CMD="curl"
    elif command_exists wget; then
        DOWNLOAD_CMD="wget"
    else
        error "Neither curl nor wget is available. Please install one of them."
        exit 1
    fi
}

# Ensure a SHA-256 tool is available: sha256sum on Linux and Git Bash, shasum on
# macOS, openssl elsewhere. Nothing is installed without verifying it first.
check_hash_tool() {
    if command_exists sha256sum; then
        HASH_CMD="sha256sum"
    elif command_exists shasum; then
        HASH_CMD="shasum"
    elif command_exists openssl; then
        HASH_CMD="openssl"
    else
        error "Neither sha256sum, shasum nor openssl is available to verify the download. Please install one of them."
        exit 1
    fi
}

# Ensure the build provenance mode is one this script knows, before anything is
# downloaded
check_attestation_mode() {
    case "$ATTESTATION" in
        auto|require|skip) ;;
        *)  error "Unknown attestation mode: ${ATTESTATION}. Use auto, require or skip."; exit 1 ;;
    esac
}

# Print the SHA-256 of a file in lowercase hex, or nothing, which no checksum matches
sha256_of() {
    target="$1"
    case "$HASH_CMD" in
        sha256sum) sha256sum "$target" | cut -d' ' -f1 ;;
        shasum)    shasum -a 256 "$target" | cut -d' ' -f1 ;;
        openssl)   openssl dgst -sha256 "$target" | awk '{ print $NF }' ;;
        *)         return 1 ;;
    esac
}

# Download a URL to a local file
download_file() {
    url="$1"; output="$2"
    if [ "$DOWNLOAD_CMD" = "curl" ]; then
        curl -fsSL -o "$output" "$url"
    else
        wget -q -O "$output" "$url"
    fi
}

# Download a github.com page as the JSON document it serves when asked for one
download_json() {
    url="$1"; output="$2"
    if [ "$DOWNLOAD_CMD" = "curl" ]; then
        curl -fsSL -H 'Accept: application/json' -o "$output" "$url"
    else
        wget -q --header='Accept: application/json' -O "$output" "$url"
    fi
}

# Resolve the tag name for the latest release. Asked for JSON, the latest
# release's page on github.com answers with a small document naming its tag.
get_latest_tag() {
    latest_url="${RELEASES_URL}/latest"
    tmp=$(mktemp)

    if ! download_json "$latest_url" "$tmp"; then
        rm -f "$tmp"
        error "Failed to fetch the latest release from ${latest_url}"
        error "Use --version to install a specific release"
        exit 1
    fi

    tag=$(grep -o '"tag_name"[[:space:]]*:[[:space:]]*"[^"]*"' "$tmp" | cut -d'"' -f4)
    rm -f "$tmp"

    if [ -z "$tag" ]; then
        error "Could not parse the release tag from ${latest_url}"
        error "Use --version to install a specific release"
        exit 1
    fi
    echo "$tag"
}

# The archive for a given version, OS, and architecture.
# GoReleaser naming: {project}-{version}-{os}-{arch}.tar.gz (.zip on Windows)
asset_name() {
    tag="$1"; os="$2"; arch="$3"
    ver=$(echo "$tag" | sed 's/^v//')

    ext="tar.gz"
    [ "$os" = "windows" ] && ext="zip"

    echo "${BINARY_NAME}-${ver}-${os}-${arch}.${ext}"
}

# The download URL of a file published with a release
release_file_url() {
    tag="$1"; file="$2"
    echo "${RELEASES_URL}/download/${tag}/${file}"
}

# Check if the binary is already installed
check_existing_installation() {
    if [ -f "${INSTALL_DIR}/${BINARY_FILE}" ]; then
        if [ "$FORCE" = "false" ]; then
            warn "${BINARY_NAME} is already installed at ${INSTALL_DIR}/${BINARY_FILE}"
            warn "Use --force to reinstall"
            return 1
        fi
        info "Forcing reinstallation (--force specified)"
    fi
    return 0
}

# Remove the temporary files of an installation, each one only once it was made
cleanup() {
    for tmp_file in "$tmp_archive" "$tmp_checksums" "$tmp_attestation" "$tmp_dir" "$tmp_bundle_dir"; do
        if [ -n "$tmp_file" ]; then
            rm -rf "$tmp_file"
        fi
    done
}

# Verify the downloaded archive against the SHA-256 its release publishes for it.
# Both come from the same release, so this rejects a corrupted or truncated
# download, not a release whose files were all replaced.
verify_checksum() {
    archive="$1"; asset="$2"; checksums_url="$3"; tag="$4"

    info "Verifying the SHA-256 checksum..."
    if ! download_file "$checksums_url" "$tmp_checksums"; then
        cleanup
        error "Failed to download ${checksums_url}"
        error "Release ${tag} may predate ${CHECKSUMS_FILE}; install a newer release, which can be verified"
        exit 1
    fi

    expected=$(awk -v file="$asset" '$2 == file { print $1 }' "$tmp_checksums")
    if [ -z "$expected" ]; then
        cleanup
        error "${CHECKSUMS_FILE} of release ${tag} has no checksum for ${asset}"
        exit 1
    fi

    actual=$(sha256_of "$archive")
    if [ "$actual" != "$expected" ]; then
        cleanup
        error "Checksum mismatch for ${asset}: expected ${expected}, got ${actual:-nothing}"
        error "Nothing was installed"
        exit 1
    fi
    success "Checksum verified (SHA-256 ${actual})"
}

# Succeed when version $1 is version $2 or a later one, comparing MAJOR.MINOR.PATCH
# numerically. A leading "v" is ignored, so a tag named v1.2.3 is no older than 1.2.3.
version_at_least() {
    awk -v have="$1" -v want="$2" 'BEGIN {
        sub(/^v/, "", have); sub(/^v/, "", want)
        split(have, h, "."); split(want, w, ".")
        for (i = 1; i <= 3; i++) {
            if (h[i] + 0 > w[i] + 0) exit 0
            if (h[i] + 0 < w[i] + 0) exit 1
        }
        exit 0
    }'
}

# The version of the installed gh, or "unknown"
gh_version() {
    gh_ver=$(gh --version </dev/null 2>/dev/null | awk 'NR == 1 { print $3 }')
    echo "${gh_ver:-unknown}"
}

# Succeed when gh has gh attestation verify with every flag this script passes it,
# as gh 2.51.0 and later do. From 2.51.0 on, gh also verifies a --bundle without
# being logged in.
gh_can_verify() {
    gh_usage=$(gh attestation verify --help </dev/null 2>/dev/null) || return 1
    case "$gh_usage" in *--bundle*) ;; *) return 1 ;; esac
    case "$gh_usage" in *--signer-workflow*) ;; *) return 1 ;; esac
    case "$gh_usage" in *--deny-self-hosted-runners*) ;; *) return 1 ;; esac
}

# Succeed when gh holds a token for github.com, from GH_TOKEN, GITHUB_TOKEN or a
# login; gh answers from its own configuration. Without a token gh would still
# fetch an attestation from the API, but through its anonymous limit, which this
# script never draws on.
gh_has_token() {
    gh auth token --hostname github.com </dev/null >/dev/null 2>&1
}

# Give up verifying the build provenance, for the reason $1: attestation mode
# require fails, and auto warns and relies on the checksum
give_up_attestation() {
    VERIFY_ATTESTATION="false"
    if [ "$ATTESTATION" = "require" ]; then
        cleanup
        error "Cannot verify the build provenance, which attestation mode require needs: $1"
        exit 1
    fi
    warn "Not verifying the build provenance: $1. The checksum is the only check."
}

# Decide, before anything is downloaded, whether the build provenance of the
# archive is verified, and set VERIFY_ATTESTATION. A release older than
# ATTESTED_SINCE has no attestation to verify, but only one named with --version
# is let through on its checksum: were the latest release let through too,
# marking an old release as the latest would turn the check off.
plan_attestation() {
    tag="$1"; named="$2"
    VERIFY_ATTESTATION="false"

    if [ "$ATTESTATION" = "skip" ]; then
        warn "Not verifying the build provenance (attestation mode skip): the checksum is the only check"
        return 0
    fi

    if [ "$named" = "true" ] && ! version_at_least "$tag" "$ATTESTED_SINCE"; then
        give_up_attestation "release ${tag} predates the build provenance attestations, which start at ${ATTESTED_SINCE}"
    elif ! command_exists gh; then
        give_up_attestation "the GitHub CLI (gh) is not installed"
    elif ! gh_can_verify; then
        give_up_attestation "gh $(gh_version) cannot verify it, gh 2.51.0 or later can"
    else
        VERIFY_ATTESTATION="true"
    fi
}

# Decide, before the archive is downloaded, where gh reads its attestation from,
# and set ATTESTATION_SOURCE: the release's own attestation.jsonl, which needs no
# token and no request to the GitHub API, or, for a release published without
# one, the API, which the script lets gh call only with a token. A release from
# BUNDLED_SINCE on whose file cannot be downloaded, met without a token, is
# refused in attestation mode auto as in require.
find_attestation() {
    bundle_url="$1"; tag="$2"
    [ "$VERIFY_ATTESTATION" = "true" ] || return 0

    # gh tells a bundle file's format by its extension, so it keeps the release's name
    tmp_bundle_dir=$(mktemp -d)
    tmp_bundle="${tmp_bundle_dir}/${BUNDLE_FILE}"
    if download_file "$bundle_url" "$tmp_bundle" 2>/dev/null && [ -s "$tmp_bundle" ]; then
        ATTESTATION_SOURCE="bundle"
        return 0
    fi
    rm -rf "$tmp_bundle_dir"
    tmp_bundle_dir=""
    tmp_bundle=""

    if gh_has_token; then
        ATTESTATION_SOURCE="api"
        info "No ${BUNDLE_FILE} could be downloaded from release ${tag}, so gh fetches its attestation from the GitHub API"
        return 0
    fi
    if version_at_least "$tag" "$BUNDLED_SINCE"; then
        cleanup
        error "No ${BUNDLE_FILE} could be downloaded from release ${tag}, though every release from ${BUNDLED_SINCE} on publishes one, and gh holds no token for github.com to fetch its attestation from the API instead, so its build provenance cannot be verified"
        error "Nothing was installed"
        error "Run the script again. If the file is still missing, run gh auth login or set GH_TOKEN, and gh verifies the archive through the API. --attestation skip installs on the checksum alone, which a replaced release passes too."
        exit 1
    fi
    give_up_attestation "no ${BUNDLE_FILE} could be downloaded from release ${tag}, and gh holds no token for github.com to fetch its attestation from the API: run gh auth login, or set GH_TOKEN"
}

# Verify that the archive is what the shared Go binary workflow built from this
# repository on a GitHub-hosted runner: gh checks the attestation's signature, the
# identity that signed it and that it names the archive's SHA-256. It reads the
# attestation from the release's attestation.jsonl, or fetches the one GitHub
# keeps for that SHA-256 from the API. gh's own output is shown only when the
# check fails.
verify_attestation() {
    archive="$1"; asset="$2"

    if [ "$ATTESTATION_SOURCE" = "bundle" ]; then
        info "Verifying the build provenance with the release's ${BUNDLE_FILE}..."
        set -- --bundle "$tmp_bundle"
    else
        info "Verifying the build provenance through the GitHub API..."
        set --
    fi
    if GH_HOST="github.com" gh attestation verify "$archive" "$@" \
        --repo "${REPO_OWNER}/${REPO_NAME}" \
        --signer-workflow "$SIGNER_WORKFLOW" \
        --deny-self-hosted-runners </dev/null >"$tmp_attestation" 2>&1; then
        success "Build provenance verified: ${SIGNER_WORKFLOW} built ${asset} from ${REPO_OWNER}/${REPO_NAME}"
        return 0
    fi

    error "The build provenance of ${asset} could not be verified:"
    sed '/^[[:space:]]*$/d; s/^/    /' "$tmp_attestation" >&2
    cleanup
    error "Nothing was installed"
    error "If gh could not reach GitHub or Sigstore, run the script again. --attestation skip installs on the checksum alone, which a replaced release passes too."
    exit 1
}

# Main installation logic
install_binary() {
    download_url="$1"; os="$2"; tag="$3"; asset="$4"; checksums_url="$5"

    if [ "$DRY_RUN" = "true" ]; then
        info "[DRY RUN] Would download: $download_url"
        info "[DRY RUN] Would verify it against: $checksums_url"
        if [ "$ATTESTATION_SOURCE" = "bundle" ]; then
            info "[DRY RUN] Would verify that ${SIGNER_WORKFLOW} built it from ${REPO_OWNER}/${REPO_NAME}, with the release's ${BUNDLE_FILE}"
        elif [ "$ATTESTATION_SOURCE" = "api" ]; then
            info "[DRY RUN] Would verify that ${SIGNER_WORKFLOW} built it from ${REPO_OWNER}/${REPO_NAME}, through the GitHub API"
        fi
        info "[DRY RUN] Would install to: ${INSTALL_DIR}/${BINARY_FILE}"
        cleanup
        return 0
    fi

    # Windows releases are zip archives, which tar cannot read
    if [ "$os" = "windows" ] && ! command_exists unzip; then
        cleanup
        error "unzip is required to extract the Windows release; install it, or download the .zip from the releases page"
        exit 1
    fi

    # Prepare temp workspace
    tmp_archive=$(mktemp)
    tmp_checksums=$(mktemp)
    tmp_attestation=$(mktemp)
    tmp_dir=$(mktemp -d)

    info "Downloading ${BINARY_NAME} ${tag}..."
    if ! download_file "$download_url" "$tmp_archive"; then
        cleanup
        error "Failed to download archive from: $download_url"
        exit 1
    fi

    if [ ! -s "$tmp_archive" ]; then
        cleanup
        error "Downloaded file is empty"
        exit 1
    fi

    verify_checksum "$tmp_archive" "$asset" "$checksums_url" "$tag"
    if [ "$VERIFY_ATTESTATION" = "true" ]; then
        verify_attestation "$tmp_archive" "$asset"
    fi

    # Extract archive
    info "Extracting archive..."
    if [ "$os" = "windows" ]; then
        unzip -q -o "$tmp_archive" -d "$tmp_dir"
    else
        tar -xzf "$tmp_archive" -C "$tmp_dir"
    fi

    # Locate binary inside the extracted directory
    src_binary="${tmp_dir}/${BINARY_FILE}"

    if [ ! -f "$src_binary" ]; then
        cleanup
        error "Binary '${BINARY_FILE}' not found inside the archive"
        exit 1
    fi

    # Install
    mkdir -p "$INSTALL_DIR"
    mv "$src_binary" "${INSTALL_DIR}/${BINARY_FILE}"
    chmod +x "${INSTALL_DIR}/${BINARY_FILE}"

    cleanup

    success "${BINARY_NAME} has been installed to ${INSTALL_DIR}/${BINARY_FILE}"
}

# Post-install verification
verify_installation() {
    if [ "$DRY_RUN" = "true" ]; then
        info "[DRY RUN] Would verify installation at: ${INSTALL_DIR}/${BINARY_FILE}"
        return 0
    fi

    if [ -x "${INSTALL_DIR}/${BINARY_FILE}" ]; then
        success "Installation verified"
    else
        error "Installation verification failed"
        exit 1
    fi

    # Warn if the install directory is not in PATH
    case ":$PATH:" in
        *":${INSTALL_DIR}:"*) ;;
        *)
            warn "${INSTALL_DIR} is not in your PATH"
            info "Add to your shell profile (~/.bashrc, ~/.zshrc, etc.):"
            info "  export PATH=\"\$PATH:${INSTALL_DIR}\""
            if [ "$1" = "windows" ]; then
                info "To run it from PowerShell or cmd too, add that directory to your Windows user PATH."
            fi
            ;;
    esac
}

# Entry point
main() {
    info "${BINARY_NAME} Installation Script"
    info "========================="

    parse_args "$@"
    check_attestation_mode
    check_download_tool
    check_hash_tool

    os=$(detect_os)
    arch=$(detect_arch)
    BINARY_FILE=$(binary_file "$os")
    info "Detected platform: ${os}/${arch}"

    # Resolve version
    tag="$VERSION"
    named="true"
    if [ "$tag" = "latest" ]; then
        named="false"
        info "Fetching latest release..."
        tag=$(get_latest_tag)
    else
        # Release tags carry no "v" prefix, so "v1.0.0" names the tag "1.0.0"
        tag="${tag#v}"
    fi
    info "Version: ${tag}"

    asset=$(asset_name "$tag" "$os" "$arch")
    download_url=$(release_file_url "$tag" "$asset")
    checksums_url=$(release_file_url "$tag" "$CHECKSUMS_FILE")
    bundle_url=$(release_file_url "$tag" "$BUNDLE_FILE")

    check_existing_installation || exit 0

    plan_attestation "$tag" "$named"
    find_attestation "$bundle_url" "$tag"
    install_binary "$download_url" "$os" "$tag" "$asset" "$checksums_url"
    verify_installation "$os"

    info ""
    success "Installation complete! Run '${BINARY_NAME} --help' to get started."
}

main "$@"
