/**
 * =================
 * Transpiled with transpile.ts, see transpile.ignore
 * =================
 */
const SPECIAL = /[.*+?^${}()|[\]\\]/g;
const FORBIDDEN = /[?&#\s]/;
function shrinkProject(project) {
  if (typeof project !== "string") {
    throw new Error(`toBitwarden error: project should be a string, it is >${typeof project}<`);
  }
  return project.trim().replace(/^[a-z][a-z0-9+.-]*:\/\//i, "").replace(/\/+$/, "").replace(/\.git$/i, "");
}
function toRegex(url) {
  if (typeof url !== "string") {
    throw new Error(`toBitwarden error: url should be a string, it is >${typeof url}<`);
  }
  const withoutHash = url.trim().split("#")[0];
  const index = withoutHash.indexOf("?");
  if (index === -1) {
    throw new Error(`toBitwarden error: there is no query string (?name=value) in the url >${url}<`);
  }
  const query = withoutHash.slice(index + 1).replace(/^&+|&+$/g, "");
  if (query === "") {
    throw new Error(`toBitwarden error: query string is empty in the url >${url}<`);
  }
  return `.*[?&]${query.replace(SPECIAL, "\\$&")}([&#].*)?$`;
}
function toBitwarden(project, script) {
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
export {
  toBitwarden as default,
  shrinkProject,
  toRegex
};
