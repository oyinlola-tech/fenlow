"use client";

import { useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { ArchiveDownload } from "./archive-download";
import { MediaThumbnail } from "./media-thumbnail";
import { VideoPreview } from "./video-preview";
import { formatBytes } from "./workspace-home";

export function MediaResults({ workspaceId, files }: { workspaceId: string; files: MediaFile[] }) {
  const [search, setSearch] = useState("");
  const [type, setType] = useState("all");
  const [layout, setLayout] = useState<"grid" | "list">("grid");
  const [selected, setSelected] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const visible = files.filter(
    (file) =>
      file.filename.toLowerCase().includes(search.toLowerCase()) &&
      (type === "all" || file.contentType.startsWith(type + "/")),
  );
  const detail = files.find((file) => file.id === selected);

  async function download(file: MediaFile) {
    setBusy(true);
    setError("");
    try {
      const result = await api.downloadMedia({ id: workspaceId, file: file.id });
      window.location.assign(result.url);
    } catch {
      setError("Could not create a download link.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <div className="media-controls">
        <input
          aria-label="Search media"
          placeholder="Search files"
          value={search}
          onChange={(event) => setSearch(event.target.value)}
        />
        <select
          aria-label="File type"
          value={type}
          onChange={(event) => setType(event.target.value)}
        >
          <option value="all">All files</option>
          <option value="image">Images</option>
          <option value="video">Videos</option>
          <option value="audio">Audio</option>
        </select>
        <button
          className="console-button"
          aria-pressed={layout === "grid"}
          onClick={() => setLayout("grid")}
        >
          Grid
        </button>
        <button
          className="console-button"
          aria-pressed={layout === "list"}
          onClick={() => setLayout("list")}
        >
          List
        </button>
      </div>
      <ArchiveDownload workspaceId={workspaceId} fileIds={visible.map((file) => file.id)} />
      <div className={layout === "grid" ? "media-results" : "media-results is-list"}>
        {visible.map((file) => (
          <button
            type="button"
            className="media-result"
            key={file.id}
            onClick={() => setSelected(file.id)}
          >
            <MediaThumbnail
              workspaceId={workspaceId}
              mediaId={file.id}
              contentType={file.contentType}
            />
            <span>
              <strong>{file.filename}</strong>
              <small>
                {file.contentType} · {formatBytes(file.sizeBytes)}
              </small>
            </span>
          </button>
        ))}
      </div>
      {!visible.length && <p className="console-muted">No matching files.</p>}
      {detail && (
        <aside className="activity-detail" aria-label="File details">
          <div className="console-section-heading">
            <h3>{detail.filename}</h3>
            <button onClick={() => setSelected(null)}>Close</button>
          </div>
          <p>
            {detail.contentType} · {formatBytes(detail.sizeBytes)}
          </p>
          {detail.contentType.startsWith("video/") && (
            <VideoPreview key={detail.id} workspaceId={workspaceId} mediaId={detail.id} />
          )}
          <button className="console-button" disabled={busy} onClick={() => void download(detail)}>
            Download original
          </button>
        </aside>
      )}
      {error && <p role="alert">{error}</p>}
    </>
  );
}
