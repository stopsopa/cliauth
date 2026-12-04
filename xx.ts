// github edit  : https://github.com/stopsopa/xx/edit/main/templates/xx.ts

// in order to run any xx command with custom export env var:
// (shopt -s expand_aliases; export ENVFILE=.env.ci; xx "docker up")

// 🚀 -
// ✅ -
// ⚙️  -
// 🗑️  -
// 🛑 -
// to call other xx commands from inside any xx command use:
//    shopt -s expand_aliases && source ~/.bashrc
// after that just do:
//   xx <command_name>
const S = "\\";
const GRAY = "\x1b[38;5;244m",
  BLACK = "\x1b[30m",
  RED = "\x1b[31m",
  GREEN = "\x1b[32m",
  YELLOW = "\x1b[33m",
  BLUE = "\x1b[34m",
  MAGENTA = "\x1b[35m",
  CYAN = "\x1b[36m",
  WHITE = "\x1b[37m",
  BOLD = "\x1b[1m",
  REVERSE = "\x1b[7m",
  RESET = "\x1b[0m";

const enter = `printf '\n${GREEN}Press Enter to continue (any other key exits)...${RESET}\n';old=$(stty -g);stty -icanon -echo
IFS= read -r -n1 k 2>/dev/null||IFS= read -r k;stty "$old"
[ -n "$k" ]&&exit 0;`;

const esc = `printf '\n${GREEN}Press any key to continue (Esc to exit)...${RESET}\n';old=$(stty -g);stty -icanon -echo
IFS= read -r -n1 k 2>/dev/null||IFS= read -r k;stty "$old"
[ "$k" = "$(printf '\\033')" ]&&exit 0;`;

type Command = {
  // required. Shell script, written to xx_generated.sh and executed with /bin/bash
  command: string;
  // default: name of the command. Shown under the menu for the selected row
  description?: string;
  // default: false = run straight away
  // true = ask "Run command?" first (XX_CONFIRM=false skips the question)
  confirm?: boolean;
  // default: false = executed with /bin/bash as a separate process
  // true = sourced in the current shell (cd, export, source venv/bin/activate stay after it ends)
  source?: boolean;
  // default: 0. Lower goes first: negative = top, positive = bottom
  // commands with the same order stay in the order of this file
  order?: number;
};

type Commands = Record<string, Command>;

type Ctx = {
  // arguments given after the name of the command: xx <name> [args]
  args: string[];
  // directory xx was called in. The script of the command is executed there,
  // also when this file lives somewhere else (xx --config <path>, XX_CONFIG)
  cwd: string;
  // absolute path of this file
  configPath: string;
  // absolute path of the directory of this file, to reach files living next to it:
  //   command: `/bin/bash "${ctx.configDir}/xx/tool.sh" "\${@}"`
  configDir: string;
};

export default (setup: Commands, ctx: Ctx): Commands => {
  return {
    help: {
      command: `
set -e

cat <<EEE

  🐙 GitHub: $(git ls-remote --get-url origin | awk '{\$1=\$1};1' | tr -d '\\n' | sed -E 's/git@github\\.com:([^/]+)\\/(.+)\\.git/https:\\/\\/github.com\\/\\1\\/\\2/g')

  cliauth: values from the password manager (Bitwarden) in the browser delivered to a cli script.

    go/      the tool: one Go binary without dependencies + go/web/ (static landing page + generator)
    auth/    the original implementation (bash + node), the specification: auth/SPEC.md
    bash/    scripts of this repository (exportsource.sh for auth/, dist.sh, release_notes.sh)

  xx compile               build go/bin/<arch>/cliauth       (optional argument: version, e.g. xx compile v1.2.3)
  xx test                  everything: go vet + go test, node --test go/web, bash -n + node --test auth
  xx "test go"             only go
  xx "test web"            only go/web/ (needs node, no npm install)
  xx "test auth"           only auth/ (needs node 22.18+, no npm install)
  xx "serve web"           serve go/web/ on http://localhost:4339 for local development of the page
  xx "example json"        compile + go/examples/json.sh
  xx "example env_vars"    compile + go/examples/env_vars.sh
  xx "auth json"           auth/json.sh      (the original bash + node implementation)
  xx "auth env_vars"       auth/env_vars.sh  (the original bash + node implementation)
  xx "update test"         only the tests of cliauth --update (two real binaries, fake releases in a local directory)
  xx dist                  all files of a release in dist/ (binaries of all platforms, cliauth-web.tar.gz, SHA256SUMS.txt)
  xx "release notes preview" v1.0.0
                           the body of the release page for that tag, without releasing
  xx publish               new tag (patch / minor / major) pushed: github actions build and publish the release
                           (before it: section "## <new tag>" in changelog.md)

  github actions (.github/workflows/ci.yml): every push runs the tests and the build, only a pushed
  semver tag (xx publish) creates a release

  env vars of the tool (all of them):
    CLIAUTH_SCHEMA  CLIAUTH_HOSTNAME  CLIAUTH_PORT  CLIAUTH_PATH     where auth.html is deployed
    CLIAUTH_NO_BROWSER=true                            terminal mode
    CLIAUTH_JSON=true                                  terminal mode: all values pasted at once as one json
    CLIAUTH_CONFIRM=false  CLIAUTH_RELEASES            only for: cliauth --update

EEE
`,
      description: `what is this repository and what can be run here`,
      source: false,
      confirm: false,
    },
    [`compile`]: {
      command: `
set -e

# go/compile.sh prints the path relative to go/, here it is shown relative to the root of this repository
BIN="\$(/bin/bash go/compile.sh "\${@}")"

echo "go/\${BIN}"
`,
      description: `build the cliauth binary for this machine: go/bin/<arch>/cliauth. Optional argument: version reported by the binary (default: dev), e.g. xx compile v1.2.3`,
      confirm: false,
    },
    [`test`]: {
      command: `
set -e

/bin/bash test.sh
`,
      description: `all tests, the same as github actions run on every push: go vet + go test, node --test go/web (the generator), bash -n of all scripts + node --test auth (the original implementation)`,
      confirm: false,
    },
    [`test go`]: {
      command: `
set -e

/bin/bash test.sh go
`,
      description: `only go vet + go test`,
      confirm: false,
    },
    [`test web`]: {
      command: `
set -e

/bin/bash test.sh web
`,
      description: `only node --test of go/web/*.test.js and go/web/lib/*.test.js (needs node, no npm install)`,
      confirm: false,
    },
    [`test auth`]: {
      command: `
set -e

/bin/bash test.sh auth
`,
      description: `only auth/: bash -n of all scripts + node --test of auth/*.test.ts and auth/lib/*.test.ts (needs node 22.18+, no npm install)`,
      confirm: false,
    },
    [`update test`]: {
      command: `
set -e

cd go

go test -count=1 -v -run 'TestUpdate|TestValidTag|TestTagFromRedirect|TestChecksumFor|TestNewReleases' ./...
`,
      description: `only the tests of cliauth --update (go/update_test.go): builds two binaries with real versions and updates between them, releases faked in a local directory and over a local http server`,
      confirm: false,
    },
    [`serve web`]: {
      command: `
set -e

# ARCH_DIR of this machine: where go/compile.sh puts the binary
source go/bash/detect_arch.sh

# relative to the root of this repository
BIN_DIR="go/bin/\${ARCH_DIR}"

BIN_STATE="exists"

if [ ! -f "\${BIN_DIR}/cliauth" ]; then
  BIN_STATE="NOT COMPILED YET, run: xx compile"
fi

cat <<EEE

  serving go/web/ on http://localhost:4339/auth.html (Ctrl+C to stop)

  in another terminal, in the root of this repository, point cliauth to this server.
  These four are the parts of the url of the page: <schema>://<hostname>:<port><path>/auth.html
  (CLIAUTH_PATH is the directory of auth.html ON THE SERVER, it has nothing to do with the binary):

    export CLIAUTH_SCHEMA="http"
    export CLIAUTH_HOSTNAME="localhost"
    export CLIAUTH_PORT="4339"
    export CLIAUTH_PATH=""            # auth.html is in the root of this server: http://localhost:4339/auth.html

  where the binary is - the one compiled in this repository (\${BIN_DIR}/cliauth: \${BIN_STATE}):

    export PATH="\${BIN_DIR}:\\\${PATH}"

  then:

    cliauth --version
    cliauth "?p=github.com/stopsopa/cliauth&s=test" --json username password

  (the public page instead, https://stopsopa.github.io/cliauth/auth.html:

    export CLIAUTH_SCHEMA="https"
    export CLIAUTH_HOSTNAME="stopsopa.github.io"
    export CLIAUTH_PORT="443"
    export CLIAUTH_PATH="/cliauth"    # auth.html is in the directory /cliauth of that server
  )

  generator: http://localhost:4339/auth.html

EEE

python3 -m http.server 4339 --bind 127.0.0.1 --directory go/web
`,
      description: `serve go/web/ (landing page + generator) on http://localhost:4339 with python3, for local development of the page`,
      confirm: false,
    },
    [`example json`]: {
      command: `
set -e

/bin/bash go/compile.sh

/bin/bash go/examples/json.sh "\${@}"
`,
      description: `compile + go/examples/json.sh: demo of cliauth --json (asks which server to use and if terminal mode). Optional arguments are passed to cliauth, e.g. xx "example json" --browser Firefox`,
      confirm: false,
    },
    [`example env_vars`]: {
      command: `
set -e

/bin/bash go/compile.sh

/bin/bash go/examples/env_vars.sh "\${@}"
`,
      description: `compile + go/examples/env_vars.sh: demo of cliauth --export --map (asks which server to use and if terminal mode). Optional arguments are passed to cliauth, e.g. xx "example env_vars" --browser Firefox`,
      confirm: false,
    },
    [`auth json`]: {
      command: `
set -e

/bin/bash auth/json.sh "\${@}"
`,
      description: `auth/json.sh: demo of the original implementation (auth.sh + auth.ts, needs node), sourced auth.sh --json. Asks which server to use and if terminal mode`,
      confirm: false,
    },
    [`auth env_vars`]: {
      command: `
set -e

/bin/bash auth/env_vars.sh "\${@}"
`,
      description: `auth/env_vars.sh: demo of the original implementation (auth.sh + auth.ts, needs node), sourced auth.sh --map. Asks which server to use and if terminal mode`,
      confirm: false,
    },
    [`dist`]: {
      command: `
set -e

/bin/bash bash/dist.sh "\${@}"
`,
      description: `build all files of a release in dist/, exactly as github actions do: binaries of all platforms, cliauth-web.tar.gz, SHA256SUMS.txt. Optional argument: version (default: dev), e.g. xx dist v1.2.3`,
      confirm: false,
    },
    [`release notes preview`]: {
      command: `
set -e

TAG="\${1:-v0.0.0}"

# the same shape the release job gives to bash/release_notes.sh: all files + SHA256SUMS.txt
TMP="\$(mktemp -d)"

# progress of the build goes to stderr, stdout stays clean: xx "release notes preview" > notes.md
/bin/bash bash/dist.sh "\${TAG}" "\${TMP}" > /dev/null

/bin/bash bash/release_notes.sh "\${TAG}" stopsopa/cliauth "\${TMP}"

rm -rf "\${TMP:?}"
`,
      description: `print the body of the github release page. Optional argument: tag, to see its section of changelog.md, e.g. xx "release notes preview" v1.0.0`,
      confirm: false,
    },
    [`publish`]: {
      command: `
set -e
/bin/bash tag.sh "\$@"
`,
      description: `create and push new tag (choose patch / minor / major, or: xx publish patch), github actions (.github/workflows/ci.yml) will test, build and publish the release`,
      confirm: false,
    },
    ...setup,
  };
};
