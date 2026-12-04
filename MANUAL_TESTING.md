# Manual testing

What can't be tested automatically: a real browser, Bitwarden filling the form in, a real terminal.
Automatic tests: `xx test` ([test.sh](test.sh)).

Two demo scripts cover everything, and the same two scripts test **every implementation**:

| script                                   | what it calls                             | result                                  |
| ---------------------------------------- | ----------------------------------------- | --------------------------------------- |
| [auth/json.sh](auth/json.sh)             | `source auth.sh ... --json <fields>`      | `${JSON_STDOUT}`, each value extracted  |
| [auth/env_vars.sh](auth/env_vars.sh)     | `source auth.sh ... --map <field> <ENV>`  | env vars exported in the calling shell  |

Which program does the work is decided by one env var, `CLIAUTH_BINARY` (see the top of
[auth/auth.sh](auth/auth.sh)) - **three flavours** of every call:

| `CLIAUTH_BINARY`                                   | what does the work                                    | needs                                  |
| -------------------------------------------------- | ----------------------------------------------------- | -------------------------------------- |
| `"${HOME}/.cliauth/cliauth"` (or wherever it is)   | Go, the **released** binary installed on this machine | [README.md → Install](README.md#install) |
| `"go/bin/arm64/cliauth"`                           | Go, the binary **built here** from `go/`               | `xx compile` (go)                      |
| not defined                                        | bash + node: `node auth/auth.ts`                       | node 22.18+                            |

`auth.sh` stays in all three: it is what adds the sourced mode (exports, `JSON_STDOUT`) on top of the program
which opens the browser / asks in the terminal and prints the values. With `CLIAUTH_BINARY` that program is a
Go binary instead of `auth.ts` - same arguments, same stdout.

The installed one is the last release, the built one is the code of this repository: something what works
with the second and not with the first is simply not released yet (`cliauth --version` of each says what it is,
the badge in the top left corner of the page says the version of the page).

## Before

```sh
# in the root of this repository

# the Go binary of this machine: prints its path, e.g. go/bin/arm64/cliauth
xx compile

# the page, in another terminal (only when "local" is going to be selected below)
xx "serve web"
```

`go/bin/arm64/cliauth` below: on a machine with another architecture it is `go/bin/x64/cliauth`
(`xx compile` prints the right one).

## The calls

Every call asks three things (menus: arrows + Enter):

1. the landing page: `public` (https://stopsopa.github.io/cliauth/auth.html, what is released), `local`
   (http://localhost:4339/auth.html, what is in `go/web/` now - **use this one to test changes of the page**), `keep`
2. where the values are provided: `browser`, `cli` (`CLIAUTH_NO_BROWSER=true`)
3. only for `cli`: `fields` (one by one), `json` (`CLIAUTH_JSON=true`: all at once)

Then it prints the env vars it is going to use, and starts.

### 1. Go, installed (the last release)

```sh
CLIAUTH_BINARY="${HOME}/.cliauth/cliauth" /bin/bash auth/json.sh
CLIAUTH_BINARY="${HOME}/.cliauth/cliauth" /bin/bash auth/env_vars.sh
```

Installed somewhere else and in `PATH`: `CLIAUTH_BINARY="$(command -v cliauth)" /bin/bash auth/json.sh`

### 2. Go, built here

```sh
CLIAUTH_BINARY="go/bin/arm64/cliauth" /bin/bash auth/json.sh
CLIAUTH_BINARY="go/bin/arm64/cliauth" /bin/bash auth/env_vars.sh
```

### 3. bash + node

```sh
/bin/bash auth/json.sh
/bin/bash auth/env_vars.sh
```

Before the call each of them prints the env vars it is going to use, e.g. `public`, `browser`, flavour 2:

```sh
  export CLIAUTH_SCHEMA="https"
  export CLIAUTH_HOSTNAME="stopsopa.github.io"
  export CLIAUTH_PORT="443"
  export CLIAUTH_PATH="/cliauth"
  # CLIAUTH_NO_BROWSER is not exported: the browser is opened
  # CLIAUTH_JSON is not exported: in terminal mode the fields are asked one by one
  export CLIAUTH_BINARY="go/bin/arm64/cliauth"
```

The line with `CLIAUTH_BINARY` confirms which flavour is running, and so do the messages: they start with
`cliauth:` (Go) or `auth.ts:` (node).

`auth/json.sh` reads the values back with `cliauth --get`, so it needs some `cliauth` in `PATH` in every flavour
(also in the third one): `export PATH="${HOME}/.cliauth:${PATH}"` or `export PATH="${PWD}/go/bin/arm64:${PATH}"`.

The Go binary on its own, without `auth.sh` (stdout captured, `--export` + `eval` instead of the sourced mode):
`xx "example json"`, `xx "example env_vars"` ([go/examples/](go/examples/)).

## What to run

Each row for all three flavours and for both scripts.

| # | answers                    | what happens                                                                                   |
| - | -------------------------- | ---------------------------------------------------------------------------------------------- |
| 1 | `local`, `browser`         | the browser opens the form, Bitwarden fills it in, "Send to CLI" -> the values are printed, the tab closes |
| 2 | `local`, `cli`, `fields`   | nothing opens. Open the printed url by hand, copy each value with its "Copy" button, paste one by one |
| 3 | `local`, `cli`, `json`     | nothing opens. Open the printed url by hand, "Copy json" (the tab closes after a second), paste once |
| 4 | `public`, `browser`        | as 1, against the released page                                                                |

## What to check

In every mode the same is printed (to stderr), in this order:

- [ ] **the login item in Bitwarden**: its name (green) and the regular expression for its field "URI" (blue).
      A login item created with exactly these two is offered by Bitwarden on the page
- [ ] **the generator of this call** (black on green): opened, it shows the project, the script and the fields
      of the call, and its snippet calls the same thing
- [ ] **last, right before the prompt / before waiting, in reverse colors: the url to visit** -
      terminal: the page to open by hand (`<page>?p=...&s=...#manual.<fields>`),
      browser: the url which is being opened (`opening ...`)

Browser (rows 1, 4):

- [ ] the address bar shows only `...?p=...&s=...` (port and state are removed from it)
- [ ] the html passed with `--html` is above the fields
- [ ] after "Send to CLI" the values are printed by the script and the tab closes (or says it can be closed)
- [ ] closing the tab instead: the script ends with `error: the tab of the browser was closed`, exit code 1
- [ ] Ctrl+C in the terminal instead: the tab closes
- [ ] the link "generator" at the bottom opens the generator with the fields of the call

Terminal (rows 2, 3):

- [ ] the printed url opens the page "Values for the terminal": the fields with "Copy" buttons, under them the json
- [ ] Bitwarden fills the fields in, the json follows (every value in it is base64)
- [ ] row 2: each value pasted, a field with `pass`, `secret` or `token` in the name is not echoed
- [ ] row 3: "Copy json" -> pasted once (not echoed) -> the same values as in row 2. The page removes the values
      and closes the tab a second after the button. "Prettify json" only changes how the json is shown
- [ ] pasting something else than the json: an error saying so, exit code 1
- [ ] Ctrl+C at a prompt: exit code 1, the terminal echoes again

The result, the same in every row and in every flavour:

- [ ] `auth/json.sh`: `JSON_STDOUT` and the values extracted from it are what was typed / filled in
- [ ] `auth/env_vars.sh`: the env vars have the values

## Without the menus

The questions are skipped when stdin is not a terminal - then the env vars decide. In a terminal: answer `keep`
to the first one and export what is needed before:

```sh
export CLIAUTH_SCHEMA="http"
export CLIAUTH_HOSTNAME="localhost"
export CLIAUTH_PORT="4339"
export CLIAUTH_PATH=""

# one particular browser
BROWSER="Firefox" /bin/bash auth/json.sh

# give up sooner than after 120 sec
AUTH_TIMEOUT=10 CLIAUTH_BINARY="go/bin/arm64/cliauth" /bin/bash auth/json.sh
```

`BROWSER`, `AUTH_TIMEOUT`, `AUTH_PORT` are env vars of `auth.sh`; with `CLIAUTH_BINARY` it passes them to the
binary as `--browser`, `--timeout`, `--port`.
