/**
 * Tests of generatorState.ts - native node.js test runner, no dependencies.
 *
 * Run from the root of the project:
 *   node --test auth/lib/generatorState.test.ts
 */
import { describe, it } from "node:test";
import assert from "node:assert/strict";

import generatorState, { generatorLink } from "./generatorState.ts";

const defaults = {
  project: "",
  script: "",
  mode: "map",
  username: true,
  password: true,
  usernameEnv: "USERNAME",
  passwordEnv: "PASSWORD",
  fields: [],
};

describe("generatorState - decode", () => {
  it("empty query gives defaults", () => {
    assert.deepEqual(generatorState.decode(""), defaults);
  });

  it("everything from the url", () => {
    assert.deepEqual(
      generatorState.decode(
        "?project=https://github.com/a/b&script=x.sh&mode=json&username=false&passwordEnv=MY_PASS&fields=abc:ABC,def:DEF",
      ),
      {
        ...defaults,
        project: "https://github.com/a/b",
        script: "x.sh",
        mode: "json",
        username: false,
        passwordEnv: "MY_PASS",
        fields: [
          { name: "abc", env: "ABC" },
          { name: "def", env: "DEF" },
        ],
      },
    );
  });

  it("full url and percent encoded url (generated before the readable urls) give the same", () => {
    const expected = { ...defaults, project: "https://github.com/a/b", fields: [{ name: "abc", env: "ABC" }] };

    assert.deepEqual(
      generatorState.decode("https://stopsopa.github.io/cliauth/auth.html?project=https://github.com/a/b&fields=abc:ABC#x"),
      expected,
    );

    assert.deepEqual(generatorState.decode("?project=https%3A%2F%2Fgithub.com%2Fa%2Fb&fields=abc%3AABC"), expected);
  });

  it("the url is user input: unknown values fall back, nothing throws", () => {
    assert.deepEqual(generatorState.decode("?mode=xml&username=yes&password=0&fields="), defaults);
  });

  it("fields: row not filled in yet, env with a colon, field without env", () => {
    assert.deepEqual(generatorState.decode("?fields=:,a:B:C,only").fields, [
      { name: "", env: "" },
      { name: "a", env: "B:C" },
      { name: "only", env: "" },
    ]);
  });
});

describe("generatorState - apply", () => {
  it("defaults are not written to the url", () => {
    assert.equal(generatorState.apply("", defaults).toString(), "");
  });

  it(": , / stay readable in the url", () => {
    assert.equal(
      generatorState
        .apply("", { project: "https://github.com/a/b", fields: [{ name: "abc", env: "ABC" }, { name: "def", env: "DEF" }] })
        .toString(),
      "project=https://github.com/a/b&fields=abc:ABC,def:DEF",
    );
  });

  it("value back to its default removes the key, foreign keys survive", () => {
    assert.equal(
      generatorState.apply("?other=1&mode=json&username=false", { mode: "map", username: true, script: "x.sh" }).toString(),
      "other=1&script=x.sh",
    );
  });

  it("whole state written and read back is the same state", () => {
    const state = {
      project: "git@github.com:a/b.git",
      script: "dir/x y.sh",
      mode: "json",
      username: false,
      password: true,
      usernameEnv: "U",
      passwordEnv: "P&=?#",
      fields: [
        { name: "abc", env: "ABC" },
        { name: "", env: "" },
      ],
    } as const;

    assert.deepEqual(generatorState.decode(generatorState.apply("", state as never)), state);
  });
});

describe("generatorLink", () => {
  it("project, script and extra fields from the call", () => {
    assert.equal(
      generatorLink("?p=github.com/a/b&s=x.sh", ["username", "password", "token", "extra_data"]).toString(),
      "project=github.com/a/b&script=x.sh&fields=token:TOKEN,extra_data:EXTRA_DATA",
    );
  });

  it("only what is not requested is passed for the checkboxes", () => {
    assert.equal(generatorLink("?p=a&s=b", ["password"]).toString(), "project=a&script=b&username=false");

    assert.equal(generatorLink("?p=a&s=b", ["username"]).toString(), "project=a&script=b&password=false");
  });

  it("query without p and s, foreign parameters of the call are not copied", () => {
    assert.equal(generatorLink("?test=abc&two=val", ["password"]).toString(), "username=false");

    assert.equal(generatorLink("", ["username", "password"]).toString(), "");
  });
});
