"use client";

import { fenlowFetch } from "../../lib/fenlow-fetch";

import { useEffect, useState } from "react";
import { workspaceRequest } from "../../lib/workspace-http";

export function ArchiveDownload({
  workspaceId,
  fileIds,
}: {
  workspaceId: string;
  fileIds: string[];
}) {
  const [archive, setArchive] = useState("");
  const [url, setURL] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!archive) return;
    let active = true;
    let timer: ReturnType<typeof setTimeout>;
    async function poll() {
      try {
        const result = await workspaceRequest<{ status: string; url?: string }>(
          workspaceId,
          `media/archives/${archive}`,
        );
        if (!active) return;
        if (result.status === "ready" && result.url) {
          setURL(result.url);
          setArchive("");
          setMessage("Your archive is ready.");
        } else if (result.status === "queued") {
          timer = setTimeout(() => void poll(), 5000);
        } else {
          setArchive("");
          setMessage("Archive creation failed or expired.");
        }
      } catch {
        if (active) {
          setArchive("");
          setMessage("Could not check the archive status.");
        }
      }
    }
    void poll();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [archive, workspaceId]);

  async function create() {
    setBusy(true);
    setURL("");
    setMessage("");
    try {
      const base = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
      const response = await fenlowFetch(
        `${base}/v1/workspaces/${encodeURIComponent(workspaceId)}/media/archives`,
        {
          method: "POST",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ fileIds }),
        },
      );
      if (!response.ok) throw new Error("Archive unavailable");
      const result = (await response.json()) as { id: string };
      setArchive(result.id);
      setMessage("Preparing your archive.");
    } catch {
      setMessage("Could not create an archive. Check your workspace archive limit.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div>
      <button
        className="console-button"
        disabled={busy || !!archive || !fileIds.length}
        onClick={() => void create()}
      >
        Create ZIP of listed files
      </button>
      {message && <p role="status">{message}</p>}
      {url && (
        <a className="console-button" href={url}>
          Download ZIP
        </a>
      )}
    </div>
  );
}
