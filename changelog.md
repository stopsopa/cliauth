# changelog

Each release has its own `## vX.Y.Z` section. The release workflow copies the section matching the pushed tag to the top of the GitHub release page (`bash/release_notes.sh`), so add the section before running `tag.sh` (`xx publish`, it warns when the section is missing). To see the page before releasing: `xx "release notes preview" vX.Y.Z`.

## v0.0.1

- first version: Go port of bash/auth (auth.sh + auth.ts) from https://github.com/stopsopa/stopsopa.github.io
- browser mode, terminal mode (`CLIAUTH_NO_BROWSER=true`), output: plain / `--json` / `--map` / `--export --map`
- `cliauth --get <field>`
- `cliauth-web.tar.gz`: landing page with the generator (`go/web/`)
