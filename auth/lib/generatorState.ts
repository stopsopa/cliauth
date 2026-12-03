/**
 * State of the generator (auth.html opened directly) kept in the query string of the page:
 * the url can be bookmarked / shared and it restores the generator exactly as it was.
 * Generated snippets carry that url in a comment, to come back and change them later.
 *
 * This file is only the MAPPING: what is stored in the url, under which key and how it is written.
 * Reading / writing / comparing with defaults is done by the library next to this file:
 *   ./queryparams/core/   copied as it is from https://github.com/stopsopa/queryParams - never edit it here
 *
 * Used by auth.html in both of its modes:
 *   generator:  const store = createLocationStore(generatorState);
 *               const state = store.getParams();     // url -> values, defaults filled in
 *               store.setParams(state);              // values -> url (value equal to its default: no key in the url)
 *   form:       generatorLink("?p=...&s=...", ["username", "token"])   // link "generator" at the bottom
 *
 * Decisions:
 *   - Long keys in the url (project, script, fields...) and "true" / "false" for booleans, against the
 *     recommendation of the library (one or two characters): urls of the generator are already pasted
 *     in comments of existing scripts and have to keep working.
 *     Short "p" and "s" are also taken on this page: they are the query of a call of auth.sh, and the
 *     regular expression in Bitwarden matches them - the generator must not look like such a call.
 *   - The url is user input: decode never throws and accepts only what makes sense.
 *
 * Tests: node --test auth/lib/generatorState.test.ts
 */
import createQueryParams from "./queryparams/core/queryParams.ts";

import type { ParamUpdates } from "./queryparams/core/queryParams.ts";

export type Field = {
  // name of the field = id and name of the input on the page
  name: string;
  // name of the env var (tab "env vars")
  env: string;
};

export type Mode = "map" | "json";

export type GeneratorState = {
  // url of the project, as typed
  project: string;
  // path of the script, as typed
  script: string;
  // active tab: "map" (env vars, --map) or "json" (--json)
  mode: Mode;
  // checkboxes
  username: boolean;
  password: boolean;
  usernameEnv: string;
  passwordEnv: string;
  // extra fields
  fields: Field[];
};

const text = (value: string) => ({
  default: value,
  encode: (v: string) => v,
  decode: (v: string) => v,
});

// only the exact "true" / "false" are accepted, anything else is the default
const bool = (value: boolean) => ({
  default: value,
  encode: (v: boolean) => (v ? "true" : "false"),
  decode: (v: string) => (v === "true" ? true : v === "false" ? false : value),
});

const generatorState = createQueryParams<GeneratorState>({
  project: text(""),
  script: text(""),
  mode: {
    default: "map",
    encode: (v: Mode) => v,
    decode: (v: string): Mode => (v === "json" ? "json" : "map"),
  },
  username: bool(true),
  password: bool(true),
  usernameEnv: text("USERNAME"),
  passwordEnv: text("PASSWORD"),
  /**
   * In the url as: name:ENV,name:ENV
   *   [{ name: "abc", env: "ABC" }, { name: "def", env: "DEF" }]  <->  ?fields=abc:ABC,def:DEF
   * ":" and "," stay readable in the url, the library takes care of it.
   * Row not filled in yet (empty name and env) is just ":"
   */
  fields: {
    default: [],
    encode: (v: Field[]) => v.map((field) => `${field.name}:${field.env}`).join(","),
    decode: (v: string): Field[] =>
      v === ""
        ? []
        : v.split(",").map((pair) => {
            const [name, ...env] = pair.split(":");

            return { name, env: env.join(":") };
          }),
  },
});

export default generatorState;

/**
 * Query string of the generator prepopulated with what the form (the page opened by auth.sh) knows:
 *   search:  query of the page, "?p=<project>&s=<script>"   ->  project, script
 *   names:   fields of the form                             ->  username / password checkboxes + extra fields
 * Names of env vars and the mode are not known to the form: the generator shows defaults
 * (env var = name of the field in upper case, tab "env vars").
 *
 *   generatorLink("?p=github.com/a/b&s=x.sh", ["username", "token"]).toString()
 *   // project=github.com/a/b&script=x.sh&password=false&fields=token:TOKEN
 */
export function generatorLink(search: string, names: string[]): URLSearchParams {
  const call = new URLSearchParams(search);

  const updates: ParamUpdates<GeneratorState> = {
    project: call.get("p") ?? "",
    script: call.get("s") ?? "",
    username: names.includes("username"),
    password: names.includes("password"),
    fields: names
      .filter((name) => name !== "username" && name !== "password")
      .map((name) => ({ name, env: name.toUpperCase() })),
  };

  // values equal to their defaults (both checkboxes checked, no extra fields...) get no key in the url
  return generatorState.apply("", updates);
}
