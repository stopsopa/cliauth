// GENERATED from locationStore.ts by scripts/transpile.ts - do not edit, edit the .ts file
import { extractSearchParams, stringifySearchParams } from "./queryParams.js";
const EVENT = "queryparams:change";
function navigate(search) {
  const query = (typeof search === "string" ? search : stringifySearchParams(search)).replace(/^\?/, "");
  const url = window.location.pathname + (query ? `?${query}` : "") + window.location.hash;
  window.history.replaceState(window.history.state, "", url);
  window.dispatchEvent(new Event(EVENT));
}
function onLocationChange(listener) {
  window.addEventListener(EVENT, listener);
  window.addEventListener("popstate", listener);
  return () => {
    window.removeEventListener(EVENT, listener);
    window.removeEventListener("popstate", listener);
  };
}
function createLocationStore(qp, ctx) {
  const listeners = /* @__PURE__ */ new Set();
  const getSearchParams = () => qp.separate(window.location.search, ctx);
  const getParams = () => qp.decode(window.location.search, ctx);
  let last = getSearchParams().toString();
  const off = onLocationChange(() => {
    const current = getSearchParams().toString();
    if (current === last) {
      return;
    }
    last = current;
    const params = getParams();
    listeners.forEach((listener) => listener(params));
  });
  function setParams(updates) {
    const current = extractSearchParams(window.location.search);
    const next = qp.apply(current, updates, ctx);
    if (next.toString() !== current.toString()) {
      navigate(next);
    }
  }
  return {
    getParams,
    getDiff: () => qp.diff(window.location.search, ctx),
    getSearchParams,
    setParams,
    setParam: (name, value) => setParams({ [name]: value }),
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    destroy() {
      off();
      listeners.clear();
    }
  };
}
export {
  createLocationStore as default,
  navigate,
  onLocationChange
};
