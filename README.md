# cliauth

Delivers secrets kept in a password manager (Bitwarden) to a shell script, using the browser extension
of the password manager as the transport. No cli of the password manager, no backend.

1. a script calls `cliauth`
2. the browser opens on a fixed url of a static landing page (`auth.html`, deployed anywhere)
3. Bitwarden matches a login item by that url and fills the generated form in
4. the user submits, the values come back to the script on stdout: as they are, as json or as env vars

A release is two things: **one binary** without dependencies (Go) and **one archive of static files**
(the landing page). The binary is pointed to the place where the page is deployed with env vars.

| directory        | what                                                                                             |
| ---------------- | ------------------------------------------------------------------------------------------------ |
| [go/](go/)       | the tool: the binary and `go/web/` (the landing page). Full reference: [go/README.md](go/README.md) |
| [auth/](auth/)   | the original implementation (bash + node) the binary is a port of. Specification: [auth/SPEC.md](auth/SPEC.md) |
| [bash/](bash/)   | scripts of this repository                                                                       |

## Install

### 1. Download and verify

Go to [GitHub Releases](https://github.com/stopsopa/cliauth/releases), open the release you want
(the latest one normally) and run the block of your platform (`cliauth-darwin-arm64`,
`cliauth-darwin-x64`, `cliauth-linux-x64`, `cliauth-linux-arm64`). It creates a new temporary
directory, `cd`s into it, downloads the binary there as `cliauth` and verifies its checksum.

The verification has to end with `cliauth: OK`. Then come back here, **in the same terminal**
(you are in the directory with the downloaded file).

Or build it instead (needs go): `/bin/bash go/compile.sh` gives `go/bin/<arch>/cliauth`.

### 2. Install the binary

In the directory with the downloaded file:

```sh
mkdir -p ~/.cliauth
mv cliauth ~/.cliauth/
chmod 755 ~/.cliauth/cliauth

# check that it runs: the help page
~/.cliauth/cliauth --help
```

Scripts call it by its name, so it has to be in `PATH`. Run **one** of the two blocks: the first is
for zsh (`~/.zshrc`), the second for bash (`~/.bashrc`). It is safe to run it again: when the lines
are already there (the comment `# cliauth - https://github.com/stopsopa/cliauth` is what is looked
for), nothing is added:

```sh
if grep -qF '# cliauth - https://github.com/stopsopa/cliauth' ~/.zshrc 2> /dev/null; then
  echo "already in ~/.zshrc, nothing added"
else
  cat <<'EEE' >> ~/.zshrc

# cliauth - https://github.com/stopsopa/cliauth
export PATH="${HOME}/.cliauth:${PATH}"
EEE
  echo "added to ~/.zshrc"
fi
```

```sh
if grep -qF '# cliauth - https://github.com/stopsopa/cliauth' ~/.bashrc 2> /dev/null; then
  echo "already in ~/.bashrc, nothing added"
else
  cat <<'EEE' >> ~/.bashrc

# cliauth - https://github.com/stopsopa/cliauth
export PATH="${HOME}/.cliauth:${PATH}"
EEE
  echo "added to ~/.bashrc"
fi
```

Open a new terminal, then `cliauth --version`.

### 3. Deploy the page

The binary opens `<server>/auth.html` in the browser, so the page has to be served from somewhere:
any static hosting (GitHub Pages, a bucket, nginx), no backend. It is done once per server, not per
machine: skip this step when the page is already deployed and you only install the binary on
another machine.

On the page of the release run the block "The landing page: `cliauth-web.tar.gz`". It downloads the
archive to a new temporary directory and verifies its checksum (`cliauth-web.tar.gz: OK`). Then, in
the same terminal, unpack it to the directory your hosting serves as its root:

```sh
tar -xzf cliauth-web.tar.gz -C /path/to/the/root/of/your/static/site
```

These files, they have to stay together and `auth.html` has to be available as `<server>/auth.html`
(or `<server>/<CLIAUTH_PATH>/auth.html`):

```
auth.html
toBitwarden.js
lib/generatorState.js
lib/snippet.js
lib/queryparams/core/queryParams.js
lib/queryparams/core/locationStore.js
lib/queryparams/core/toolsURLSearchParams.js
```

Two places need no deployment at all: the public page of this project,
https://stopsopa.github.io/cliauth/auth.html (GitHub Pages, published with every release), and a local
one: `python3 -m http.server 4339 --bind 127.0.0.1 --directory <that directory>`
(in this repository: `xx "serve web"`). Both are in the next step.

### 4. Point cliauth to the page

The whole configuration of the tool, e.g. in `~/.zshrc` or `~/.bashrc`. **One** of the two blocks:

```sh
# public page: https://stopsopa.github.io/cliauth/auth.html
export CLIAUTH_SCHEMA="https"                 # required: http or https
export CLIAUTH_HOSTNAME="stopsopa.github.io"  # required
export CLIAUTH_PORT="443"                     # optional, skipped in the url when default for the schema
export CLIAUTH_PATH="/cliauth"                # optional, directory of auth.html on the server
```

```sh
# local page: http://localhost:4339/auth.html  (xx "serve web")
export CLIAUTH_SCHEMA="http"
export CLIAUTH_HOSTNAME="localhost"
export CLIAUTH_PORT="4339"
export CLIAUTH_PATH=""
```

The url is built as `<schema>://<hostname>[:<port>][<path>]/auth.html`. `CLIAUTH_PATH` is empty when
`auth.html` is in the root of the server.

Open that address in the browser: opened directly (not by `cliauth`) the page is the **generator**
of the regular expression for Bitwarden and of a ready to paste snippet for your script.

One more env var, for a pure terminal environment (ssh, no browser): with `CLIAUTH_NO_BROWSER=true`
nothing is opened, `cliauth` prints the name of the login item in Bitwarden and a url to open by hand
in any browser (the page then only shows the fields, filled in by Bitwarden, with "Copy" buttons), and
asks for the values in the terminal, one by one. The output is the same.
With `CLIAUTH_JSON=true` on top of it the terminal asks once, for one json with all values which that page
shows under the fields: [go/README.md](go/README.md#all-values-at-once-cliauth_jsontrue).

### Update

```sh
cliauth --update            # to the latest release
cliauth --update v0.1.0     # to the given one (also an older one)
cliauth --update --check    # only say whether there is something newer
```

All or nothing: the checksum of the download is verified against `SHA256SUMS.txt` of the release,
the new binary is started and asked for its version before the installed one is replaced, and once
more after (when that fails the previous binary is put back). It asks before replacing the file;
`CLIAUTH_CONFIRM=false` skips the question. A local build (`cliauth --version` prints `dev`) refuses
to update. The checksum comes from the same release as the binary: it protects against a broken
download, not against somebody who controls the release.

Only the binary is updated. The landing page is deployed separately: repeat step 3 when the release
says the page has changed (not needed when you use the public page, it is published with every release).

`v0.0.1` has no `--update`: from that one update by hand, repeating steps 1 and 2.

## Docker

To have `cliauth` in an image: download the binary of one particular release in a throwaway stage, verify its
checksum there, and copy only the verified file to your image. The binary is static (no libc, no dependencies),
so it works in any linux image: debian, alpine, distroless.

```dockerfile
# ---- stage: download cliauth and verify its checksum ---------------------------------------------
# alpine has everything needed (wget with https, sha256sum), nothing is installed. It is not your base image:
# nothing of this stage ends up in the final image except the one file copied below.
FROM alpine:3.20 AS cliauth

# The release, and the checksums of its linux binaries: from "SHA-256 Checksums" at the bottom of the page
# of that release, https://github.com/stopsopa/cliauth/releases - always change the three together.
ARG CLIAUTH_VERSION="v0.2.0"
ARG CLIAUTH_SHA256_AMD64="3f7191aa47c95eaf9090d88a2395317ca89beb4ea8521049e7e2fbac0a23103c"
ARG CLIAUTH_SHA256_ARM64="1a5d5d2461655f5224af3dc7c8e0aa2c855da08ac4449eca1775afab5dd71e8a"

# defined by docker for the platform the image is built for: amd64 | arm64
ARG TARGETARCH

RUN set -e; \
    case "${TARGETARCH}" in \
      amd64) FILE="cliauth-linux-x64";   SHA256="${CLIAUTH_SHA256_AMD64}" ;; \
      arm64) FILE="cliauth-linux-arm64"; SHA256="${CLIAUTH_SHA256_ARM64}" ;; \
      *) echo "cliauth: there is no released binary for TARGETARCH=>${TARGETARCH}<"; exit 1 ;; \
    esac; \
    wget -O /cliauth "https://github.com/stopsopa/cliauth/releases/download/${CLIAUTH_VERSION}/${FILE}"; \
    # the build stops here when the file is not exactly the released one \
    echo "${SHA256}  /cliauth" | sha256sum -c -; \
    chmod 755 /cliauth; \
    # and it has to be the version asked for \
    test "$(/cliauth --version)" = "${CLIAUTH_VERSION}"

# ---- your image ------------------------------------------------------------------------------------
FROM debian:12.8-slim

# one layer, one file
COPY --from=cliauth /cliauth /usr/local/bin/cliauth

# where auth.html is (step 4 above)
ENV CLIAUTH_SCHEMA="https" \
    CLIAUTH_HOSTNAME="stopsopa.github.io" \
    CLIAUTH_PORT="443" \
    CLIAUTH_PATH="/cliauth"

# there is no browser in a container and the browser of the host can't reach a listener inside of it:
# terminal mode, the values are pasted in the terminal (all at once as one json)
ENV CLIAUTH_NO_BROWSER="true" \
    CLIAUTH_JSON="true"
```

- **The checksum is pinned in the Dockerfile**, not downloaded next to the binary: a `SHA256SUMS.txt` fetched
  from the same place as the file would prove nothing. To upgrade change `CLIAUTH_VERSION` and both
  `CLIAUTH_SHA256_*` together (don't use `cliauth --update` in an image: the next build would bring the old one back).
- `docker build --platform linux/amd64,linux/arm64 ...` builds both, each with its own binary and checksum.
- **Terminal mode needs a terminal**: `docker run -it ...` (`docker compose run`, or `stdin_open: true` + `tty: true`).
  `cliauth` prints the url to open in the browser of any machine and waits for the paste.
  Without `-it` it fails with a message instead of hanging.
- `CLIAUTH_JSON` needs a release which has it (`cliauth --help` lists it). `v0.2.0` from the example doesn't yet:
  there the variable is ignored and the values are asked one by one.

## Usage

```sh
# one value: the field "password"
PASSWORD="$(cliauth "?p=github.com/me/project&s=deploy.sh")" || exit 1

# env vars
CLIAUTH_EXPORTS="$(cliauth "?p=github.com/me/project&s=deploy.sh" --export --map username MY_USER password MY_PASS)" || exit 1
eval "${CLIAUTH_EXPORTS}"

# json
JSON_STDOUT="$(cliauth "?p=github.com/me/project&s=deploy.sh" --json username password)" || exit 1
USERNAME="$(cliauth --get username <<< "${JSON_STDOUT}")"
```

Everything else (all arguments, html above the form, the generator, terminal mode, how it works):
[go/README.md](go/README.md). Working demos: [go/examples/env_vars.sh](go/examples/env_vars.sh),
[go/examples/json.sh](go/examples/json.sh).

## Development

`xx` (https://github.com/stopsopa/xx) menu: [xx.ts](xx.ts). The same without it:

| xx                                  | script                                                 | what                                                              |
| ----------------------------------- | ------------------------------------------------------ | ----------------------------------------------------------------- |
| `xx compile [version]`              | `/bin/bash go/compile.sh [version]`                    | `go/bin/<arch>/cliauth`                                           |
| `xx test`                           | `/bin/bash test.sh`                                    | everything below                                                  |
| `xx "test go"`                      | `/bin/bash test.sh go`                                 | go vet + go test                                                  |
| `xx "test web"`                     | `/bin/bash test.sh web`                                | node --test of `go/web/`                                          |
| `xx "test auth"`                    | `/bin/bash test.sh auth`                               | bash -n of all scripts + node --test of `auth/`                   |
| `xx "serve web"`                    | `python3 -m http.server ...`                           | `go/web/` on http://localhost:4339                                |
| `xx "example json"`                 | `/bin/bash go/examples/json.sh`                        | compile + demo of the binary                                      |
| `xx "example env_vars"`             | `/bin/bash go/examples/env_vars.sh`                    | compile + demo of the binary                                      |
| `xx "auth json"`                    | `/bin/bash auth/json.sh`                               | demo of the original implementation                               |
| `xx "auth env_vars"`                | `/bin/bash auth/env_vars.sh`                           | demo of the original implementation                               |
| `xx "update test"`                  | `go test -run 'TestUpdate' ...`                        | only the tests of `cliauth --update` (fake releases in a local directory) |
| `xx dist [version]`                 | `/bin/bash bash/dist.sh [version]`                     | all files of a release in `dist/`                                 |
| `xx "release notes preview" [tag]`  | `/bin/bash bash/release_notes.sh ...`                  | the body of the release page, without releasing                   |
| `xx publish`                        | `/bin/bash tag.sh [patch\|minor\|major]`               | next version tag created and pushed: the release                  |

Needs: go 1.21+ and node 22.18+ (only for the tests: `go/web/*.test.js`, and `auth/*.test.ts` which
node runs directly). Nothing to install with npm, `package.json` only says `"type": "module"`.

The demos of `auth/` need the landing page of the original implementation (`auth.html` of
https://github.com/stopsopa/stopsopa.github.io, it loads `/public/preprocessed.js`) and
`CLIAUTH_SCHEMA`, `CLIAUTH_HOSTNAME`, `CLIAUTH_PORT`, `CLIAUTH_PATH`: exported, or in the optional `.env`
in the root of this repository (not committed).

What needs a real browser, Bitwarden and a real terminal: [MANUAL_TESTING.md](MANUAL_TESTING.md). The two demo
scripts of `auth/` run against both implementations: `CLIAUTH_BINARY="go/bin/<arch>/cliauth" /bin/bash auth/json.sh`
makes the Go binary do the work instead of `auth.ts`.

### Github actions

One workflow: [.github/workflows/ci.yml](.github/workflows/ci.yml).

| when                             | what                                                                                |
| -------------------------------- | ----------------------------------------------------------------------------------- |
| every push, every pull request   | `test` (`/bin/bash test.sh`) -> `build` (`/bin/bash bash/dist.sh`, version `dev`)    |
| push of a semver tag (`v1.2.3`)  | the same with the tag as the version, and then `release`: the GitHub release        |

| push of a semver tag (`v1.2.3`)  | ... and `pages-build` -> `pages-deploy`: the landing page on GitHub Pages            |

Nothing is published when the tests fail. A tag which is not `vX.Y.Z` starts nothing.

GitHub Pages gets exactly the content of `cliauth-web.tar.gz` of the same run:
https://stopsopa.github.io/cliauth/auth.html. One time setup in the repository (both are needed):

1. Settings -> Pages -> Build and deployment -> Source: "GitHub Actions"
2. Settings -> Environments -> `github-pages` -> Deployment branches and tags -> add a rule: ref type
   "Tag", name pattern `v*` (by default only the default branch is allowed to deploy)

To put the page of the current `main` there without a release: Actions -> the workflow -> Run workflow.

### Release

1. add the section `## <new tag>` to [changelog.md](changelog.md): it becomes the top of the release page
2. commit and push
3. `xx publish` (`/bin/bash tag.sh [patch|minor|major]`): it shows the new tag, waits for Enter, creates the tag and pushes it

The pushed tag starts the workflow: tests, binaries of four platforms + `cliauth-web.tar.gz` +
`SHA256SUMS.txt`, the GitHub release with the download and checksum commands ready to copy
(`bash/release_notes.sh`, preview: `xx "release notes preview" v0.1.0`).
The same run deploys the landing page to GitHub Pages.
