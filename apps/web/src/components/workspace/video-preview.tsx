"use client";

import { useState } from "react";
import { workspaceRequest } from "../../lib/workspace-http";

export function VideoPreview({ workspaceId, mediaId }: { workspaceId: string; mediaId: string }) {
  const [url, setURL] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    setBusy(true);
    try {
      const result = await workspaceRequest<{ url: string }>(
        workspaceId,
        `media/${encodeURIComponent(mediaId)}/preview/video_preview`,
      );
      setURL(result.url);
      setMessage("");
    } catch {
      setMessage("Preview is not ready yet.");
    } finally {
      setBusy(false);
    }
  }

  return url ? (
    <video controls preload="metadata" src={url} />
  ) : (
    <>
      <button className="console-button" disabled={busy} onClick={() => void load()}>
        Load video preview
      </button>
      {message && <p role="status">{message}</p>}
    </>
  );
}
