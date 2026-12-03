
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
# Interactive: at the start it asks which landing page (auth.html) should be opened:
#   Enter - public (default): https://stopsopa.github.io/cliauth/auth.html
#             CLIAUTH_SCHEMA="https" CLIAUTH_HOSTNAME="stopsopa.github.io" CLIAUTH_PORT="443" CLIAUTH_PATH="/cliauth"
#   l     - local: http://localhost:4339/auth.html (start it first in another terminal: xx "serve web")
#             CLIAUTH_SCHEMA="http" CLIAUTH_HOSTNAME="localhost" CLIAUTH_PORT="4339" CLIAUTH_PATH=""
#   n     - nothing is changed: what is already exported is used (like in the example above)
#   Enter and l export these four, they win over the ones passed like in the example above.
# Then, second question: if CLIAUTH_NO_BROWSER=true should be exported (terminal mode of auth.sh:
# no browser, the fields are asked in the terminal).
#   y     - it is exported
#   Enter - no (default), the browser is opened as usual
# Not asked when stdin is not a terminal.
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

# STEP 2: ask if the landing page (auth.html) should be opened from the local dev server
# instead of the server defined in .env (auth.sh: variables already exported win over .env).
# Not asked when stdin is not a terminal (pipe, CI) - then nothing is overridden.
if [[ -t 0 ]]; then

  cat <<EEE

Which landing page (auth.html) should be opened:

  Enter - public (default): https://stopsopa.github.io/cliauth/auth.html

            CLIAUTH_SCHEMA="https"
            CLIAUTH_HOSTNAME="stopsopa.github.io"
            CLIAUTH_PORT="443"
            CLIAUTH_PATH="/cliauth"

  l     - local: http://localhost:4339/auth.html (start it first in another terminal: xx "serve web")

            CLIAUTH_SCHEMA="http"
            CLIAUTH_HOSTNAME="localhost"
            CLIAUTH_PORT="4339"
            CLIAUTH_PATH=""

  n     - no, use what is defined in .env (or already exported)

EEE

  printf "Landing page? [Enter/l/n]: "

  read -r _ANSWER

  if [[ "${_ANSWER}" == "l" || "${_ANSWER}" == "L" ]]; then

    export CLIAUTH_SCHEMA="http"
    export CLIAUTH_HOSTNAME="localhost"
    export CLIAUTH_PORT="4339"
    export CLIAUTH_PATH=""

  # everything except l / L and n / N (also just Enter) means public
  elif [[ "${_ANSWER}" != "n" && "${_ANSWER}" != "N" ]]; then

    export CLIAUTH_SCHEMA="https"
    export CLIAUTH_HOSTNAME="stopsopa.github.io"
    export CLIAUTH_PORT="443"
    export CLIAUTH_PATH="/cliauth"
  fi

  # second question: terminal mode of auth.sh (no listener, no browser - the fields are asked in the terminal)
  cat <<EEE

Terminal mode (no browser, values typed in the terminal):

  CLIAUTH_NO_BROWSER=true

  y     - yes, export it
  Enter - no (default), open the browser as usual

EEE

  printf "Terminal mode? [y/N]: "

  read -r _ANSWER

  if [[ "${_ANSWER}" == "y" || "${_ANSWER}" == "Y" ]]; then

    export CLIAUTH_NO_BROWSER="true"
  fi
fi

export NODE_OPTIONS=

# generated with (open to change it):
# https://stopsopa.github.io/cliauth/auth.html?project=https://github.com/stopsopa/stopsopa.github.io&script=scripts/secureenv.sh&fields=abcc:ABCC&mode=json
# ${_DIR} - directory where auth.sh lives (bash/auth)
source "${_DIR}/auth.sh" "?p=github.com/stopsopa/stopsopa.github.io&s=scripts/secureenv.sh" --html --json username password abcc <<EEE
<script src="https://stopsopa.github.io/alert-webcomponent/alert-box.js"></script>
<!-- the html is rendered above the form in full width of the page - the width is limited here -->
<div style="max-width: 1000px; margin: 0 auto">
<alert-box type="tip" data-oneline>Let Bitwarden fill the fields in.</alert-box>
</div>
EEE

# from here: ${JSON_STDOUT} = {"username":"...","password":"...","abcc":"..."}

# use the json. Here: each value extracted with node (json goes through stdin, not through arguments,
# to not expose it in the list of processes)
USERNAME="$(node -e 'process.stdout.write(JSON.parse(require("fs").readFileSync(0, "utf8")).username)' <<< "${JSON_STDOUT}")"
PASSWORD="$(node -e 'process.stdout.write(JSON.parse(require("fs").readFileSync(0, "utf8")).password)' <<< "${JSON_STDOUT}")"
ABCC="$(node -e 'process.stdout.write(JSON.parse(require("fs").readFileSync(0, "utf8")).abcc)' <<< "${JSON_STDOUT}")"

# just to prove the values arrived - never do that in real script
cat <<EEE

  JSON_STDOUT: >${JSON_STDOUT}<

  USERNAME: >${USERNAME}<
  PASSWORD: >${PASSWORD}<
  ABCC:     >${ABCC}<

EEE

