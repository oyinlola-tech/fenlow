export async function fenlowFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const base = new URL(process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080");
  const target = new URL(input instanceof Request ? input.url : String(input), base);
  if (target.origin !== base.origin || !target.pathname.startsWith("/v1/"))
    return fetch(input, init);
  const headers = new Headers(input instanceof Request ? input.headers : undefined);
  new Headers(init?.headers).forEach((value, key) => headers.set(key, value));
  const guest =
    target.pathname.startsWith("/v1/shares/") || target.pathname.startsWith("/v1/upload-requests/");
  headers.set("X-Fenlow-Client", guest ? "public_client" : "web");
  headers.set("X-Fenlow-App-Version", process.env.NEXT_PUBLIC_APP_VERSION ?? "0.1.0");
  headers.set("X-Fenlow-Platform", "browser");
  return fetch(input, { ...init, headers });
}
