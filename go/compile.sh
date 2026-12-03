#
# Builds the cliauth binary for the machine it is executed on. Needs go (https://go.dev/dl/), nothing else:
# the program has no dependencies.
#
#   /bin/bash compile.sh              (from any directory) version reported by the binary: dev
#   /bin/bash compile.sh v1.2.3       version reported by the binary: v1.2.3 (cliauth --version)
#
# Result:
#   bin/<arch>/cliauth                (arch: arm64 | x64)
#
# The last line it prints is the path of the binary, relative to the root of this project.
# Everything else goes to stderr.
#
# Another system / architecture: standard variables of go, the result is then bin/<GOOS>-<GOARCH>/cliauth
#   GOOS=linux GOARCH=amd64 /bin/bash compile.sh v1.2.3
#   GOOS=windows GOARCH=amd64 /bin/bash compile.sh v1.2.3       (bin/windows-amd64/cliauth.exe)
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

# ARCH_DIR of this machine
source "${_DIR}/bash/detect_arch.sh"

GREEN=$'\033[32m'
RESET=$'\033[0m'

# a local build never pretends to be a release
VERSION="${1:-dev}"

if ! command -v go > /dev/null 2>&1; then
  echo "${0} error: go is not installed or not in PATH, see https://go.dev/dl/" >&2
  exit 1
fi

OUT_DIR="${ARCH_DIR}"
NAME="cliauth"

if [[ -n "${GOOS}" || -n "${GOARCH}" ]]; then
  OUT_DIR="$(go env GOOS)-$(go env GOARCH)"
fi

if [[ "$(go env GOOS)" == "windows" ]]; then
  NAME="cliauth.exe"
fi

BIN="${_DIR}/bin/${OUT_DIR}/${NAME}"

echo "Building cliauth >${VERSION}< for $(go env GOOS)/$(go env GOARCH)..." >&2

mkdir -p "${_DIR}/bin/${OUT_DIR}"

# A new file, not the old one overwritten in place: macOS kills (exit code 137) a binary whose
# file was overwritten while a process started from it was still running
rm -f "${BIN}"

# -trimpath: no paths of this machine in the binary, -s -w: no debug information (smaller file)
(cd "${_DIR}" && go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "${BIN}" .) >&2

STATUS="${?}"

if [[ "${STATUS}" != "0" ]]; then
  echo "${0} error: go build failed with exit code >${STATUS}<" >&2
  exit "${STATUS}"
fi

if [[ ! -f "${BIN}" ]]; then
  echo "${0} error: built binary not found at >${BIN}<" >&2
  exit 1
fi

echo "${GREEN}Done. Binary:${RESET}" >&2

# relative to the root of the project
echo "${BIN#"${_DIR}/"}"
