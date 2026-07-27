// The Go backend binds one struct per domain; their method names are unique, so
// we merge them into one flat callable map — the rest of the app depends only on
// this thin, typed surface, never on window.go directly.

type Fn = (...args: unknown[]) => Promise<unknown>;
type Struct = Record<string, Fn>;
type Pkg = Record<string, Struct>;

declare global {
  interface Window {
    go?: Record<string, Pkg>;
    runtime?: {
      EventsOn: (event: string, cb: (...data: unknown[]) => void) => () => void;
      EventsEmit: (event: string, ...data: unknown[]) => void;
      BrowserOpenURL: (url: string) => void;
    };
  }
}

let merged: Struct | null = null;

function api(): Struct {
  if (merged) return merged;
  const go = window.go;
  if (!go) throw new Error("Wails bindings unavailable (run inside the Minego app)");
  merged = Object.assign({}, ...Object.values(go).map((pkg) => Object.values(pkg)[0])) as Struct;
  return merged;
}

/** Call a bound Go method by name. */
export function call<T = unknown>(method: string, ...args: unknown[]): Promise<T> {
  const fn = api()[method];
  if (!fn) return Promise.reject(new Error(`binding not found: ${method}`));
  return fn(...args) as Promise<T>;
}

/** Subscribe to a Wails runtime event; returns an unsubscribe function. */
export function onEvent(event: string, cb: (...data: unknown[]) => void): () => void {
  return window.runtime?.EventsOn(event, cb) ?? (() => {});
}

export function openURL(url: string) {
  window.runtime?.BrowserOpenURL(url);
}

export function bindingsReady(): boolean {
  return typeof window.go !== "undefined" && typeof window.runtime !== "undefined";
}
