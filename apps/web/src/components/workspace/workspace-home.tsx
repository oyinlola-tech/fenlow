"use client";

import { useEffect, useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { workspaceRequest } from "../../lib/workspace-http";

type Usage = { usedBytes: number; reservedBytes: number; limitBytes: number };
export type WorkspaceSection =
  | "overview"
  | "media"
  | "folders"
  | "collections"
  | "messages"
  | "deliveries"
  | "requests"
  | "activity"
  | "members"
  | "billing"
  | "settings";

export function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  const unit = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), 4);
  return `${(bytes / 1024 ** unit).toFixed(1)} ${["B", "KB", "MB", "GB", "TB"][unit]}`;
}

export function WorkspaceHome({
  workspaceId,
  name,
  onNavigate,
}: {
  workspaceId: string;
  name: string;
  onNavigate: (section: WorkspaceSection) => void;
}) {
  const [usage, setUsage] = useState<Usage | null>(null);
  const [files, setFiles] = useState<MediaFile[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    setUsage(null);
    setFiles([]);
    Promise.all([
      workspaceRequest<Usage>(workspaceId, "storage/usage"),
      api.listMedia({ id: workspaceId }),
    ])
      .then(([storage, media]) => {
        if (active) {
          setUsage(storage);
          setFiles(media);
        }
      })
      .catch(() => {
        if (active) setError("Could not load workspace overview.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [workspaceId]);

  const actions: { label: string; section: WorkspaceSection }[] = [
    { label: "Upload files", section: "media" },
    { label: "Create folder", section: "folders" },
    { label: "Create collection", section: "collections" },
    { label: "Share with client", section: "deliveries" },
    { label: "Request files", section: "requests" },
    { label: "Invite member", section: "members" },
  ];
  return (
    <div className="console-overview workspace-home">
      <section className="console-record-section">
        <p className="console-kicker">Workspace</p>
        <h2>Welcome to {name}</h2>
        <div className="workspace-actions">
          {actions.map((action) => (
            <button
              key={action.section}
              className="console-button"
              onClick={() => onNavigate(action.section)}
            >
              {action.label}
            </button>
          ))}
        </div>
      </section>
      {loading && <p role="status">Loading workspace…</p>}
      {error && <p role="alert">{error}</p>}
      {usage && (
        <section className="console-record-section">
          <div className="console-section-heading">
            <h2>Storage</h2>
            <button onClick={() => onNavigate("billing")}>Storage & billing</button>
          </div>
          <p>
            {formatBytes(usage.usedBytes)} used of {formatBytes(usage.limitBytes)}
          </p>
          <progress
            max={Math.max(usage.limitBytes, 1)}
            value={usage.usedBytes + usage.reservedBytes}
          />
          <p className="console-muted">
            {formatBytes(usage.reservedBytes)} reserved ·{" "}
            {formatBytes(Math.max(0, usage.limitBytes - usage.usedBytes - usage.reservedBytes))}{" "}
            available
          </p>
        </section>
      )}
      <section className="console-record-section">
        <div className="console-section-heading">
          <h2>Recent media</h2>
          <button onClick={() => onNavigate("media")}>View library</button>
        </div>
        {!loading && !files.length && !error && (
          <p className="console-muted">No verified media yet.</p>
        )}
        {files.slice(0, 6).map((file) => (
          <div className="console-record" key={file.id}>
            <div>
              <strong>{file.filename}</strong>
              <p>
                {file.contentType} · {formatBytes(file.sizeBytes)}
              </p>
            </div>
          </div>
        ))}
      </section>
    </div>
  );
}
