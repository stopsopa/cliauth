#
# Builds everything what one release consists of, into one directory:
#
#   cliauth-darwin-arm64    macOS, Apple Silicon
#   cliauth-darwin-x64      macOS, Intel
#   cliauth-linux-x64       Linux, x64
#   cliauth-linux-arm64     Linux, arm64
#   cliauth-web.tar.gz      the static files of the landing page (go/web/ without the tests),
#                           with its version put into auth.html (the tag, or the hash of the commit):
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

# The landing page gets its version: go/web/auth.html always says "dev", the released copy says what it is.
#   the version given to this script (a tag: v1.2.3)   ->  that tag, the badge links to the release
#   "dev" (no tag: a push, a manual run)               ->  short hash of the commit, the badge links to the commit
#                                                          (no git: stays "dev")
# It is written into the html itself (<meta name="cliauth-version"> and the badge), so it is visible
# also without a browser: curl -s <page> | grep cliauth-version
PAGE_VERSION="${VERSION}"
PAGE_LINK="https://github.com/stopsopa/cliauth/releases/tag/${VERSION}"

if [[ "${VERSION}" == "dev" ]]; then

  HASH="$(git -C "${_ROOT}" rev-parse --short HEAD 2> /dev/null || true)"

  if [[ -n "${HASH}" ]]; then

    PAGE_VERSION="${HASH}"
    PAGE_LINK="https://github.com/stopsopa/cliauth/commit/${HASH}"

    # what is being packed is not exactly that commit
    if [[ -n "$(git -C "${_ROOT}" status --porcelain -- go/web 2> /dev/null)" ]]; then

      PAGE_VERSION="${HASH}-dirty"
    fi
  else

    PAGE_LINK="https://github.com/stopsopa/cliauth/releases"
  fi
fi

if [[ ! "${PAGE_VERSION}" =~ ^[a-zA-Z0-9._-]+$ ]]; then
  echo "${0} error: PAGE_VERSION=>${PAGE_VERSION}< can't be put into the html, allowed characters: a-z A-Z 0-9 . _ -" >&2
  exit 1
fi

# a copy of go/web/ without the tests, the version is put into the copy
WEB="$(mktemp -d)"

(
  cd "${_ROOT}/go/web"
  COPYFILE_DISABLE=1 tar -cf - --exclude '*.test.js' --exclude '.DS_Store' auth.html toBitwarden.js lib
) | (cd "${WEB}" && tar -xf -)

# three places, each found by the text "cliauth-version" (see the comments in go/web/auth.html)
sed -e "s#<meta name=\"cliauth-version\" content=\"dev\" />#<meta name=\"cliauth-version\" content=\"${PAGE_VERSION}\" />#" \
    -e "s#<span data-cliauth-version>dev</span>#<span data-cliauth-version>${PAGE_VERSION}</span>#" \
    -e "s#href=\"https://github.com/stopsopa/cliauth/releases\" target=\"_blank\" rel=\"noopener\" data-testid=\"auth-version\"#href=\"${PAGE_LINK}\" target=\"_blank\" rel=\"noopener\" data-testid=\"auth-version\"#" \
    "${_ROOT}/go/web/auth.html" > "${WEB}/auth.html"

# every one of them has to be there: a changed auth.html must not silently release a page saying "dev"
for EXPECTED in "<meta name=\"cliauth-version\" content=\"${PAGE_VERSION}\" />" "<span data-cliauth-version>${PAGE_VERSION}</span>" "href=\"${PAGE_LINK}\""; do
  if ! grep -qF "${EXPECTED}" "${WEB}/auth.html"; then
    echo "${0} error: the version was not put into auth.html, >${EXPECTED}< not found after the replacement - see the comments about cliauth-version in go/web/auth.html" >&2
    rm -rf "${WEB:?}"
    exit 1
  fi
done

echo "landing page: version >${PAGE_VERSION}< (${PAGE_LINK})" >&2

# COPYFILE_DISABLE: tar of macOS would add ._* files with extended attributes
(
  cd "${WEB}"
  COPYFILE_DISABLE=1 tar -czf "${DIST}/cliauth-web.tar.gz" auth.html toBitwarden.js lib
)

rm -rf "${WEB:?}"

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
