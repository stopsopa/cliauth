
#
# Demo of cliauth --export --map: captures 3 values typed (or autofilled by Bitwarden) in the browser
# and exports them as env vars of this script:
#
#   field in the browser    env var
#   username                ENV_TARGET_USERNAME
#   password                ENV_TARGET_PASSWORD
#   extra_data              ENV_TARGET_EXTRA_DATA
#
# Can be called from any directory. It is the baseline of how cliauth is meant to be used in mode --map:
# copy STEP 4 to your own script (the generator - web/auth.html opened directly - produces the same).
#
# Which cliauth is used: freshly compiled one from bin/<arch>/ of this repository when it exists
# (/bin/bash compile.sh), otherwise the one from PATH.
#
# Examples:
#
#   /bin/bash examples/env_vars.sh
#       default browser
#
#   /bin/bash examples/env_vars.sh --browser Firefox
#       particular browser
#
#   CLIAUTH_SCHEMA="http" CLIAUTH_HOSTNAME="localhost" CLIAUTH_PORT="4339" CLIAUTH_PATH="" /bin/bash examples/env_vars.sh
#       landing page from particular server (answer "n" to the first question)
#
# Interactive: at the start it asks which landing page (auth.html) should be opened:
#   Enter - public (default): https://stopsopa.github.io/cliauth/auth.html
#             CLIAUTH_SCHEMA="https" CLIAUTH_HOSTNAME="stopsopa.github.io" CLIAUTH_PORT="443" CLIAUTH_PATH="/cliauth"
#   l     - local: http://localhost:4339/auth.html (start it first in another terminal: xx "serve web")
#             CLIAUTH_SCHEMA="http" CLIAUTH_HOSTNAME="localhost" CLIAUTH_PORT="4339" CLIAUTH_PATH=""
#   n     - nothing is changed: what is already exported is used (like in the example above)
#   Enter and l export these four, they win over the ones passed like in the example above.
# Then, second question: if CLIAUTH_NO_BROWSER=true should be exported (terminal mode of cliauth:
# no browser, the fields are asked in the terminal).
#   y     - it is exported
#   Enter - no (default), the browser is opened as usual
# Then, only in terminal mode, third question: if all values should be pasted at once as one json
# copied from the page (CLIAUTH_JSON):
#   y     - CLIAUTH_JSON=true is exported
#   Enter - no (default), the fields are asked one by one
# Not asked when stdin is not a terminal.
#

# STEP 1: find the directory of this script, to find the binary no matter from where this script is called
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

# STEP 2: make "cliauth" available. ARCH_DIR of this machine comes from bash/detect_arch.sh
source "${_ROOT}/bash/detect_arch.sh"

if [[ -f "${_ROOT}/bin/${ARCH_DIR}/cliauth" ]]; then

  export PATH="${_ROOT}/bin/${ARCH_DIR}:${PATH}"
fi

if ! command -v cliauth > /dev/null 2>&1; then

  echo "${0} error: cliauth not found: neither >${_ROOT}/bin/${ARCH_DIR}/cliauth< (run: /bin/bash compile.sh) nor in PATH"

  exit 1
fi

# STEP 3: two questions (see the top comment). Not asked when stdin is not a terminal (pipe, CI)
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

  n     - no, use what is already exported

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

  # second question: terminal mode of cliauth (no listener, no browser - the fields are asked in the terminal)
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

    # third question, only in terminal mode: one by one, or all at once as one json copied from the page
    cat <<EEE

All values pasted at once, as one json copied from the page:

  CLIAUTH_JSON=true

  y     - yes, export it
  Enter - no (default), the fields are asked one by one

EEE

    printf "One json? [y/N]: "

    read -r _ANSWER

    if [[ "${_ANSWER}" == "y" || "${_ANSWER}" == "Y" ]]; then

      export CLIAUTH_JSON="true"
    fi
  fi
fi

# STEP 4: the call.
#   - cliauth is a binary: it can't export anything to this shell itself. With --export it prints
#     "export ENV='value'" lines, they are captured and evaluated in the next line
#   - the heredoc (html shown on the page above the form) is attached to the group { ...; }:
#     cliauth inherits it as stdin. Not written inside of $(...): bash 3.2 of macOS can't parse it there
#   - || exit 1: cliauth failed (timeout, tab closed, Ctrl+C) - its message is already on stderr
#   - "${@}": only to pass --browser from the command line of this demo, don't copy it to your script
{ CLIAUTH_EXPORTS="$(cliauth "?p=github.com/stopsopa/cliauth&s=examples/env_vars.sh" "${@}" --html --export --map username ENV_TARGET_USERNAME password ENV_TARGET_PASSWORD extra_data ENV_TARGET_EXTRA_DATA)"; } <<EEE || exit 1
<script src="https://stopsopa.github.io/alert-webcomponent/alert-box.js"></script>
<!-- the html is rendered above the form in full width of the page - the width is limited here -->
<div style="max-width: 1000px; margin: 0 auto">
<alert-box type="important" alert="Environment variables">
  The values will be exported in the calling shell as
  <ul>
    <li>ENV_TARGET_USERNAME</li>
    <li>ENV_TARGET_PASSWORD</li>
    <li>ENV_TARGET_EXTRA_DATA</li>
  </ul>
</alert-box>
<h2>Custom html from env_vars.sh</h2>
<p>
  This block was passed through <b>stdin</b> of cliauth by ${0}.
</p>
</div>
EEE

# cliauth printed: export ENV='value' lines (values in single quotes, safe to eval)
eval "${CLIAUTH_EXPORTS}"

# STEP 5: just print them to prove they arrived - never do that in real script
cat <<EEE

  ENV_TARGET_USERNAME:   >${ENV_TARGET_USERNAME}<
  ENV_TARGET_PASSWORD:   >${ENV_TARGET_PASSWORD}<
  ENV_TARGET_EXTRA_DATA: >${ENV_TARGET_EXTRA_DATA}<

EEE

# STEP 6: the shortest form - one value, no html
CLIAUTH_EXPORTS="$(cliauth "?test=abc&two=val#some_hash" "${@}" --export --map password ENV_TARGET_PASSWORD)" || exit 1

eval "${CLIAUTH_EXPORTS}"

cat <<EEE

  ENV_TARGET_PASSWORD:   >${ENV_TARGET_PASSWORD}<

EEE
