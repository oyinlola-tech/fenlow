import { api } from "./api-client";
import { ResponseError, type UploadPlan, type UploadRequest } from "@fenlow/api-client";

const hashChunkBytes = 4 * 1024 * 1024;

export async function hashFile(file: File, signal: AbortSignal): Promise<string> {
  const { createSHA256 } = await import("hash-wasm");
  const hash = await createSHA256();
  hash.init();
  for (let offset = 0; offset < file.size; offset += hashChunkBytes) {
    signal.throwIfAborted();
    hash.update(new Uint8Array(await file.slice(offset, offset + hashChunkBytes).arrayBuffer()));
  }
  return hash.digest();
}

type PendingUpload = { id: string; checksum: string; completing: boolean };
type Transfer = {
  key: string;
  start: (request: UploadRequest) => Promise<UploadPlan>;
  resume: (id: string) => Promise<UploadPlan>;
  complete: (id: string) => Promise<void>;
};

export function transferFile(
  workspaceId: string,
  file: File,
  signal: AbortSignal,
  progress: (value: number) => void,
) {
  return transfer(
    {
      key: workspaceId,
      start: (uploadRequest) => api.startUpload({ id: workspaceId, uploadRequest }),
      resume: (file) => api.resumeUpload({ id: workspaceId, file }),
      complete: async (file) => {
        await api.completeUpload({ id: workspaceId, file });
      },
    },
    file,
    signal,
    progress,
  );
}

export async function transferGuestFile(
  token: string,
  file: File,
  signal: AbortSignal,
  progress: (value: number) => void,
) {
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(token));
  const key = Array.from(new Uint8Array(digest), (value) =>
    value.toString(16).padStart(2, "0"),
  ).join("");
  return transfer(
    {
      key,
      start: (uploadRequest) => api.startGuestUpload({ token, uploadRequest }),
      resume: (file) => api.resumeGuestUpload({ token, file }),
      complete: async (file) => {
        await api.completeGuestUpload({ token, file });
      },
    },
    file,
    signal,
    progress,
  );
}

async function transfer(
  target: Transfer,
  file: File,
  signal: AbortSignal,
  progress: (value: number) => void,
) {
  const checksum = await hashFile(file, signal);
  const key = `fenlow-upload:${target.key}:${checksum}`;
  let pending: PendingUpload | null = null;
  try {
    const stored = JSON.parse(localStorage.getItem(key) ?? "null") as Partial<PendingUpload> | null;
    if (stored && typeof stored.id === "string" && stored.checksum === checksum) {
      pending = { id: stored.id, checksum, completing: stored.completing === true };
    }
  } catch {}
  signal.throwIfAborted();
  if (pending?.completing) {
    try {
      await target.complete(pending.id);
      localStorage.removeItem(key);
      progress(100);
      return;
    } catch (error) {
      if (!expiredUpload(error)) throw error;
    }
  }
  let plan: UploadPlan | undefined;
  if (pending) {
    try {
      plan = await target.resume(pending.id);
    } catch (error) {
      if (!expiredUpload(error)) throw error;
      localStorage.removeItem(key);
    }
  }
  signal.throwIfAborted();
  plan ??= await target.start({
    filename: file.name,
    contentType: mediaContentType(file),
    sizeBytes: file.size,
    checksum,
  });
  pending = { id: plan.id, checksum, completing: false };
  localStorage.setItem(key, JSON.stringify(pending));
  let sent = 0;
  for (const part of plan.parts) {
    signal.throwIfAborted();
    if (!part.uploaded) {
      const start = (part.number - 1) * plan.partBytes;
      const response = await fetch(part.url, {
        method: "PUT",
        body: file.slice(start, start + part.sizeBytes),
        credentials: "omit",
        signal,
      });
      if (!response.ok) throw new Error("Storage rejected a part.");
    }
    sent += part.sizeBytes;
    progress(Math.round((sent / file.size) * 100));
  }
  pending.completing = true;
  localStorage.setItem(key, JSON.stringify(pending));
  await target.complete(pending.id);
  localStorage.removeItem(key);
}

function expiredUpload(error: unknown): boolean {
  return error instanceof ResponseError && [404, 409, 410].includes(error.response.status);
}

export function mediaContentType(file: File): string {
  const extension = file.name.split(".").pop()?.toLowerCase();
  if (extension === "heic") return "image/heic";
  if (extension === "mov") return "video/quicktime";
  return file.type;
}
