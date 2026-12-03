# Body of the GitHub Release page (markdown), printed on stdout.
#
#   /bin/bash bash/release_notes.sh <tag> <owner/repository> [directory with release files]
#
# examples (from the root of the project):
#   /bin/bash bash/release_notes.sh v0.1.0 stopsopa/cliauth dist > release_notes.md
#   /bin/bash bash/release_notes.sh v0.1.0 stopsopa/cliauth       # without the checksums
#
# The body consists of:
#   1. section "## <tag>" of changelog.md (skipped when there is no such section)
#   2. how to update, then for each binary a block of commands: download + verify checksum
#      (hashes from <directory>/SHA256SUMS.txt, lines "<hash>  <file>"; without the directory
#      the blocks have no checksum part). The file lands in a new temporary directory
#      (the block starts with cd to it), README.md (Install -> 2. Install the binary) continues from there
#   3. the same for the static files of the landing page (cliauth-web.tar.gz),
#      README.md (Install -> 3. Deploy the page) continues from there
#   4. table of checksums, only when the directory is given
#
# Used by .github/workflows/ci.yml (job release). To see the result before a release:
# xx "release notes preview" [tag]
#
# Brought from https://github.com/stopsopa/gitz (bash/release_notes.sh)

_SHELL="$(ps -p $$ -o comm=)"; # bash || sh || zsh
_SHELL="$(basename ${_SHELL//-/})"
case ${_SHELL} in
  zsh)
    _DIR="$( cd "$( dirname "${(%):-%x}" )" && pwd -P )"
    ;;
  sh)
    _DIR="$( cd "$( dirname "${0}" )" && pwd -P )"
    ;;
  *)
    _DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd -P )"
    ;;
esac
_ROOT="$(cd "${_DIR}/.." && pwd)"

TAG="${1}"
REPOSITORY="${2}"
DIST="${3}"

if [[ -z "${TAG}" || -z "${REPOSITORY}" ]]; then
  echo "${0} error: usage: /bin/bash bash/release_notes.sh <tag> <owner/repository> [directory] - got TAG=>${TAG}< REPOSITORY=>${REPOSITORY}<" >&2
  exit 1
fi

if [[ -n "${DIST}" && ! -f "${DIST}/SHA256SUMS.txt" ]]; then
  echo "${0} error: file >${DIST}/SHA256SUMS.txt< doesn't exist" >&2
  exit 1
fi

BASE="https://github.com/${REPOSITORY}/releases/download/${TAG}"

WEB="cliauth-web.tar.gz"

# 1. everything between "## <tag>" and the next "## " heading
CHANGES=""
if [[ -f "${_ROOT}/changelog.md" ]]; then
  CHANGES="$(awk -v tag="${TAG}" '
    /^## / { found = ($2 == tag); next }
    found { print }
  ' "${_ROOT}/changelog.md")"
fi

if [[ -n "${CHANGES//[[:space:]]/}" ]]; then
  cat <<EEE
${CHANGES}

EEE
fi

cat <<EEE
### Update

\`\`\`sh
cliauth --update            # to the latest release
cliauth --update ${TAG}     # to this one
\`\`\`

(\`v0.0.1\` has no \`--update\`: from that one install by hand, below.)

### Installation & Checksum Verification

A release is two things: the binary \`cliauth\` and the static files of the landing page it opens in the browser (\`${WEB}\`).

#### 1. The binary

Pick the block of your platform. It creates a new temporary directory, downloads the binary there as \`cliauth\` and verifies its checksum. Stay in that directory (the same terminal) for the next step.
Then go back to [README.md → Install → 2. Install the binary](https://github.com/${REPOSITORY}#2-install-the-binary) to move it to its place and set up the shell.

EEE

# hash of one file from SHA256SUMS.txt, nothing when no directory was given
function hash {
  if [[ -n "${DIST}" ]]; then
    awk -v file="${1}" '$2 == file { print $1 }' "${DIST}/SHA256SUMS.txt"
  fi
}

# The checksum part of a block. Without the hash it is skipped.
#   ${1} hash, ${2} name of the downloaded file
function verify {
  if [[ -n "${1}" ]]; then
    cat <<EEE

# Verify checksum:
printf '%s\n' \\
  '${1}  ${2}' \\
  | shasum -a 256 -c -
# (on Linux without shasum replace "shasum -a 256 -c -" with "sha256sum -c -")
# expected output:
#   ${2}: OK
EEE
  fi
}

# One block of commands for one binary.
function block {
  local FILE="${1}"
  local HASH="${2}"
  local PLATFORM="${FILE}"

  case "${FILE}" in
    cliauth-darwin-arm64) PLATFORM="macOS, Apple Silicon" ;;
    cliauth-darwin-x64) PLATFORM="macOS, Intel" ;;
    cliauth-linux-x64) PLATFORM="Linux, x64" ;;
    cliauth-linux-arm64) PLATFORM="Linux, arm64" ;;
  esac

  cat <<EEE
##### ${PLATFORM}: \`${FILE}\`

\`\`\`bash
# New empty directory: the file is called cliauth, downloading it
# to a directory which already has a file with this name would overwrite it
cd "\$(mktemp -d)"

# Download via curl:
curl -fL -o cliauth \\
  ${BASE}/${FILE}

# Or download via wget:
wget -O cliauth \\
  ${BASE}/${FILE}
EEE

  verify "${HASH}" "cliauth"

  cat <<EEE
\`\`\`

EEE
}

if [[ -n "${DIST}" ]]; then
  while read -r HASH FILE; do
    if [[ -n "${FILE}" && "${FILE}" != "${WEB}" ]]; then
      block "${FILE}" "${HASH}"
    fi
  done < "${DIST}/SHA256SUMS.txt"
else
  block "cliauth-darwin-arm64" ""
  block "cliauth-darwin-x64" ""
  block "cliauth-linux-x64" ""
  block "cliauth-linux-arm64" ""
fi

cat <<EEE
#### 2. The landing page: \`${WEB}\`

The same for every platform: \`auth.html\` and the scripts it loads. The block creates a new temporary directory, downloads the archive there and verifies its checksum. Stay in that directory (the same terminal) for the next step.
Then go back to [README.md → Install → 3. Deploy the page](https://github.com/${REPOSITORY}#3-deploy-the-page) to unpack it on your static hosting and point \`cliauth\` to it.

\`\`\`bash
cd "\$(mktemp -d)"

# Download via curl:
curl -fL -o ${WEB} \\
  ${BASE}/${WEB}

# Or download via wget:
wget -O ${WEB} \\
  ${BASE}/${WEB}
EEE

verify "$(hash "${WEB}")" "${WEB}"

cat <<EEE
\`\`\`

Checksums of all files are also in \`SHA256SUMS.txt\` (\`cliauth --update\` verifies the binary by itself).
EEE

if [[ -n "${DIST}" ]]; then
  cat <<EEE

### SHA-256 Checksums

| File | SHA-256 Checksum |
| --- | --- |
EEE

  while read -r HASH FILE; do
    if [[ -n "${FILE}" ]]; then
      echo "| \`${FILE}\` | \`${HASH}\` |"
    fi
  done < "${DIST}/SHA256SUMS.txt"
fi
