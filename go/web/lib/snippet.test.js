/**
 * Tests of snippet.js - native node.js test runner, no dependencies.
 *
 * Run from the root of the project:
 *   node --test web/lib/snippet.test.js
 */
import { describe, it } from "node:test";
import assert from "node:assert/strict";

import snippet, { collect } from "./snippet.js";

const QUERY = "?p=github.com/stopsopa/stopsopa.github.io&s=scripts/secureenv.sh";

const base = {
  query: QUERY,
  mode: "map",
  username: true,
  password: true,
  usernameEnv: "USERNAME",
  passwordEnv: "PASSWORD",
  fields: [],
};

describe("collect", () => {
  it("defaults: username and password", () => {
    assert.deepEqual(collect(base), {
      list: [
        { name: "username", env: "USERNAME" },
        { name: "password", env: "PASSWORD" },
      ],
      errors: [],
    });
  });

  it("empty env vars fall back to defaults, extra field to its name in upper case", () => {
    const { list, errors } = collect({
      ...base,
      usernameEnv: " ",
      passwordEnv: "MY_PASS",
      fields: [
        { name: " extra_data ", env: "" },
        { name: "other", env: "TARGET" },
      ],
    });

    assert.deepEqual(list, [
      { name: "username", env: "USERNAME" },
      { name: "password", env: "MY_PASS" },
      { name: "extra_data", env: "EXTRA_DATA" },
      { name: "other", env: "TARGET" },
    ]);

    assert.deepEqual(errors, []);
  });

  it("extra field without a name is skipped", () => {
    assert.equal(collect({ ...base, fields: [{ name: "", env: "X" }] }).list.length, 2);
  });

  it("error: neither username nor password", () => {
    const { errors } = collect({ ...base, username: false, password: false, fields: [{ name: "a", env: "" }] });

    assert.match(errors.join("|"), /select at least one of: username, password/);
  });

  it("error: invalid and reserved names of the fields", () => {
    assert.match(collect({ ...base, fields: [{ name: "a-b", env: "X" }] }).errors.join("|"), /invalid name of the field >a-b</);

    assert.match(collect({ ...base, fields: [{ name: "state", env: "X" }] }).errors.join("|"), /invalid name of the field >state</);
  });

  it("error: duplicated names of the fields", () => {
    assert.match(collect({ ...base, fields: [{ name: "password", env: "X" }] }).errors.join("|"), /fields have to be unique/);
  });

  it("env vars are validated only in mode map", () => {
    const state = { ...base, passwordEnv: "1BAD", fields: [{ name: "a", env: "USERNAME" }] };

    const errors = collect(state).errors.join("|");

    assert.match(errors, /invalid name of env var >1BAD</);

    assert.match(errors, /env vars have to be unique/);

    assert.deepEqual(collect({ ...state, mode: "json" }).errors, []);
  });
});

describe("snippet", () => {
  it("mode map", () => {
    const text = snippet({ ...base, usernameEnv: "MY_USER", fields: [{ name: "extra_data", env: "" }] });

    // the call: stdout captured, heredoc attached to the group, failure stops the script
    assert.ok(
      text.includes(
        `\nset -e\n\n{ CLIAUTH_EXPORTS="$(cliauth "${QUERY}" --html --export --map username MY_USER password PASSWORD extra_data EXTRA_DATA)"; } <<EEE || exit 1\n`
      )
    );

    assert.ok(text.includes("    <li>MY_USER</li>\n    <li>PASSWORD</li>\n    <li>EXTRA_DATA</li>\n"));

    assert.ok(text.includes('\nEEE\n\n# cliauth printed: export ENV=\'value\' lines (values in single quotes, safe to eval)\neval "${CLIAUTH_EXPORTS}"\n'));

    assert.ok(text.includes("# from here exported: ${MY_USER} ${PASSWORD} ${EXTRA_DATA}"));

    // block printing the values, labels padded to the longest one
    assert.ok(
      text.includes(
        "cat <<EEE\n\n  MY_USER:    >${MY_USER}<\n  PASSWORD:   >${PASSWORD}<\n  EXTRA_DATA: >${EXTRA_DATA}<\n\nEEE\n"
      )
    );
  });

  it("mode json: list of the fields, env vars ignored", () => {
    const text = snippet({ ...base, mode: "json", username: false, fields: [{ name: "extra_data", env: "IGNORED" }] });

    assert.ok(text.includes(`\nset -e\n\n{ JSON_STDOUT="$(cliauth "${QUERY}" --html --json password extra_data)"; } <<EEE || exit 1\n`));

    assert.ok(text.includes('# from here: ${JSON_STDOUT} = {"password":"...","extra_data":"..."}'));

    // one line per field extracting its value from the json
    assert.ok(
      text.includes(
        'PASSWORD="$(cliauth --get password <<< "${JSON_STDOUT}")"\nEXTRA_DATA="$(cliauth --get extra_data <<< "${JSON_STDOUT}")"\n'
      )
    );

    // block printing the json and each extracted value, labels padded to the longest one
    assert.ok(
      text.includes(
        "cat <<EEE\n\n  JSON_STDOUT: >${JSON_STDOUT}<\n\n  PASSWORD:   >${PASSWORD}<\n  EXTRA_DATA: >${EXTRA_DATA}<\n\nEEE\n"
      )
    );

    assert.ok(!text.includes("IGNORED"));
  });

  it("url of the generator is added as a comment, only when given", () => {
    const url = "https://stopsopa.github.io/auth.html?project=github.com/a/b&fields=abc:ABC";

    assert.ok(snippet({ ...base, url }).includes(`\nset -e\n\n# generated with (open to change it):\n# ${url}\n{ CLIAUTH_EXPORTS=`));

    assert.ok(!snippet(base).includes("generated with"));
  });

  it("set -e with its explanation is at the top of both snippets, above everything executed", () => {
    for (const mode of ["map", "json"]) {
      for (const url of [undefined, "https://example.com/auth.html"]) {
        const lines = snippet({ ...base, mode, url }).split("\n");

        // the comment, set -e, empty line - nothing else before
        assert.match(lines[0], /^# set -e: stop this script on the first command which fails/);

        assert.equal(lines[3], "set -e");

        assert.equal(lines[4], "");

        assert.ok(lines.slice(0, 3).every((line) => line.startsWith("#")));
      }
    }

    assert.equal(snippet({ ...base, mode: "map" }).split("\n")[2], "# is never passed to eval below.");

    assert.equal(
      snippet({ ...base, mode: "json" }).split("\n")[2],
      "# is never taken for the json and no value is extracted from it."
    );
  });

  it("query not defined yet: placeholder", () => {
    assert.ok(snippet({ ...base, query: "" }).includes('"?p=<project>&s=<script>"'));
  });

  it("no source and no auth.sh: cliauth is a binary from PATH", () => {
    for (const mode of ["map", "json"]) {
      const text = snippet({ ...base, mode });

      assert.ok(!text.includes("auth.sh"));

      assert.ok(!text.includes("source "));
    }
  });
});
