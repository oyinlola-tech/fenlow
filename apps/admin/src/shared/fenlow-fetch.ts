export function staffFetch(input: RequestInfo | URL, init?: RequestInit) {
  const headers = new Headers(
    input instanceof Request ? input.headers : undefined,
  );
  new Headers(init?.headers).forEach((value, key) => headers.set(key, value));
  headers.set("X-Fenlow-Client", "admin_desktop");
  headers.set(
    "X-Fenlow-App-Version",
    import.meta.env.VITE_FENLOW_APP_VERSION ?? "0.1.0",
  );
  headers.set("X-Fenlow-Platform", "desktop");
  return fetch(input, { ...init, headers });
}
