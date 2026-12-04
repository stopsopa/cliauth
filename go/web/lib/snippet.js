/**
 * Generates ready to paste bash snippet calling cliauth, from what the user defined
 * in the generator (direct mode of ../auth.html):
 *
 *   mode "map"  - cliauth --export --map <field> <ENV> ...  + eval   baseline: examples/env_vars.sh
 *   mode "json" - cliauth --json <field> ...                         baseline: examples/json.sh
 *
 * Shape of the call (the same in both modes):
 *
 *   { VARIABLE="$(cliauth "<query>" --html ...)"; } <<EEE || exit 1
 *   ...html shown above the form...
 *   EEE
 *
 *   - cliauth is a binary: it can't export anything to the calling shell itself, so its stdout is captured
 *     ("export ENV='value'" lines are evaluated in the next line, json is just kept in the variable)
 *   - the heredoc is attached to the group { ...; }, not written inside of $(...): cliauth inherits it
 *     as stdin, and old bash (3.2 on macOS) can't parse heredoc with quotes inside of $(...)
 *   - || exit 1: cliauth failed (timeout, tab closed, Ctrl+C) - its message is already on stderr
 *
 * Fields: "username" and "password" are switches (Bitwarden fills only these two from the login item itself,
 * so at least one is required), then any number of extra fields (custom fields of the login item in Bitwarden).
 * Name of env var not given: USERNAME / PASSWORD, for extra field its name in upper case.
 *
 * Plain javascript (ES module) on purpose: loaded by ../auth.html as it is, no build step.
 * Tests: node --test web/lib/snippet.test.js
 *
 * Example:
 *   snippet({
 *     query: "?p=github.com/stopsopa/stopsopa.github.io&s=scripts/secureenv.sh",
 *     mode: "map",
 *     username: false,
 *     password: true,
 *     usernameEnv: "",
 *     passwordEnv: "MY_PASS",
 *     fields: [{ name: "extra_data", env: "" }],
 *     url: "https://stopsopa.github.io/auth.html?project=...",     // optional
 *   })
 *
 *   collect(state)   // { list: [{ name: "password", env: "MY_PASS" }, { name: "extra_data", env: "EXTRA_DATA" }], errors: [] }
 */

/**
 * @typedef {{ name: string, env: string }} Field
 *   name - name of the field = id and name attributes of the input rendered by auth.html
 *   env  - name of env var the value is exported to (mode "map" only)
 *
 * @typedef {object} State
 * @property {string} query        first argument of cliauth (see ../toBitwarden.js), "" = not defined yet
 * @property {"map" | "json"} mode
 * @property {boolean} username
 * @property {boolean} password
 * @property {string} usernameEnv
 * @property {string} passwordEnv
 * @property {Field[]} fields      extra fields
 * @property {string} [url]        url of the generator with its whole state, added to the snippet as a comment
 */

// the same rules as in args.go
const FIELD_REG = /^[a-zA-Z0-9_]+$/;

const ENV_REG = /^[a-zA-Z_][a-zA-Z0-9_]*$/;

// comment above the block which prints the delivered values at the end of the snippet
const PROOF = "# just to prove the values arrived - never do that in real script";

/**
 * Final list of the fields (defaults of env vars applied, extra fields without a name skipped)
 * and list of problems with it (empty = valid).
 *
 * @param {State} state
 * @returns {{ list: Field[], errors: string[] }}
 */
export function collect(state) {
  const list = [];

  const errors = [];

  if (state.username) {
    list.push({ name: "username", env: state.usernameEnv.trim() || "USERNAME" });
  }

  if (state.password) {
    list.push({ name: "password", env: state.passwordEnv.trim() || "PASSWORD" });
  }

  if (list.length === 0) {
    errors.push("select at least one of: username, password");
  }

  for (const field of state.fields) {
    const name = field.name.trim();

    if (name !== "") {
      list.push({ name, env: field.env.trim() || name.toUpperCase() });
    }
  }

  for (const { name, env } of list) {
    if (!FIELD_REG.test(name) || name === "state") {
      errors.push(`invalid name of the field >${name}<, allowed characters: a-z A-Z 0-9 _ ("state" is reserved)`);
    }

    if (state.mode === "map" && !ENV_REG.test(env)) {
      errors.push(`invalid name of env var >${env}<`);
    }
  }

  const names = list.map((field) => field.name);

  if (new Set(names).size !== names.length) {
    errors.push(`names of the fields have to be unique: ${names.join(", ")}`);
  }

  const envs = list.map((field) => field.env);

  if (state.mode === "map" && new Set(envs).size !== envs.length) {
    errors.push(`names of env vars have to be unique: ${envs.join(", ")}`);
  }

  return { list, errors };
}

/**
 * @param {State} state
 * @returns {string}
 */
export default function snippet(state) {
  const { list } = collect(state);

  const query = state.query || "?p=<project>&s=<script>";

  // what would happen with the output of a failed cliauth, said in the words of each mode
  const danger =
    state.mode === "json"
      ? "# is never taken for the json and no value is extracted from it."
      : "# is never passed to eval below.";

  const head = [
    // at the very top: the script stops on the first failed command, not only where "|| exit 1" is written
    "# set -e: stop this script on the first command which fails. Here it is a safety net for cliauth:",
    "# when it fails (timeout, the tab closed, Ctrl+C, wrong arguments) what it printed (nothing, or not everything)",
    danger,
    "set -e",
    "",
    // url alone in its line: easy to copy, nothing to cut off
    ...(state.url ? ["# generated with (open to change it):", `# ${state.url}`] : []),
  ];

  const htmlHead = [
    '<script src="https://stopsopa.github.io/alert-webcomponent/alert-box.js"></script>',
    "<!-- the html is rendered above the form in full width of the page - the width is limited here -->",
    '<div style="max-width: 1000px; margin: 0 auto">',
  ];

  if (state.mode === "json") {
    const names = list.map((field) => field.name).join(" ");

    // labels padded to the longest one, to have the values in one column
    const width = Math.max(0, ...list.map((field) => field.name.length)) + 1;

    return [
      ...head,
      `{ JSON_STDOUT="$(cliauth "${query}" --html --json ${names})"; } <<EEE || exit 1`,
      ...htmlHead,
      '<alert-box type="tip" data-oneline>Let Bitwarden fill the fields in.</alert-box>',
      "</div>",
      "EEE",
      "",
      `# from here: \${JSON_STDOUT} = {${list.map((field) => `"${field.name}":"..."`).join(",")}}`,
      "",
      "# use the json. Here: each value extracted with cliauth --get (json goes through stdin, not through arguments,",
      "# to not expose it in the list of processes)",
      // bash variable = name of the field in upper case (env vars from the tab "env vars" are not used in this mode)
      ...list.map(
        (field) => `${field.name.toUpperCase()}="$(cliauth --get ${field.name} <<< "\${JSON_STDOUT}")"`
      ),
      "",
      PROOF,
      "cat <<EEE",
      "",
      "  JSON_STDOUT: >${JSON_STDOUT}<",
      "",
      ...list.map(
        (field) => `  ${`${field.name.toUpperCase()}:`.padEnd(width)} >\${${field.name.toUpperCase()}}<`
      ),
      "",
      "EEE",
      "",
    ].join("\n");
  }

  const pairs = list.map((field) => `${field.name} ${field.env}`).join(" ");

  // labels padded to the longest one, to have the values in one column
  const width = Math.max(0, ...list.map((field) => field.env.length)) + 1;

  return [
    ...head,
    `{ CLIAUTH_EXPORTS="$(cliauth "${query}" --html --export --map ${pairs})"; } <<EEE || exit 1`,
    ...htmlHead,
    '<alert-box type="important" alert="Environment variables">',
    "  The values will be exported in the calling shell as",
    "  <ul>",
    ...list.map((field) => `    <li>${field.env}</li>`),
    "  </ul>",
    "</alert-box>",
    "</div>",
    "EEE",
    "",
    "# cliauth printed: export ENV='value' lines (values in single quotes, safe to eval)",
    'eval "${CLIAUTH_EXPORTS}"',
    "",
    `# from here exported: ${list.map((field) => `\${${field.env}}`).join(" ")}`,
    "",
    PROOF,
    "cat <<EEE",
    "",
    ...list.map((field) => `  ${`${field.env}:`.padEnd(width)} >\${${field.env}}<`),
    "",
    "EEE",
    "",
  ].join("\n");
}
