"use client";

import { useEffect, useState } from "react";
import type { LibraryContainer } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import type { MediaFile } from "@fenlow/api-client";
import { ContainerFiles } from "./container-files";

type Kind = "folder" | "collection";

export function LibraryContainers({
  workspaceId,
  canManage,
  initialKind = "folder",
}: {
  workspaceId: string;
  canManage: boolean;
  initialKind?: Kind;
}) {
  const [kind, setKind] = useState<Kind>(initialKind);
  const [items, setItems] = useState<LibraryContainer[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [files, setFiles] = useState<MediaFile[]>([]);
  const [editing, setEditing] = useState("");

  useEffect(() => {
    let active = true;
    api
      .listMedia({ id: workspaceId })
      .then((rows) => {
        if (active) setFiles(rows);
      })
      .catch(() => {
        if (active) setMessage("Could not load media.");
      });
    return () => {
      active = false;
    };
  }, [workspaceId]);

  useEffect(() => {
    let active = true;
    setLoading(true);
    setMessage("");
    setItems([]);
    api
      .listLibraryContainers({ id: workspaceId, kind })
      .then((rows) => {
        if (active) setItems(rows);
      })
      .catch(() => {
        if (active) setMessage("Could not load the library.");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [workspaceId, kind]);

  async function update(action: () => Promise<void>) {
    setBusy(true);
    setMessage("");
    try {
      await action();
    } catch {
      setMessage("Could not update the library. Check your permissions and try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="console-overview">
      <section className="console-record-section">
        <div className="console-section-heading">
          <h2>{kind === "folder" ? "Folders" : "Collections"}</h2>
          <select
            aria-label="Library view"
            value={kind}
            disabled={busy}
            onChange={(event) => setKind(event.target.value as Kind)}
          >
            <option value="folder">Folders</option>
            <option value="collection">Collections</option>
          </select>
        </div>
        {loading ? (
          <p role="status">Loading library…</p>
        ) : items.length === 0 && !message ? (
          <p className="console-muted">No {kind}s yet.</p>
        ) : null}
        {items.map((item) => (
          <div key={item.id}>
            <div className="console-record">
              <strong>{item.name}</strong>
              {canManage && (
                <button
                  className="console-button"
                  disabled={busy}
                  onClick={() => setEditing(editing === item.id ? "" : item.id)}
                >
                  Files
                </button>
              )}
              {canManage && (
                <button
                  className="console-button"
                  disabled={busy}
                  onClick={() => {
                    const name = window.prompt("Rename " + kind, item.name)?.trim();
                    if (!name || name === item.name) return;
                    void update(async () => {
                      const renamed = await api.renameLibraryContainer({
                        id: workspaceId,
                        kind,
                        container: item.id,
                        containerRequest: { name },
                      });
                      setItems((previous) =>
                        previous.map((entry) => (entry.id === renamed.id ? renamed : entry)),
                      );
                    });
                  }}
                >
                  Rename
                </button>
              )}
              {canManage && (
                <button
                  className="console-button"
                  disabled={busy}
                  onClick={() => {
                    if (!window.confirm(`Delete ${item.name}?`)) return;
                    void update(async () => {
                      await api.deleteLibraryContainer({
                        id: workspaceId,
                        kind,
                        container: item.id,
                      });
                      setItems((previous) => previous.filter((entry) => entry.id !== item.id));
                    });
                  }}
                >
                  Delete
                </button>
              )}
            </div>
            {editing === item.id && (
              <ContainerFiles workspaceId={workspaceId} container={item} files={files} />
            )}
          </div>
        ))}
      </section>
      {canManage && (
        <form
          className="console-create-org"
          onSubmit={(event) => {
            event.preventDefault();
            const form = event.currentTarget;
            const name = String(new FormData(form).get("name"));
            void update(async () => {
              const item = await api.createLibraryContainer({
                id: workspaceId,
                kind,
                containerRequest: { name },
              });
              setItems((previous) => [item, ...previous]);
              form.reset();
            });
          }}
        >
          <h2>Create {kind}</h2>
          <label>
            Name
            <input name="name" required minLength={2} maxLength={120} />
          </label>
          <button className="console-button" disabled={busy || loading}>
            Create {kind}
          </button>
        </form>
      )}
      {message && <p role="status">{message}</p>}
    </div>
  );
}
