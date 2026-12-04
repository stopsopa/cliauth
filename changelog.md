# changelog

Each release has its own `## vX.Y.Z` section. The release workflow copies the section matching the pushed tag to the top of the GitHub release page (`bash/release_notes.sh`), so add the section before running `tag.sh` (`xx publish`, it warns when the section is missing). To see the page before releasing: `xx "release notes preview" vX.Y.Z`.

## v0.0.2

- **`cliauth --update`**: the binary replaces itself with a release from GitHub. Everything about it: [README, Update](https://github.com/stopsopa/cliauth#update).

  ```sh
  cliauth --update            # to the latest release
  cliauth --update v0.0.2     # to the given one (also an older one)
  cliauth --update --check    # only say whether there is something newer
  ```

  The download is verified against `SHA256SUMS.txt` and really executed before the installed file is touched; after any failure the installed file is what it was. `CLIAUTH_CONFIRM=false` skips the question, `CLIAUTH_RELEASES` replaces the place the releases come from (url or local directory). `v0.0.1` doesn't have it yet: update from it by hand, once.

- **manual mode of the landing page**, for terminal mode (`CLIAUTH_NO_BROWSER=true`): the url printed in the terminal (`...?p=...&s=...#manual.<fields>`) now opens the fields with "Copy" buttons instead of the generator. Nothing is sent from that page, the values are pasted in the terminal. Every url with `p` in the query opens it; the generator links to it.

- **`CLIAUTH_JSON=true`**, for terminal mode: the terminal asks once, for one json with all values, instead of field by field. The manual page always shows that json under the fields, with a "Copy json" button; every value in it is encoded with base64 (not readable at a glance, safe to paste).

- in every mode `cliauth` now prints, before anything else: the url of the page to open by hand, the name of the login item in Bitwarden with the regular expression for its "URI", and the url of the generator prepopulated with the call (in colors, when stderr is a terminal).

- new optional env var `CLIAUTH_PATH`: the directory of `auth.html` on the server. With it `cliauth` can open a page which is not in the root of the server, like the public one of this project on GitHub Pages, https://stopsopa.github.io/cliauth/auth.html:

  ```sh
  export CLIAUTH_SCHEMA="https"
  export CLIAUTH_HOSTNAME="stopsopa.github.io"
  export CLIAUTH_PORT="443"
  export CLIAUTH_PATH="/cliauth"
  ```

- the landing page: a ribbon linking to the repository, and the state of the generator in the url is handled by the new version of https://github.com/stopsopa/queryParams. **The page has more files now** (the whole directory `lib/`): deploy `cliauth-web.tar.gz` again. Urls of the generator from older snippets still work.

## v0.0.1

- first version: Go port of bash/auth (auth.sh + auth.ts) from https://github.com/stopsopa/stopsopa.github.io
- browser mode, terminal mode (`CLIAUTH_NO_BROWSER=true`), output: plain / `--json` / `--map` / `--export --map`
- `cliauth --get <field>`
- `cliauth-web.tar.gz`: landing page with the generator (`go/web/`)
