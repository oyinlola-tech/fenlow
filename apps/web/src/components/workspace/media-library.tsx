"use client";

import { useRef, useState } from "react";
import { useMediaPages } from "../../lib/use-media-pages";
import { transferFile } from "../../lib/media-transfer";
import { MediaResults } from "./media-results";

export function MediaLibrary({
  workspaceId,
  canUpload,
}: {
  workspaceId: string;
  canUpload: boolean;
}) {
  const { files, loading, hasMore, error, refresh, loadMore } = useMediaPages(workspaceId);
  const [message, setMessage] = useState("");
  const [progress, setProgress] = useState<number | null>(null);
  const controller = useRef<AbortController | null>(null);

  return (
    <div className="console-overview">
      {canUpload && (
        <form
          className="console-create-org"
          onSubmit={async (event) => {
            event.preventDefault();
            const form = event.currentTarget;
            const file = new FormData(form).get("file");
            if (!(file instanceof File) || controller.current) return;
            const abort = new AbortController();
            controller.current = abort;
            setProgress(0);
            setMessage("Preparing and uploading…");
            try {
              await transferFile(workspaceId, file, abort.signal, setProgress);
              setMessage("Upload submitted for verification. Refresh to see it when ready.");
              form.reset();
              await refresh();
            } catch {
              setMessage("Upload paused or failed. Select the same file to retry.");
            } finally {
              controller.current = null;
              setProgress(null);
            }
          }}
        >
          <h2>Upload original media</h2>
          <label>
            File
            <input
              type="file"
              name="file"
              accept="image/jpeg,image/png,image/gif,image/webp,image/heic,video/mp4,video/quicktime"
              required
              disabled={progress !== null}
            />
          </label>
          <button className="console-button" disabled={progress !== null}>
            Upload or resume
          </button>
          {progress !== null && (
            <>
              <progress max={100} value={progress} />
              <button
                type="button"
                className="console-button"
                onClick={() => controller.current?.abort()}
              >
                Pause
              </button>
            </>
          )}
        </form>
      )}
      <section className="console-record-section">
        <div className="console-section-heading">
          <h2>Media files</h2>
          <button className="console-button" onClick={() => void refresh()}>
            Refresh
          </button>
        </div>
        <MediaResults workspaceId={workspaceId} files={files} />
        {hasMore && (
          <button className="console-button" disabled={loading} onClick={() => void loadMore()}>
            Load more
          </button>
        )}
        {loading && <p role="status">Loading media…</p>}
        {error && <p role="alert">{error}</p>}
      </section>
      {message && <p role="status">{message}</p>}
    </div>
  );
}
