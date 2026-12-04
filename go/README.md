# cliauth

Delivers secrets kept in a password manager (Bitwarden) to a shell script, using the browser extension
of the password manager as the transport. No cli of the password manager, no backend.

1. a script calls `cliauth`
2. the browser opens on a fixed url of a static landing page (`web/auth.html`, deployed anywhere)
3. Bitwarden matches a login item by that url and fills the generated form in
4. the user submits, the values come back to the script on stdout

One binary without dependencies (Go) + one directory of static files (`web/`).
Go port of `bash/auth` from https://github.com/stopsopa/stopsopa.github.io

## Setup

Released binaries and the archive of the page: [README.md → Install](../README.md#install) in the root of the repository.

1. binary `cliauth` in `PATH` (`/bin/bash compile.sh` builds `bin/<arch>/cliauth`)
2. directory `web/` deployed on any static hosting, the page available as `<server>/auth.html`
3. env vars pointing to that page - the whole configuration of the tool. **One** of the two blocks:

```bash
# public page: https://stopsopa.github.io/cliauth/auth.html
export CLIAUTH_SCHEMA="https"                 # required: http or https
export CLIAUTH_HOSTNAME="stopsopa.github.io"  # required
export CLIAUTH_PORT="443"                     # optional, skipped in the url when default for the schema
export CLIAUTH_PATH="/cliauth"                # optional, directory of auth.html on the server
```

```bash
# local page: http://localhost:4339/auth.html  (xx "serve web")
export CLIAUTH_SCHEMA="http"
export CLIAUTH_HOSTNAME="localhost"
export CLIAUTH_PORT="4339"
export CLIAUTH_PATH=""
```

The url is built as `<schema>://<hostname>[:<port>][<path>]/auth.html`. `CLIAUTH_PATH` is empty when
`auth.html` is in the root of the server.

```bash
export CLIAUTH_NO_BROWSER=true                # optional: terminal mode (see below)
export CLIAUTH_JSON=true                      # optional, only in terminal mode: all values pasted as one json
```

There are no other env vars of the tool itself, everything else is an argument.
Two more are read only by `cliauth --update`: `CLIAUTH_CONFIRM`, `CLIAUTH_RELEASES` (see [Update](#update)).

## Usage

```
cliauth "<suffix>" [--browser <name>] [--html] [--timeout <sec>] [--port <port>]
                   [--json <field> ... | [--export] --map <field> <ENV> ...]
cliauth --get <field>
cliauth --update [<tag> | --check]
cliauth --version
cliauth --help
```

- `<suffix>` - required, what goes after `/auth.html`: query and/or hash, starts with `?` or `#`.
  Convention: `?p=<project>&s=<script>` - it identifies who is asking and Bitwarden matches the login item by it.
- only the values go to stdout, everything else to stderr. Exit code: 0 delivered, 1 error / timeout / cancelled.

| arguments                          | stdout                                              |
| ---------------------------------- | --------------------------------------------------- |
| none                               | one field `password`, printed as it is              |
| `--json <field> ...`               | one line: `{"field":"value",...}`                   |
| `--map <field> <ENV> ...`          | lines `ENV='value'`                                 |
| `--export --map <field> <ENV> ...` | lines `export ENV='value'` (for `eval`)             |
| `--get <field>` (json from stdin)  | value of one field of the json printed by `--json`  |

| option            | meaning                                                                          |
| ----------------- | -------------------------------------------------------------------------------- |
| `--html`          | html from stdin is shown on the page above the fields, its `<script>` tags run   |
| `--browser <x>`   | macOS: application name or path of `*.app`, linux / windows: binary              |
| `--timeout <sec>` | default 120                                                                      |
| `--port <port>`   | port of the listener on 127.0.0.1, default: free port picked by the system       |

Fields: names `a-z A-Z 0-9 _`, unique, `state` is reserved. A field with `pass`, `secret` or `token` in the name
is masked in the browser and not echoed in terminal mode. Bitwarden fills `username` / `password` from the login item
itself and other fields from its custom fields with the same names.

### In a script

`cliauth` is a binary: it can't export variables to the calling shell, so its stdout is captured.

```bash
# one value
PASSWORD="$(cliauth "?p=github.com/me/project&s=deploy.sh")" || exit 1

# env vars
CLIAUTH_EXPORTS="$(cliauth "?p=github.com/me/project&s=deploy.sh" --export --map username MY_USER password MY_PASS)" || exit 1
eval "${CLIAUTH_EXPORTS}"

# json
JSON_STDOUT="$(cliauth "?p=github.com/me/project&s=deploy.sh" --json username password)" || exit 1
USERNAME="$(cliauth --get username <<< "${JSON_STDOUT}")"
```

With html above the form the heredoc is attached to a group, not written inside of `$(...)`
(bash 3.2 of macOS can't parse a heredoc with quotes there):

```bash
{ CLIAUTH_EXPORTS="$(cliauth "?p=github.com/me/project&s=deploy.sh" --html --export --map password MY_PASS)"; } <<EEE || exit 1
<h2>Production database</h2>
<p>Password of user <b>admin</b></p>
EEE

eval "${CLIAUTH_EXPORTS}"
```

Don't write these by hand: the generator produces them. Working demos: `examples/env_vars.sh`, `examples/json.sh`.

## Update

```
cliauth --update            update to the latest release
cliauth --update <tag>      install the given release (also an older one), e.g. v0.1.0
cliauth --update --check    only say whether there is something newer, change nothing
```

The binary replaces itself with a release from https://github.com/stopsopa/cliauth/releases
(`update.go`, the idea and the order of steps: `UPDATE_IMPLEMENTATION.md` of https://github.com/stopsopa/xx):

1. the latest tag is read from the redirect of `<releases>/latest` (no api, no token)
2. `SHA256SUMS.txt` and the binary of this platform are downloaded, the binary to `<installed>.new-<pid>`,
   next to the installed file
3. its sha256 has to match, then it is executed: `--version` has to print the tag.
   Until here nothing installed was touched
4. the installed file is copied aside, the new one is renamed into its place and executed again;
   when that fails the copy is put back
5. temporary files are always removed

| env var            | meaning                                                                                       |
| ------------------ | --------------------------------------------------------------------------------------------- |
| `CLIAUTH_CONFIRM`  | `false`: don't ask before replacing the file. Without a terminal and without it: error, nothing changed |
| `CLIAUTH_RELEASES` | where the releases are: url or local directory (leading `~/` is home). Default: GitHub        |

Layout of `CLIAUTH_RELEASES`, the same for both forms: `<releases>/latest` (url: redirects to
`<releases>/tag/<tag>`, directory: a file containing the tag) and `<releases>/download/<tag>/<file>`.
The tests use the local form with two really compiled binaries (`update_test.go`), and the url form
with a local http server.

- a local build (`dev`) refuses to update; the comparison is "different", not "newer", so an older tag can be installed
- started through a symlink: the real file is replaced
- no http client or checksum tool is needed on the machine: both are in the standard library of Go
- the checksum comes from the same release as the binary: it protects against a broken download,
  not against somebody who controls the release
- only the binary is updated, the landing page (`web/`) is deployed separately

## Generator

`<server>/auth.html` opened directly (not by `cliauth`) is the generator:

- project + script -> regular expression for Bitwarden (field "URI" of the login item, match detection
  "Regular expression") and the name of the login item (= the first argument of `cliauth`)
- tabs "env vars" (`--map`) / "json" (`--json`): `username` / `password` checkboxes (at least one) and extra fields
- ready to paste snippet, with the url of the generator in a comment - to come back and change it
- its whole state is kept in the url

The page opened by `cliauth` has a small link "generator" at the bottom, prepopulated with what the page knows.

## Terminal mode: `CLIAUTH_NO_BROWSER=true`

For pure terminal environment (ssh, no browser). No listener, no browser. On stderr it prints the name of the
login item in Bitwarden, the regular expression for its field "URI", and a url to open by hand in any browser with Bitwarden (also on another machine):

```
https://stopsopa.github.io/cliauth/auth.html?p=github.com/me/project&s=deploy.sh#manual.username,password
```

That url opens the page in **manual mode**: the same fields, filled in by Bitwarden, each with a "Copy" button,
and under them one json with all values (for `CLIAUTH_JSON=true`, below).
Nothing is sent anywhere from it - there is no listener to send to. Then `cliauth` asks for the fields one by one
(paste what was copied). After the last one everything continues as usual (the same stdout). Input is read from
`/dev/tty`, so it works inside `$(...)` and with `--html`. Ignored in this mode: `--html`, `--browser`,
`--timeout`, `--port`. Ctrl+C: exit 1.

### All values at once: `CLIAUTH_JSON=true`

Only in terminal mode. Instead of asking for the values one by one, the terminal asks once, for one json with
all of them. The manual page always shows that json under the fields (in an editor, with a "Copy json" button):

```bash
export CLIAUTH_NO_BROWSER=true
export CLIAUTH_JSON=true
```

```json
{
  "username": "YWRtaW4=",
  "password": "c2VjcmV0",
  "abc": ""
}
```

- only the values, and every one of them is encoded with base64 (of utf-8), always. `cliauth` decodes all of them.
- base64 only makes the values not readable at a glance (on the screen, in the clipboard history) and safe to paste
  (quotes, spaces, new lines). It is not encryption.
- `CLIAUTH_JSON` changes only what the terminal asks for. The page is the same with and without it: the fields
  with their "Copy" buttons and the json under them. Nothing about it is in the url.
- the paste is not echoed. "Copy json" copies it in one line; a json selected by hand in many lines works too.
  Long values are fine (the limit of the length of a line in a terminal doesn't apply).
- everything after the paste is as usual: the same stdout (plain / `--json` / `--map`).
- any other value than `true` is an error.

## Modes of the page

`auth.html` decides what to show from its own url:

| url                                                    | mode      | what is shown                                                        |
| ------------------------------------------------------ | --------- | -------------------------------------------------------------------- |
| `...#<port>.<state>.<fields>` (opened by `cliauth`)     | form      | the fields + "Send to CLI": the values go to the listener             |
| `?p=...` in the query, or `...#manual.<fields>`         | manual    | the fields with "Copy" buttons and one json with all values, nothing is sent (terminal mode) |
| anything else                                          | generator | regex for Bitwarden, snippet for the script                           |

`p` is enough to tell a call from the generator: every call is `?p=<project>&s=<script>` by convention, and
the generator never uses `p` (its own parameters are `project`, `script`, `fields`...). Without `#manual.<fields>`
the manual mode shows `username` and `password`. The generator links to the manual page of what is defined in it.

## How it works

1. `cliauth` starts http listener on `127.0.0.1` and generates one-time `state`
2. opens `<server>/auth.html<query>#<port>.<state>.<field>,<field>[/<own hash>]`
   (the fragment is never sent to the server hosting the page)
3. the page builds one input per field, removes port and state from the address bar
4. `--html`: the page gets it from `GET /html?state=<state>`
5. submit: `fetch()` `POST /` with the fields and `state`. Blocked fetch: fallback to regular form POST,
   the listener sends the browser back to `auth.html#delivered`
6. values printed to stdout, exit 0, the page closes its tab (`onDelivered()` at the top of `auth.html`)

Both sides watch each other through `GET /wait?state=<state>` - answered straight away, never finished:

| what happened                                | who notices | result                                                        |
| -------------------------------------------- | ----------- | ------------------------------------------------------------- |
| Ctrl+C in the terminal, timeout, kill        | the page    | inputs removed, `onCancelled()` -> the tab is closed          |
| the tab closed (or reloaded, browser closed) | `cliauth`   | `cliauth error: the tab of the browser was closed ...`, exit 1 |

Listener: CORS only for the origin of the landing page, answers Private Network Access preflight, body limit 64KB.

## Differences to bash/auth (auth.sh + auth.ts)

- no `source`: stdout is captured, `--export` + `eval` instead of the sourced `--map`
- no `.env`, no `bash/exportsource.sh`, no node: the 5 env vars above are the whole configuration
- `AUTH_TIMEOUT`, `AUTH_PORT`, `BROWSER` env vars -> `--timeout`, `--port`, `--browser`
- `cliauth --get <field>` replaces the node one-liner extracting a value from the json
- the page has no dependency on `/public/preprocessed.js`; its modules are plain js next to it (no transpilation)
- vanilla-tabs and `<ace-editor>` of the generator are loaded from cdn (the form for `cliauth` doesn't need them)

## Development, release

In the root of the repository: [README.md](../README.md#development) (the `xx` menu, what is needed).
Github actions and how a release is made: the top of [.github/workflows/ci.yml](../.github/workflows/ci.yml).

```
main.go  args.go  url.go  server.go  terminal.go  output.go  update.go
                                                                the program (package main), *_test.go next to them
web/auth.html                                                   landing page + generator (single file, css embedded)
web/toBitwarden.js  web/lib/generatorState.js  web/lib/snippet.js
                                                                logic of the generator, *.test.js next to them
web/lib/queryparams/core/                                       library keeping the state of the generator in the url,
                                                                copied as it is from https://github.com/stopsopa/queryParams
examples/                                                       baseline scripts
bash/detect_arch.sh                                             arm64 | x64
compile.sh  test.sh                                             build and tests of this directory
```

Needs: go 1.21+. Node 20+ only for the tests of `web/`
(`../package.json` only says `"type": "module"` for them, there is nothing to install).
