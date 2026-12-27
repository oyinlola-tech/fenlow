"use client";

import { useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { useMediaPages } from "../../lib/use-media-pages";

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
  const { files, loading, hasMore, error, loadMore } = useMediaPages(workspace);
  const [search, setSearch] = useState("");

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
      {loading && <p role="status">Loading media…</p>}
      {error && <p role="alert">{error}</p>}
      {!loading && !error && !files.length && <p>No workspace media available.</p>}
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
      {hasMore && (
        <button type="button" disabled={loading} onClick={() => void loadMore()}>
          Load more
        </button>
      )}
      <p>{selected.length} of 10 selected</p>
    </section>
  );
}
