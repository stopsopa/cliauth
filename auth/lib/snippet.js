/**
 * =================
 * Transpiled with transpile.ts, see transpile.ignore
 * =================
 */
const FIELD_REG = /^[a-zA-Z0-9_]+$/;
const ENV_REG = /^[a-zA-Z_][a-zA-Z0-9_]*$/;
function collect(state) {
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
const PROOF = "# just to prove the values arrived - never do that in real script";
function snippet(state) {
  const { list } = collect(state);
  const query = state.query || "?p=<project>&s=<script>";
  const head = [
    "export NODE_OPTIONS=",
    "",
    // url alone in its line: easy to copy, nothing to cut off
    ...state.url ? ["# generated with (open to change it):", `# ${state.url}`] : [],
    "# ${_DIR} - directory where auth.sh lives (bash/auth)"
  ];
  const htmlHead = [
    '<script src="https://stopsopa.github.io/alert-webcomponent/alert-box.js"></script>',
    "<!-- the html is rendered above the form in full width of the page - the width is limited here -->",
    '<div style="max-width: 1000px; margin: 0 auto">'
  ];
  if (state.mode === "json") {
    const names = list.map((field) => field.name).join(" ");
    const jsonWidth = Math.max(0, ...list.map((field) => field.name.length)) + 1;
    return [
      ...head,
      `source "\${_DIR}/auth.sh" "${query}" --html --json ${names} <<EEE`,
      ...htmlHead,
      '<alert-box type="tip" data-oneline>Let Bitwarden fill the fields in.</alert-box>',
      "</div>",
      "EEE",
      "",
      `# from here: \${JSON_STDOUT} = {${list.map((field) => `"${field.name}":"..."`).join(",")}}`,
      "",
      "# use the json. Here: each value extracted with node (json goes through stdin, not through arguments,",
      "# to not expose it in the list of processes)",
      // bash variable = name of the field in upper case (env vars from the tab "env vars" are not used in this mode)
      ...list.map(
        (field) => `${field.name.toUpperCase()}="$(node -e 'process.stdout.write(JSON.parse(require("fs").readFileSync(0, "utf8")).${field.name})' <<< "\${JSON_STDOUT}")"`
      ),
      "",
      PROOF,
      "cat <<EEE",
      "",
      "  JSON_STDOUT: >${JSON_STDOUT}<",
      "",
      ...list.map((field) => `  ${`${field.name.toUpperCase()}:`.padEnd(jsonWidth)} >\${${field.name.toUpperCase()}}<`),
      "",
      "EEE",
      ""
    ].join("\n");
  }
  const pairs = list.map((field) => `${field.name} ${field.env}`).join(" ");
  const width = Math.max(0, ...list.map((field) => field.env.length)) + 1;
  return [
    ...head,
    `source "\${_DIR}/auth.sh" "${query}" --html --map ${pairs} <<EEE`,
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
    `# from here exported: ${list.map((field) => `\${${field.env}}`).join(" ")}`,
    "",
    PROOF,
    "cat <<EEE",
    "",
    ...list.map((field) => `  ${`${field.env}:`.padEnd(width)} >\${${field.env}}<`),
    "",
    "EEE",
    ""
  ].join("\n");
}
export {
  collect,
  snippet as default
};
