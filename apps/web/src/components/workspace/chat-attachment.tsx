"use client";

import { useState } from "react";
import { api } from "../../lib/api-client";

export function ChatAttachment({
  workspace,
  file,
}: {
  workspace: string;
  file: { id: string; filename: string; contentType: string; sizeBytes: number };
}) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  return (
    <div className="chat-attachment">
      <strong>{file.filename}</strong>
      <small>
        {file.contentType} · {file.sizeBytes.toLocaleString()} bytes
      </small>
      <button
        type="button"
        disabled={busy}
        onClick={async () => {
          setBusy(true);
          setError("");
          try {
            const result = await api.downloadMedia({ id: workspace, file: file.id });
            window.location.assign(result.url);
          } catch {
            setError("Download unavailable.");
          } finally {
            setBusy(false);
          }
        }}
      >
        Download original
      </button>
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
