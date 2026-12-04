#
# Runs all tests of this repository:
#
#   go     go vet + go test of the binary (go/*_test.go)                       -> go/test.sh go
#   web    node --test of the generator of the landing page (go/web/)          -> go/test.sh web
#   auth   the original bash + node implementation (auth/, bash/):
#          syntax check (bash -n) of every *.sh and node --test of auth/*.test.ts, auth/lib/*.test.ts
#          (node runs typescript directly: node 22.18+)
#
#   /bin/bash test.sh          (from any directory) everything
#   /bin/bash test.sh go       only go
#   /bin/bash test.sh web      only web
#   /bin/bash test.sh auth     only auth
#
# The same through the menu: xx test, xx "test go", xx "test web", xx "test auth"
# The same script is executed by .github/workflows/ci.yml on every push.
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

if [[ "${PART}" != "all" && "${PART}" != "go" && "${PART}" != "web" && "${PART}" != "auth" ]]; then
  echo "${0} error: unknown argument PART=>${PART}<, allowed: go, web, auth or nothing (everything)"
  exit 1
fi

cd "${_DIR}" || exit 1

# clean environment: tests are executed by node, debugger of an IDE is not wanted there
export NODE_OPTIONS=

FAILED=""

# go/test.sh prints its own summary
if [[ "${PART}" == "all" ]]; then
  /bin/bash go/test.sh || FAILED="${FAILED} go/test.sh"
fi

if [[ "${PART}" == "go" || "${PART}" == "web" ]]; then
  /bin/bash go/test.sh "${PART}" || FAILED="${FAILED} go/test.sh-${PART}"
fi

if [[ "${PART}" == "all" || "${PART}" == "auth" ]]; then

  cat <<EEE

bash -n (syntax check): auth/*.sh bash/*.sh go/*.sh go/examples/*.sh go/bash/*.sh .github/*.sh tag.sh test.sh

EEE

  for FILE in auth/*.sh bash/*.sh go/*.sh go/examples/*.sh go/bash/*.sh .github/*.sh tag.sh test.sh; do
    /bin/bash -n "${FILE}" || FAILED="${FAILED} syntax:${FILE}"
  done

  if command -v node > /dev/null 2>&1; then

    cat <<EEE

node --test auth/toBitwarden.test.ts auth/lib/generatorState.test.ts auth/lib/pastedJson.test.ts auth/lib/snippet.test.ts

EEE

    node --test auth/toBitwarden.test.ts auth/lib/generatorState.test.ts auth/lib/pastedJson.test.ts auth/lib/snippet.test.ts || FAILED="${FAILED} auth"
  else
    echo "${0} error: node is not installed or not in PATH - it is needed for the tests of auth/"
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
All tests passed (${PART})
${RESET}
EEE
