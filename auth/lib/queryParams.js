/**
 * =================
 * Transpiled with transpile.ts, see transpile.ignore
 * =================
 */
function decodeParams(config, search) {
  const params = new URLSearchParams(search);
  const values = {};
  for (const key of Object.keys(config)) {
    const raw = params.get(key);
    values[key] = raw === null ? structuredClone(config[key].default) : config[key].decode(raw);
  }
  return values;
}
function encodeParams(config, values, search = "") {
  const params = new URLSearchParams(search);
  for (const key of Object.keys(config)) {
    const encoded = config[key].encode(values[key]);
    if (encoded === config[key].encode(config[key].default)) {
      params.delete(key);
    } else {
      params.set(key, encoded);
    }
  }
  const query = params.toString().replace(/%3A/g, ":").replace(/%2C/g, ",").replace(/%2F/g, "/");
  return query === "" ? "" : `?${query}`;
}
function createQueryParams(config) {
  return {
    get: () => decodeParams(config, window.location.search),
    set: (values) => {
      const { pathname, search, hash } = window.location;
      const next = encodeParams(config, values, search);
      if (next !== search) {
        window.history.replaceState(null, "", pathname + next + hash);
      }
    }
  };
}
export {
  decodeParams,
  createQueryParams as default,
  encodeParams
};
