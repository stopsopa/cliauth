/**
 * Builds two strings which bind a call of cliauth to one login item in Bitwarden:
 *
 *   query - first argument of cliauth, identifies who is asking for the credentials:
 *             ?p=<project>&s=<script>
 *           by convention also the name of the login item in Bitwarden
 *   regex - regular expression for Bitwarden: field "URI" of the login item
 *           with match detection set to "Regular expression"
 *
 * Reason: cliauth opens auth.html with that query string. Bitwarden should offer particular login
 * only for particular query string - no matter what schema, host or port the page is served from
 * and no matter what other parameters are before or after.
 *
 *   toBitwarden("https://github.com/stopsopa/stopsopa.github.io", "scripts/secureenv.sh")
 *     ->
 *   {
 *     query: "?p=github.com/stopsopa/stopsopa.github.io&s=scripts/secureenv.sh",
 *     regex: ".*[?&]p=github\.com/stopsopa/stopsopa\.github\.io&s=scripts/secureenv\.sh([&#].*)?$"
 *   }
 *
 *   project - url of the repository, shrunk to keep the query short (see shrinkProject() below)
 *   script  - path of the script calling cliauth, taken as it is (only trimmed)
 *
 *   .*[?&]       - anything before, then beginning of the query or of the next parameter
 *   ([&#].*)?$   - end of the url, more parameters or the hash
 *                  (cliauth opens the page with #<port>.<state>.<fields>)
 *
 * Nothing is url encoded, to keep the query readable in the scripts.
 * That is why ? & # and whitespaces are not allowed in project and script.
 *
 * Plain javascript (ES module) on purpose: loaded by auth.html as it is, no build step.
 * Tests: node --test web/toBitwarden.test.js
 *
 * Examples:
 *   toBitwarden("github.com/stopsopa/xx.git/", " deploy.sh ").query      // ?p=github.com/stopsopa/xx&s=deploy.sh
 *   toBitwarden("", "deploy.sh")                                         // throws - project is empty
 *   toBitwarden("github.com/a/b", "a&b.sh")                              // throws - forbidden character
 *
 *   shrinkProject("https://github.com/stopsopa/stopsopa.github.io")      // github.com/stopsopa/stopsopa.github.io
 *
 *   toRegex("?a=b&c=d.e")                                                // .*[?&]a=b&c=d\.e([&#].*)?$
 *   toRegex("http://localhost:4339/auth.html?a=b&c=d.e#some_hash")       // .*[?&]a=b&c=d\.e([&#].*)?$
 *   toRegex("https://stopsopa.github.io/auth.html")                      // throws - no query string
 */

// characters with special meaning in regular expression
const SPECIAL = /[.*+?^${}()|[\]\\]/g;

// characters which would break the query string (values are not url encoded)
const FORBIDDEN = /[?&#\s]/;

/**
 * Shrinks url of the repository to keep the query short. Removed:
 *   - whitespaces around
 *   - schema (https://, http://, ssh:// ...)
 *   - slashes from the end
 *   - .git from the end
 *
 *   https://github.com/stopsopa/stopsopa.github.io      -> github.com/stopsopa/stopsopa.github.io
 *   https://github.com/stopsopa/stopsopa.github.io.git/ -> github.com/stopsopa/stopsopa.github.io
 *   github.com/stopsopa/stopsopa.github.io              -> github.com/stopsopa/stopsopa.github.io (no change)
 *
 * @param {string} project
 * @returns {string}
 */
export function shrinkProject(project) {
  if (typeof project !== "string") {
    throw new Error(`toBitwarden error: project should be a string, it is >${typeof project}<`);
  }

  return project
    .trim()
    .replace(/^[a-z][a-z0-9+.-]*:\/\//i, "")
    .replace(/\/+$/, "")
    .replace(/\.git$/i, "");
}

/**
 * Converts query string (or entire url - then only what is between ? and # is used) to the regex for Bitwarden.
 * The query is copied as it is (not decoded), with characters special for regex escaped.
 *
 * @param {string} url
 * @returns {string}
 */
export function toRegex(url) {
  if (typeof url !== "string") {
    throw new Error(`toBitwarden error: url should be a string, it is >${typeof url}<`);
  }

  // hash first: it can contain ? which is not the beginning of the query
  const withoutHash = url.trim().split("#")[0];

  const index = withoutHash.indexOf("?");

  if (index === -1) {
    throw new Error(`toBitwarden error: there is no query string (?name=value) in the url >${url}<`);
  }

  // & from the beginning and from the end is not part of any parameter
  const query = withoutHash.slice(index + 1).replace(/^&+|&+$/g, "");

  if (query === "") {
    throw new Error(`toBitwarden error: query string is empty in the url >${url}<`);
  }

  return `.*[?&]${query.replace(SPECIAL, "\\$&")}([&#].*)?$`;
}

/**
 * @param {string} project
 * @param {string} script
 * @returns {{ query: string, regex: string }}
 */
export default function toBitwarden(project, script) {
  if (typeof script !== "string") {
    throw new Error(`toBitwarden error: script should be a string, it is >${typeof script}<`);
  }

  const p = shrinkProject(project);

  const s = script.trim();

  if (p === "") {
    throw new Error(`toBitwarden error: project is empty`);
  }

  if (s === "") {
    throw new Error(`toBitwarden error: script is empty`);
  }

  if (FORBIDDEN.test(p)) {
    throw new Error(`toBitwarden error: project >${p}< can't contain ? & # or whitespaces`);
  }

  if (FORBIDDEN.test(s)) {
    throw new Error(`toBitwarden error: script >${s}< can't contain ? & # or whitespaces`);
  }

  const query = `?p=${p}&s=${s}`;

  return { query, regex: toRegex(query) };
}
