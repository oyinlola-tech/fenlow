"use client";

import { useEffect, useState } from "react";
import type { ShareSummary } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { useMediaPages } from "../../lib/use-media-pages";

export function ShareManager({ workspaceId }: { workspaceId: string }) {
  const media = useMediaPages(workspaceId);
  const files = media.files;
  const [shares, setShares] = useState<ShareSummary[]>([]);
  const [link, setLink] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  async function refresh() {
    try {
      setShares(await api.listShares({ id: workspaceId }));
    } catch {
      setMessage("Could not load shared deliveries.");
    }
  }

  useEffect(() => {
    let active = true;
    api
      .listShares({ id: workspaceId })
      .then((rows) => {
        if (active) setShares(rows);
      })
      .catch(() => {
        if (active) setMessage("Could not load shared deliveries.");
      });
    return () => {
      active = false;
    };
  }, [workspaceId]);

  return (
    <div className="console-overview">
      {media.error && <p role="alert">{media.error}</p>}
      {media.hasMore && (
        <button
          type="button"
          className="console-button"
          disabled={media.loading}
          onClick={() => void media.loadMore()}
        >
          Load more library media
        </button>
      )}
      <form
        className="console-create-org"
        onSubmit={async (event) => {
          event.preventDefault();
          const data = new FormData(event.currentTarget);
          const fileIds = data.getAll("file").map(String);
          if (!fileIds.length) {
            setMessage("Select at least one file.");
            return;
          }
          setBusy(true);
          setMessage("");
          setLink("");
          try {
            const share = await api.createShare({
              id: workspaceId,
              shareRequest: {
                fileIds,
                password: String(data.get("password") ?? ""),
                expiresAt: new Date(Date.now() + Number(data.get("days")) * 86400000),
              },
            });
            setLink(`${window.location.origin}/share/${share.token}`);
            await refresh();
          } catch {
            setMessage("Could not create the delivery.");
          } finally {
            setBusy(false);
          }
        }}
      >
        <h2>Create client delivery</h2>
        <fieldset>
          <legend>Files</legend>
          {files.map((file) => (
            <label key={file.id}>
              <input type="checkbox" name="file" value={file.id} />
              {file.filename}
            </label>
          ))}
        </fieldset>
        <label>
          Password, optional
          <input
            name="password"
            type="password"
            minLength={12}
            maxLength={128}
            autoComplete="new-password"
          />
        </label>
        <label>
          Expires in days
          <input name="days" type="number" min={1} max={30} defaultValue={7} required />
        </label>
        <button className="console-button" disabled={busy || !files.length}>
          Create delivery
        </button>
      </form>
      {link && (
        <label>
          Delivery link, shown once
          <input readOnly value={link} onFocus={(event) => event.target.select()} />
        </label>
      )}
      <section className="console-record-section">
        <h2>Active deliveries</h2>
        {shares.map((share) => (
          <div className="console-record" key={share.id}>
            <span>Expires {share.expiresAt.toLocaleString()}</span>
            <button
              className="console-button"
              disabled={busy}
              onClick={async () => {
                if (
                  !window.confirm(
                    "Revoke this delivery? The link will stop accepting new access requests.",
                  )
                )
                  return;
                setBusy(true);
                setMessage("");
                try {
                  await api.revokeShare({ id: workspaceId, file: share.id });
                  await refresh();
                } catch {
                  setMessage("Could not revoke the delivery.");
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
