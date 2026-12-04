/**
 * Reads the json which MANUAL MODE of auth.html builds (terminal mode of auth.sh with CLIAUTH_JSON=true):
 * all values pasted in the terminal at once instead of field by field.
 * Only the values, EVERY one of them encoded with base64 (of utf-8), always:
 *
 *   {"username":"YWRtaW4=","password":"c2VjcmV0","abc":""}
 *
 * base64: nothing is readable at a glance and nothing in a value (quotes, spaces, new lines) can break the paste.
 *
 * jsonMode(process.env.CLIAUTH_JSON)                      // false | true - only what the terminal asks for
 * parsePasted(text, ["username", "password", "abc"])      // ["admin", "secret", ""] - decoded, in the order of the fields
 *
 * parsePasted throws PastedIncomplete when the text is only the beginning of a json (pasted in many lines: read more),
 * Error for everything else: not a json, a field missing, not a string, not base64.
 *
 * The same logic in the Go version: go/terminal.go (parsePasted), go/url.go (jsonMode).
 * Tests: node --test auth/lib/pastedJson.test.ts
 */

export class PastedIncomplete extends Error {}

/**
 * CLIAUTH_JSON - it only decides what the terminal asks for, the page is the same in both cases:
 *   not defined / empty  ->  false   the fields are asked one by one
 *   "true"               ->  true    asked once, for the json with all values copied from the page
 */
export function jsonMode(value: string | undefined): boolean {
  const trimmed: string = (value || "").trim();

  if (trimmed === "") {
    return false;
  }

  if (trimmed === "true") {
    return true;
  }

  throw new Error(`env var CLIAUTH_JSON=>${trimmed}< should be 'true' or not defined`);
}

export default function parsePasted(text: string, fields: string[]): string[] {
  let data: unknown;

  try {
    data = JSON.parse(text);
  } catch (e) {
    // JSON.parse doesn't say "incomplete": a text which starts as an object and has no closing bracket yet is one
    const trimmed: string = text.trim();

    if (trimmed.startsWith("{") && !balanced(trimmed)) {
      throw new PastedIncomplete((e as Error).message);
    }

    throw new Error(`it is not a valid json: ${(e as Error).message}`);
  }

  if (data === null || typeof data !== "object" || Array.isArray(data)) {
    throw new Error("the pasted json is not an object");
  }

  const object = data as Record<string, unknown>;

  return fields.map((field) => {
    if (!Object.hasOwn(object, field)) {
      throw new Error(`there is no field >${field}< in the pasted json (is it the json of this call?)`);
    }

    const value: unknown = object[field];

    if (typeof value !== "string") {
      throw new Error(`field >${field}< in the pasted json is not a string`);
    }

    // Buffer.from(..., "base64") never fails, it skips what it doesn't understand: check it strictly
    if (!/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(value)) {
      throw new Error(
        `field >${field}< in the pasted json is not encoded with base64 (is it the json copied from the page?)`
      );
    }

    return Buffer.from(value, "base64").toString("utf8");
  });
}

// true: every { and [ opened outside of strings is closed - the text is a whole json value, not its beginning
function balanced(text: string): boolean {
  let depth = 0;

  let inString = false;

  for (let i = 0; i < text.length; i += 1) {
    const char: string = text[i];

    if (inString) {
      if (char === "\\") {
        i += 1;
      } else if (char === '"') {
        inString = false;
      }
    } else if (char === '"') {
      inString = true;
    } else if (char === "{" || char === "[") {
      depth += 1;
    } else if (char === "}" || char === "]") {
      depth -= 1;
    }
  }

  return depth <= 0 && !inString;
}
