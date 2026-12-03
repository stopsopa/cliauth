#
# Builds everything what one release consists of, into one directory:
#
#   cliauth-darwin-arm64    macOS, Apple Silicon
#   cliauth-darwin-x64      macOS, Intel
#   cliauth-linux-x64       Linux, x64
#   cliauth-linux-arm64     Linux, arm64
#   cliauth-web.tar.gz      the static files of the landing page (go/web/ without the tests):
#                           auth.html, toBitwarden.js and the directory lib/ (generatorState.js, snippet.js,
#                           queryparams/core/*.js)
#   SHA256SUMS.txt          checksums of all of the above
#
#   /bin/bash bash/dist.sh                    (from any directory) version: dev, directory: dist
#   /bin/bash bash/dist.sh v1.2.3             version reported by the binaries (cliauth --version)
#   /bin/bash bash/dist.sh v1.2.3 some/dir    another directory (relative to the current one or absolute)
#
# Go compiles for every platform from any machine (no C code in the program), so one machine builds all.
# Needs go. The directory is removed and created again.
#
# Used by .github/workflows/ci.yml (job build) and by: xx dist, xx "release notes preview"
#

_SHELL="$(ps -p $$ -o comm=)"; # bash || sh || zsh
_SHELL="$(basename ${_SHELL//-/})"
case ${_SHELL} in
  zsh)
    _DIR="$( cd "$( dirname "${(%):-%x}" )" && pwd -P )"
    ;;
  sh)
    # be carefull this will not work when sourcing this file in sh shell
    # will though work when called /bin/sh my_script.sh from any shell
    _DIR="$( cd "$( dirname "${0}" )" && pwd -P )"
    ;;
  *)
    _DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd -P )"
    ;;
esac
_ROOT="$(cd "${_DIR}/.." && pwd)"

set -e

VERSION="${1:-dev}"
DIST="${2:-${_ROOT}/dist}"

mkdir -p "${DIST}"
DIST="$(cd "${DIST}" && pwd)"

if [[ "${DIST}" == "/" || "${DIST}" == "${_ROOT}" || "${DIST}" == "${HOME}" ]]; then
  echo "${0} error: refusing to use DIST=>${DIST}< as the directory of the release files, it is removed first" >&2
  exit 1
fi

rm -rf "${DIST:?}"
mkdir -p "${DIST}"

# <GOOS> <GOARCH> <suffix of the file in the release>
while read -r OS ARCH SUFFIX; do

  # CGO_ENABLED=0: static binary, nothing of the building machine is linked
  GOOS="${OS}" GOARCH="${ARCH}" CGO_ENABLED=0 /bin/bash "${_ROOT}/go/compile.sh" "${VERSION}" > /dev/null

  cp "${_ROOT}/go/bin/${OS}-${ARCH}/cliauth" "${DIST}/cliauth-${SUFFIX}"

done <<EEE
darwin arm64 darwin-arm64
darwin amd64 darwin-x64
linux amd64 linux-x64
linux arm64 linux-arm64
EEE

# COPYFILE_DISABLE: tar of macOS would add ._* files with extended attributes
(
  cd "${_ROOT}/go/web"
  COPYFILE_DISABLE=1 tar -czf "${DIST}/cliauth-web.tar.gz" --exclude '*.test.js' --exclude '.DS_Store' auth.html toBitwarden.js lib
)

(
  cd "${DIST}"
  if command -v shasum > /dev/null 2>&1; then
    shasum -a 256 cliauth-* > SHA256SUMS.txt
  else
    sha256sum cliauth-* > SHA256SUMS.txt
  fi
)

echo "" >&2
echo "${DIST}:" >&2
ls -l "${DIST}" >&2
