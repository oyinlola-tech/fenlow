import { api } from "./api-client";
import { hashFile } from "./media-transfer";

export async function cancelWorkspaceUpload(workspaceId: string, file: File) {
  const checksum = await hashFile(file, new AbortController().signal);
  const key = `fenlow-upload:${workspaceId}:${checksum}`;
  const stored = JSON.parse(localStorage.getItem(key) ?? "null") as {
    id?: string;
    completing?: boolean;
  } | null;
  if (!stored?.id) return;
  if (stored.completing) {
    await api.completeUpload({ id: workspaceId, file: stored.id });
  } else {
    await api.abortUpload({ id: workspaceId, file: stored.id });
  }
  localStorage.removeItem(key);
}
