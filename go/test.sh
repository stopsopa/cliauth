#
# Runs all tests of this project:
#
#   go    go vet + go test: arguments, url, output formats, the listener (the test plays the browser),
#         terminal mode. Files *_test.go next to the code.
#   web   node --test: logic of the generator in web/ (toBitwarden.js, lib/generatorState.js, lib/snippet.js).
#         Files *.test.js next to the code. Needs node 20+, no npm install - there are no dependencies.
#
#   /bin/bash test.sh          (from any directory) everything
#   /bin/bash test.sh go       only go
#   /bin/bash test.sh web      only web
#
# Exit code: 0 - all passed, 1 - something failed (or the toolchain for requested part is missing)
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

GREEN=$'\033[32m'
RED=$'\033[31m'
RESET=$'\033[0m'

PART="${1:-all}"

if [[ "${PART}" != "all" && "${PART}" != "go" && "${PART}" != "web" ]]; then
  echo "${0} error: unknown argument PART=>${PART}<, allowed: go, web or nothing (everything)"
  exit 1
fi

cd "${_DIR}" || exit 1

# clean environment: tests of the web part are executed by node, debugger of an IDE is not wanted there
export NODE_OPTIONS=

FAILED=""

if [[ "${PART}" == "all" || "${PART}" == "go" ]]; then

  if command -v go > /dev/null 2>&1; then

    cat <<EEE

go vet ./...

EEE

    go vet ./... || FAILED="${FAILED} go-vet"

    cat <<EEE

go test ./...

EEE

    go test ./... || FAILED="${FAILED} go-test"
  else
    echo "${0} error: go is not installed or not in PATH, see https://go.dev/dl/"
    FAILED="${FAILED} go-missing"
  fi
fi

if [[ "${PART}" == "all" || "${PART}" == "web" ]]; then

  if command -v node > /dev/null 2>&1; then

    cat <<EEE

node --test web/toBitwarden.test.js web/lib/generatorState.test.js web/lib/snippet.test.js

EEE

    node --test web/toBitwarden.test.js web/lib/generatorState.test.js web/lib/snippet.test.js || FAILED="${FAILED} web"
  else
    echo "${0} error: node is not installed or not in PATH - it is needed only for the tests of web/"
    FAILED="${FAILED} node-missing"
  fi
fi

if [[ -n "${FAILED}" ]]; then
  cat <<EEE
${RED}
${0} error: failed:${FAILED}
${RESET}
EEE
  exit 1
fi

cat <<EEE
${GREEN}
All tests passed
${RESET}
EEE
