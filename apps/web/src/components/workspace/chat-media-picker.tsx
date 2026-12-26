"use client";

import { useEffect, useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { api } from "../../lib/api-client";

export function ChatMediaPicker({
  workspace,
  selected,
  onChange,
  onClose,
}: {
  workspace: string;
  selected: MediaFile[];
  onChange: (files: MediaFile[]) => void;
  onClose: () => void;
}) {
  const [files, setFiles] = useState<MediaFile[]>([]);
  const [status, setStatus] = useState<"loading" | "ready" | "error">("loading");
  const [search, setSearch] = useState("");

  useEffect(() => {
    let active = true;
    api
      .listMedia({ id: workspace })
      .then((rows) => {
        if (active) {
          setFiles(rows);
          setStatus("ready");
        }
      })
      .catch(() => {
        if (active) setStatus("error");
      });
    return () => {
      active = false;
    };
  }, [workspace]);

  return (
    <section className="chat-media-picker" aria-label="Select workspace media">
      <div className="console-section-heading">
        <h3>Workspace media</h3>
        <button type="button" onClick={onClose}>
          Done
        </button>
      </div>
      <input
        aria-label="Search media to attach"
        placeholder="Search files"
        value={search}
        onChange={(event) => setSearch(event.target.value)}
      />
      {status === "loading" && <p role="status">Loading media…</p>}
      {status === "error" && <p role="alert">Could not load workspace media.</p>}
      {status === "ready" && !files.length && <p>No workspace media available.</p>}
      <div className="chat-media-options">
        {files
          .filter((file) => file.filename.toLowerCase().includes(search.toLowerCase()))
          .map((file) => {
            const checked = selected.some((item) => item.id === file.id);
            return (
              <label key={file.id}>
                <input
                  type="checkbox"
                  checked={checked}
                  disabled={!checked && selected.length >= 10}
                  onChange={() =>
                    onChange(
                      checked
                        ? selected.filter((item) => item.id !== file.id)
                        : [...selected, file],
                    )
                  }
                />
                <span>
                  {file.filename}
                  <small>{file.contentType}</small>
                </span>
              </label>
            );
          })}
      </div>
      <p>{selected.length} of 10 selected</p>
    </section>
  );
}
