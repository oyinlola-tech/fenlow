import { fenlowFetch } from "./fenlow-fetch";
export async function workspaceRequest<T>(
  workspace: string,
  path: string,
  method = "GET",
): Promise<T> {
  const base = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
  const response = await fenlowFetch(
    `${base}/v1/workspaces/${encodeURIComponent(workspace)}/${path}`,
    {
      method,
      credentials: "include",
      cache: "no-store",
    },
  );
  if (!response.ok)
    throw new Error(
      response.status === 403
        ? "You do not have permission to view this information."
        : "Could not complete the request.",
    );
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}
