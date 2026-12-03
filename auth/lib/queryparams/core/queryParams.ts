import { mergeURLSearchParams } from "./toolsURLSearchParams.ts";

/**
 * Framework-free core of the library: typed values stored in the URL query string.
 * No React, no DOM - only URLSearchParams. Everything here is a pure function.
 *
 * const qp = createQueryParams(
 *   {
 *     text:  { default: "",    getParam: "t", encode: (v) => v, decode: (v) => v },
 *     open:  { default: false, getParam: "o", encode: (v) => (v ? "1" : "0"), decode: (v) => v === "1" },
 *   },
 *   (key, i?: number) => `${key}-${i}`, // optional: final url key, here "t-1", "o-1"
 * );
 *
 * qp.decode("?t-1=abc&x=1", 1);                    // { text: "abc", open: false }
 * qp.apply("?t-1=abc&x=1", { open: true }, 1);     // URLSearchParams "t-1=abc&x=1&o-1=1"
 * qp.apply("?t-1=abc&x=1", { text: "" }, 1);       // URLSearchParams "x=1"  (default -> key removed)
 *
 * // returned URLSearchParams have readable toString() - : , / are not percent encoded
 * qp.apply("", { text: "a:b,c/d" }, 1).toString();   // "t-1=a:b,c/d"   (plain URLSearchParams: "t-1=a%3Ab%2Cc%2Fd")
 * qp.remove("?t-1=abc&x=1", 1);                      // URLSearchParams "x=1"  (governed keys removed)
 */

// ─── Types ───────────────────────────────────────────────────────────────────

export type ParamDef<T> = {
  /** value used when the key is not present in the url; its type is the type of the param */
  default: T;
  /** key used in the url; when omitted the name of the param in the config is used */
  getParam?: string;
  encode: (value: T) => string;
  decode: (value: string) => T;
};

export type ParamConfig<C> = { [K in keyof C]: ParamDef<C[K]> };

/** builds the final url key from the base key and a context (usually an index of a repeated component) */
export type KeyFn<Ctx> = (key: string, ctx?: Ctx) => string;

/** null resets the param to its default (removes the key from the url), undefined is ignored */
export type ParamUpdates<C> = { [K in keyof C]?: C[K] | null };

export type SearchInput = string | URLSearchParams;

// ─── extractSearchParams ─────────────────────────────────────────────────────

/**
 * Accepts any url-like input and returns a new URLSearchParams (never the passed instance):
 *   - full url:       "http://example.com/path?foo=bar#hash"
 *   - path:           "/path?foo=bar#hash"
 *   - query only:     "?foo=bar"
 *   - bare pairs:     "foo=bar&baz=qux"
 *   - URLSearchParams
 */
export function extractSearchParams(input: SearchInput): URLSearchParams {
  if (typeof input !== "string") {
    return new ReadableURLSearchParams(input);
  }

  const withoutHash = input.split("#")[0];

  const questionMark = withoutHash.indexOf("?");

  if (questionMark !== -1) {
    return new ReadableURLSearchParams(withoutHash.slice(questionMark + 1));
  }

  // no "?" at all: it is either url/path without query or bare "a=b&c=d" pairs
  if (withoutHash.startsWith("/") || /^[a-z][a-z0-9+.-]*:\/\//i.test(withoutHash)) {
    return new ReadableURLSearchParams();
  }

  return new ReadableURLSearchParams(withoutHash);
}

// ─── stringifySearchParams ───────────────────────────────────────────────────

/**
 * URLSearchParams -> query string (without "?") for the url. Use it instead of .toString()
 * every time the result goes to the address bar / router / link.
 *
 * It fixes how the url LOOKS, not what it contains: URLSearchParams.toString() percent encodes
 * everything except a-z A-Z 0-9 * - . _  - also characters which are perfectly legal in a query
 * string. This function puts three of them back:
 *
 *        %3A -> :      %2C -> ,      %2F -> /
 *
 * WHEN YOU NEED TO CALL IT:
 *   Never for anything the library gave you. Every URLSearchParams returned by the library
 *   (qp.apply(), qp.separate(), qp.remove(), extractSearchParams(), setParam() / setParams() of
 *   createUseQueryParams, updatedURLSearchParams, store.getSearchParams()...) is an instance of
 *   ReadableURLSearchParams (below), whose toString() already does this. So all of these are
 *   readable on their own:   next.toString()    `/list?${next}`    url.search = next
 *   And the library uses it everywhere it writes the url itself (navigate(), stores, hooks).
 *
 *   It is needed only for URLSearchParams YOU created with "new URLSearchParams(...)" - and
 *   even then it is easier to not create one: extractSearchParams(window.location.search)
 *   gives the same thing with readable toString().
 *
 * THE PROBLEM - replicate it in the console of the browser (DevTools):
 *
 *   const params = new URLSearchParams();
 *   params.set("m", "item2,item3");
 *   params.set("p", "https://github.com/a/b");
 *   params.set("f", "abc:ABC");
 *
 *   params.toString();
 *   // "m=item2%2Citem3&p=https%3A%2F%2Fgithub.com%2Fa%2Fb&f=abc%3AABC"
 *
 *   The values are intact, but nobody can read that url. "encode" of a param can't prevent it:
 *   it returned "item2,item3" and the percent encoding happened afterwards, inside toString().
 *
 * THE FIX - the whole body of this function:
 *
 *   params.toString().replace(/%3A/g, ":").replace(/%2C/g, ",").replace(/%2F/g, "/");
 *   // "m=item2,item3&p=https://github.com/a/b&f=abc:ABC"
 *
 * NOTHING IS LOST - read the nice string back:
 *
 *   const back = new URLSearchParams("m=item2,item3&p=https://github.com/a/b&f=abc:ABC");
 *   back.get("m"); // "item2,item3"
 *   back.get("p"); // "https://github.com/a/b"
 *   back.get("f"); // "abc:ABC"
 *
 *   The same values: these three characters are allowed in a query string as they are (RFC 3986),
 *   both spellings mean the same.
 *
 * WHY ONLY THESE THREE, AND WHY IT IS SAFE:
 *
 *   Characters which have a job in a query string stay encoded, restoring them would change the meaning:
 *
 *     const p = new URLSearchParams();
 *     p.set("a", "x&y=z");
 *     p.toString(); // "a=x%26y%3Dz"   <- & and = have to stay encoded
 *
 *   A literal "%3A" typed by the user is not corrupted, because toString() encodes the "%" itself first:
 *
 *     const p = new URLSearchParams();
 *     p.set("a", "%3A");
 *     p.toString(); // "a=%253A"       <- there is no "%3A" in it for the replace to find
 *
 * SEE IT IN THE DEMOS: type https://github.com/a/b,c:d to the text input
 *   with the fix:     ?t=https://github.com/a/b,c:d
 *   without the fix:  ?t=https%3A%2F%2Fgithub.com%2Fa%2Fb%2Cc%3Ad
 */
export function stringifySearchParams(params: URLSearchParams): string {
  return URLSearchParams.prototype.toString.call(params).replace(/%3A/g, ":").replace(/%2C/g, ",").replace(/%2F/g, "/");
}

/**
 * URLSearchParams whose toString() gives the readable query string (see stringifySearchParams() above).
 * Everything else works exactly like in URLSearchParams (it is "instanceof URLSearchParams").
 *
 * This is how the fix is automatic: the library never returns plain URLSearchParams, always this
 * class, so the user of the library doesn't have to know or remember about stringifySearchParams():
 *
 *   const next = qp.apply("", { text: "a:b,c/d" });
 *   next.toString();        // "t=a:b,c/d"          (plain URLSearchParams: "t=a%3Ab%2Cc%2Fd")
 *   `/list?${next}`;        // "/list?t=a:b,c/d"
 *
 * NOTE: a copy made with "new URLSearchParams(readable)" is a plain one again.
 */
export class ReadableURLSearchParams extends URLSearchParams {
  toString(): string {
    return stringifySearchParams(this);
  }
}

// ─── Factory ─────────────────────────────────────────────────────────────────

export type QueryParams<C, Ctx = unknown> = {
  /** final url key of one param, e.g. urlKey("text", 1) -> "t-1" */
  urlKey: (name: keyof C, ctx?: Ctx) => string;
  /** all url keys governed by this config for given ctx */
  urlKeys: (ctx?: Ctx) => string[];
  /** only governed keys, sorted. Foreign keys are dropped from the result. */
  separate: (search: SearchInput, ctx?: Ctx) => URLSearchParams;
  /** opposite of separate: everything EXCEPT the governed keys (e.g. to remove one instance of a component) */
  remove: (search: SearchInput, ctx?: Ctx) => URLSearchParams;
  /** decoded and typed values, defaults filled in */
  decode: (search: SearchInput, ctx?: Ctx) => C;
  /** only the params whose value differs from its default */
  diff: (search: SearchInput, ctx?: Ctx) => Partial<C>;
  /**
   * Returns NEW URLSearchParams with updates applied. Input is not mutated.
   * Value equal to default (or null) removes the key. Foreign keys are kept untouched.
   */
  apply: (search: SearchInput, updates: ParamUpdates<C>, ctx?: Ctx) => URLSearchParams;
};

export default function createQueryParams<C extends Record<string, unknown>, Ctx = unknown>(
  config: ParamConfig<C>,
  keyFn?: KeyFn<Ctx>,
): QueryParams<C, Ctx> {
  const names = Object.keys(config) as (keyof C & string)[];

  function isDefault<K extends keyof C>(name: K, value: C[K]): boolean {
    return JSON.stringify(value) === JSON.stringify(config[name].default);
  }

  function urlKey(name: keyof C, ctx?: Ctx): string {
    const base = config[name].getParam ?? (name as string);
    return keyFn ? keyFn(base, ctx) : base;
  }

  function urlKeys(ctx?: Ctx): string[] {
    return names.map((name) => urlKey(name, ctx));
  }

  function separate(search: SearchInput, ctx?: Ctx): URLSearchParams {
    return new ReadableURLSearchParams(
      mergeURLSearchParams(new URLSearchParams(), urlKeys(ctx), extractSearchParams(search)),
    );
  }

  function remove(search: SearchInput, ctx?: Ctx): URLSearchParams {
    const next = extractSearchParams(search);
    urlKeys(ctx).forEach((key) => next.delete(key));
    return next;
  }

  function decode(search: SearchInput, ctx?: Ctx): C {
    const params = extractSearchParams(search);
    const result = {} as C;
    for (const name of names) {
      const raw = params.get(urlKey(name, ctx));
      result[name] = raw !== null ? config[name].decode(raw) : config[name].default;
    }
    return result;
  }

  function diff(search: SearchInput, ctx?: Ctx): Partial<C> {
    const all = decode(search, ctx);
    const result: Partial<C> = {};
    for (const name of names) {
      if (!isDefault(name, all[name])) {
        result[name] = all[name];
      }
    }
    return result;
  }

  function apply(search: SearchInput, updates: ParamUpdates<C>, ctx?: Ctx): URLSearchParams {
    const next = extractSearchParams(search);
    for (const name of names) {
      const value = updates[name];
      if (value === undefined) {
        continue;
      }
      const key = urlKey(name, ctx);
      if (value === null || isDefault(name, value)) {
        next.delete(key);
      } else {
        next.set(key, config[name].encode(value));
      }
    }
    return next;
  }

  return { urlKey, urlKeys, separate, remove, decode, diff, apply };
}
