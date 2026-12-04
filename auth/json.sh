
#
# Demo of auth.sh --json: captures 3 values typed (or autofilled by Bitwarden) in the browser as one json.
# Can be called from any directory.
#
# Examples:
#
#   /bin/bash auth/json.sh
#       default browser
#
#   /bin/bash auth/json.sh --browser Firefox
#       particular browser
#
#   CLIAUTH_SCHEMA="http" CLIAUTH_HOSTNAME="localhost" CLIAUTH_PORT="4339" CLIAUTH_PATH="" /bin/bash auth/json.sh
#       landing page from particular server (answer "n" to the first question)
#
# Interactive: at the start it asks three things, each as a menu (arrows + Enter, Esc ends this script) -
# bash/prompt/radio.sh:
#   1. which landing page (auth.html) should be opened:
#        public  (default) https://stopsopa.github.io/cliauth/auth.html
#                  CLIAUTH_SCHEMA="https" CLIAUTH_HOSTNAME="stopsopa.github.io" CLIAUTH_PORT="443" CLIAUTH_PATH="/cliauth"
#        local   http://localhost:4339/auth.html (start it first in another terminal: xx "serve web")
#                  CLIAUTH_SCHEMA="http" CLIAUTH_HOSTNAME="localhost" CLIAUTH_PORT="4339" CLIAUTH_PATH=""
#        keep    nothing is changed: what is in .env or already exported is used (like in the example above)
#      public and local export these four, they win over the ones passed like in the example above.
#   2. terminal mode of auth.sh (no browser, the values are provided in the terminal):
#        browser (default) the browser is opened as usual
#        cli     CLIAUTH_NO_BROWSER=true is exported
#   3. only when 2 is cli - how the values are provided in the terminal:
#        fields  (default) one by one
#        json    CLIAUTH_JSON=true is exported: all at once, as one json copied from the page
# Not asked when stdin is not a terminal.
# After the questions (always, also when nothing was asked) it prints all CLIAUTH_* env vars
# as auth.sh is about to see them.
#
# The same script with the Go implementation doing the work instead of auth.ts (see the top of auth.sh):
#   CLIAUTH_BINARY="go/bin/arm64/cliauth" /bin/bash auth/json.sh
#

# STEP 1: find the directory of this script, to call auth.sh no matter from where this script is called
_SHELL="$(ps -p $$ -o comm=)"; # bash || sh || zsh
_SHELL="$(basename ${_SHELL//-/})"
case ${_SHELL} in
  zsh)
    _DIR="$( cd "$( dirname "${(%):-%x}" )" && pwd -P )"
    _0="$( basename "${(%):-%N}" )"
    _SCRIPT="${(%):-%N}"
    _BINARY="/bin/zsh"
    ;;
  sh)
    # be carefull this will not work when sourcing this file in sh shell
    # will though work when called /bin/sh my_script.sh from any shell
    _DIR="$( cd "$( dirname "${0}" )" && pwd -P )"
    _0="$( basename "${0}" )"
    _SCRIPT="${0}"
    _BINARY="/bin/sh"
    ;;
  *)
    _DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd -P )"
    _0="$( basename "${BASH_SOURCE[0]}" )"
    _SCRIPT="${BASH_SOURCE[0]}"
    _BINARY="/bin/bash"
    ;;
esac
_PWD="$(pwd)"

# STEP 2: three questions (see the top comment), asked with the menu bash/prompt/radio.sh.
# auth.sh: variables already exported win over .env.
# Not asked when stdin is not a terminal (pipe, CI) - then nothing is exported here.
if [[ -t 0 ]]; then

  _RADIO="${_DIR}/../bash/prompt/radio.sh"

  if [[ ! -f "${_RADIO}" ]]; then

    echo "${0} error: required script >${_RADIO}< doesn't exist"

    exit 1
  fi

  # 1. the landing page
  cat <<EEE

Which landing page (auth.html) should be opened:

EEE

  # stdout of radio.sh is the value of the selected option, the menu itself is drawn on the terminal.
  # Esc: exit code 1, nothing selected - this script ends
  if ! _ANSWER="$(/bin/bash "${_RADIO}" --list <(cat <<EEE
public: https://stopsopa.github.io/cliauth/auth.html
local: http://localhost:4339/auth.html - start it first in another terminal: xx "serve web"
keep: use what is defined in .env (or already exported)
EEE
  ))"; then

    echo "${0} error: nothing selected"

    exit 1
  fi

  if [[ "${_ANSWER}" == "public" ]]; then

    export CLIAUTH_SCHEMA="https"
    export CLIAUTH_HOSTNAME="stopsopa.github.io"
    export CLIAUTH_PORT="443"
    export CLIAUTH_PATH="/cliauth"
  fi

  if [[ "${_ANSWER}" == "local" ]]; then

    export CLIAUTH_SCHEMA="http"
    export CLIAUTH_HOSTNAME="localhost"
    export CLIAUTH_PORT="4339"
    export CLIAUTH_PATH=""
  fi

  if [[ "${_ANSWER}" != "keep" ]]; then

    cat <<EEE
  ${_ANSWER}:

    CLIAUTH_SCHEMA="${CLIAUTH_SCHEMA}"
    CLIAUTH_HOSTNAME="${CLIAUTH_HOSTNAME}"
    CLIAUTH_PORT="${CLIAUTH_PORT}"
    CLIAUTH_PATH="${CLIAUTH_PATH}"

EEE
  else

    echo "  keep: nothing exported"
    echo ""
  fi

  # 2. terminal mode of auth.sh (no listener, no browser - the values are provided in the terminal)
  cat <<EEE
Where the values are provided:

EEE

  if ! _ANSWER="$(/bin/bash "${_RADIO}" --list <(cat <<EEE
browser: open in browser
cli: export CLIAUTH_NO_BROWSER=true - no browser, the values are provided in the terminal
EEE
  ))"; then

    echo "${0} error: nothing selected"

    exit 1
  fi

  echo "  ${_ANSWER}"
  echo ""

  if [[ "${_ANSWER}" == "cli" ]]; then

    export CLIAUTH_NO_BROWSER="true"

    # 3. only in terminal mode: one by one, or all at once as one json copied from the page
    cat <<EEE
How the values are provided in the terminal (CLIAUTH_JSON):

EEE

    if ! _ANSWER="$(/bin/bash "${_RADIO}" --list <(cat <<EEE
fields: one by one, each copied from the page separately
json: export CLIAUTH_JSON=true - all at once, as one json copied from the page
EEE
    ))"; then

      echo "${0} error: nothing selected"

      exit 1
    fi

    echo "  ${_ANSWER}"
    echo ""

    if [[ "${_ANSWER}" == "json" ]]; then

      export CLIAUTH_JSON="true"
    fi
  fi
fi

# STEP 3: everything selected above (or exported before this script was called), as auth.sh will see it.
# ${VAR+x} tells "defined" from "empty": CLIAUTH_PATH="" is a valid, defined value.
# What is not exported here might still come from .env - auth.sh reads it for the first four.
_show() {
  if [[ -n "${!1+x}" ]]; then
    printf '  export %s="%s"\n' "${1}" "${!1}"
  else
    printf '  # %s is not exported%s\n' "${1}" "${2}"
  fi
}

cat <<EEE
Env vars auth.sh is called with:

EEE

_show CLIAUTH_SCHEMA " (.env is used, if it defines it)"
_show CLIAUTH_HOSTNAME " (.env is used, if it defines it)"
_show CLIAUTH_PORT " (.env is used, if it defines it)"
_show CLIAUTH_PATH " (.env is used, if it defines it)"
_show CLIAUTH_NO_BROWSER ": the browser is opened"
_show CLIAUTH_JSON ": in terminal mode the fields are asked one by one"
_show CLIAUTH_BINARY ": auth.ts (node) does the work, not the Go binary"

echo ""

unset -f _show

export NODE_OPTIONS=

echo " ========== here start output from the tool ============= "

# generated with (open to change it):
# http://localhost:4339/auth.html?project=github.com/stopsopa/stopsopa.github.io&script=auth/json.sh&fields=test_field:TEST_FIELD&mode=json
# ${_DIR} - directory where auth.sh lives (bash/auth)
source "${_DIR}/auth.sh" "?p=github.com/stopsopa/stopsopa.github.io&s=auth/json.sh" --html --json username password test_field <<EEE
<script src="https://stopsopa.github.io/alert-webcomponent/alert-box.js"></script>
<!-- the html is rendered above the form in full width of the page - the width is limited here -->
<div style="max-width: 1000px; margin: 0 auto">
<alert-box type="tip" data-oneline>Let Bitwarden fill the fields in.</alert-box>
</div>
EEE

# from here: ${JSON_STDOUT} = {"username":"...","password":"...","test_field":"..."}

# use the json. Here: each value extracted with cliauth --get (json goes through stdin, not through arguments,
# to not expose it in the list of processes)
USERNAME="$(cliauth --get username <<< "${JSON_STDOUT}")"
PASSWORD="$(cliauth --get password <<< "${JSON_STDOUT}")"
TEST_FIELD="$(cliauth --get test_field <<< "${JSON_STDOUT}")"

# just to prove the values arrived - never do that in real script
cat <<EEE

  JSON_STDOUT: >${JSON_STDOUT}<

  USERNAME:   >${USERNAME}<
  PASSWORD:   >${PASSWORD}<
  TEST_FIELD: >${TEST_FIELD}<

EEE

