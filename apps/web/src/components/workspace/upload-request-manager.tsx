"use client";

import { useEffect, useState } from "react";
import type { UploadRequestSummary } from "@fenlow/api-client";
import { api } from "../../lib/api-client";

export function UploadRequestManager({ workspaceId }: { workspaceId: string }) {
  const [requests, setRequests] = useState<UploadRequestSummary[]>([]);
  const [link, setLink] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  async function refresh() {
    try {
      setRequests(await api.listUploadRequests({ id: workspaceId }));
    } catch {
      setMessage("Could not load upload requests.");
    }
  }

  useEffect(() => {
    let active = true;
    api
      .listUploadRequests({ id: workspaceId })
      .then((rows) => {
        if (active) setRequests(rows);
      })
      .catch(() => {
        if (active) setMessage("Could not load upload requests.");
      });
    return () => {
      active = false;
    };
  }, [workspaceId]);

  return (
    <div className="console-overview">
      <form
        className="console-create-org"
        onSubmit={async (event) => {
          event.preventDefault();
          const data = new FormData(event.currentTarget);
          setBusy(true);
          setMessage("");
          setLink("");
          try {
            const result = await api.createUploadRequest({
              id: workspaceId,
              uploadRequestSettings: {
                expiresAt: new Date(Date.now() + Number(data.get("days")) * 86400000),
                maxFiles: Number(data.get("files")),
                maxBytes: Number(data.get("megabytes")) * 1_000_000,
              },
            });
            setLink(`${window.location.origin}/upload/${result.token}`);
            await refresh();
          } catch {
            setMessage("Could not create the upload request.");
          } finally {
            setBusy(false);
          }
        }}
      >
        <h2>Request client uploads</h2>
        <label>
          Expires in days
          <input name="days" type="number" min={1} max={30} defaultValue={7} required />
        </label>
        <label>
          Maximum files
          <input name="files" type="number" min={1} max={50} defaultValue={10} required />
        </label>
        <label>
          Maximum total MB
          <input name="megabytes" type="number" min={1} max={2000} defaultValue={500} required />
        </label>
        <button className="console-button" disabled={busy}>
          Create request
        </button>
      </form>
      {link && (
        <label>
          Upload link, shown once
          <input readOnly value={link} onFocus={(event) => event.target.select()} />
        </label>
      )}
      <section className="console-record-section">
        <h2>Active upload requests</h2>
        {requests.map((request) => (
          <div className="console-record" key={request.id}>
            <span>
              Expires {request.expiresAt.toLocaleString()} · {request.maxFiles} files maximum
            </span>
            <button
              className="console-button"
              disabled={busy}
              onClick={async () => {
                setBusy(true);
                setMessage("");
                try {
                  await api.revokeUploadRequest({ id: workspaceId, file: request.id });
                  await refresh();
                } catch {
                  setMessage("Could not revoke the request.");
                } finally {
                  setBusy(false);
                }
              }}
            >
              Revoke
            </button>
          </div>
        ))}
      </section>
      {message && <p role="status">{message}</p>}
    </div>
  );
}
