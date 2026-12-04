/**
 * Tests of pastedJson.ts - native node.js test runner, no dependencies.
 *
 * Run from the root of the project:
 *   node --test auth/lib/pastedJson.test.ts
 */
import { describe, it } from "node:test";
import assert from "node:assert/strict";

import parsePasted, { jsonMode, PastedIncomplete } from "./pastedJson.ts";

const fields = ["username", "password", "abc"];

// every value is base64: "YWRtaW4=" = admin, "c2VjcmV0" = secret, "xbzDs8WCxIc=" = żółć (utf-8), "eCB5" = "x y"
describe("parsePasted", () => {
  it("all values decoded, in the order of the fields", () => {
    assert.deepEqual(parsePasted('{"username":"YWRtaW4=","password":"c2VjcmV0","abc":"eCB5"}', fields), [
      "admin",
      "secret",
      "x y",
    ]);
  });

  it("order of the keys doesn't matter, unknown keys are ignored, utf-8, empty value", () => {
    assert.deepEqual(parsePasted('{"other":1,"abc":"","password":"c2VjcmV0","username":"xbzDs8WCxIc="}', fields), [
      "żółć",
      "secret",
      "",
    ]);
  });

  it("pretty printed", () => {
    assert.deepEqual(parsePasted('{\n  "username": "YWRtaW4=",\n  "password": "",\n  "abc": "YQ=="\n}', fields), [
      "admin",
      "",
      "a",
    ]);
  });

  it("errors", () => {
    assert.throws(() => parsePasted('{"username":"YQ==","password":"YQ=="}', fields), /there is no field >abc</);

    assert.throws(
      () => parsePasted('{"username":"YQ==","password":1,"abc":"YQ=="}', fields),
      /field >password< .* is not a string/,
    );

    assert.throws(
      () => parsePasted('{"username":"YQ==","password":"!!!","abc":"YQ=="}', fields),
      /field >password< .* is not encoded with base64/,
    );

    // a plain value, not from the page
    assert.throws(
      () => parsePasted('{"username":"admin","password":"YQ==","abc":"YQ=="}', fields),
      /field >username< .* is not encoded with base64/,
    );

    assert.throws(() => parsePasted('["a"]', fields), /is not an object/);

    assert.throws(() => parsePasted("admin", fields), /it is not a valid json/);

    assert.throws(() => parsePasted('{"username":"YQ==","password":}', fields), /it is not a valid json/);
  });

  it("only the beginning of a json: PastedIncomplete, to read more lines", () => {
    assert.throws(() => parsePasted("{", fields), PastedIncomplete);

    assert.throws(() => parsePasted('{\n  "username": "YQ==",', fields), PastedIncomplete);

    // brackets inside of a string don't count
    assert.throws(() => parsePasted('{"username":"}]",', fields), PastedIncomplete);

    // a whole but broken json is not "incomplete"
    assert.throws(
      () => parsePasted('{"username":"YQ==","password":}', fields),
      (e: Error) => !(e instanceof PastedIncomplete),
    );
  });
});

describe("jsonMode", () => {
  it("values", () => {
    assert.equal(jsonMode(undefined), false);

    assert.equal(jsonMode(" "), false);

    assert.equal(jsonMode("true"), true);
  });

  it("anything else is an error", () => {
    for (const value of ["false", "1", "yes", "all", "TRUE"]) {
      assert.throws(() => jsonMode(value), new RegExp(`CLIAUTH_JSON=>${value}<`));
    }
  });
});
