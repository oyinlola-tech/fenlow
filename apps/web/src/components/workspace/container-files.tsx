"use client";

import { useEffect, useState } from "react";
import type { LibraryContainer, MediaFile } from "@fenlow/api-client";
import { api } from "../../lib/api-client";

export function ContainerFiles({
  workspaceId,
  container,
  files,
}: {
  workspaceId: string;
  container: LibraryContainer;
  files: MediaFile[];
}) {
  const [selected, setSelected] = useState<string[]>([]);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const kind = container.kind;
  useEffect(() => {
    let active = true;
    api
      .listContainerFiles({ id: workspaceId, kind, container: container.id })
      .then((ids) => {
        if (active) setSelected(ids);
      })
      .catch(() => {
        if (active) setMessage("Could not load assigned files.");
      });
    return () => {
      active = false;
    };
  }, [workspaceId, kind, container.id]);

  async function toggle(file: string, attach: boolean) {
    setBusy(true);
    setMessage("");
    try {
      const params = { id: workspaceId, kind, container: container.id, file };
      if (attach) await api.attachContainerFile(params);
      else await api.detachContainerFile(params);
      setSelected((previous) =>
        attach ? [...previous, file] : previous.filter((id) => id !== file),
      );
    } catch {
      setMessage("Could not change assignment. A file can belong to one folder.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <fieldset>
      <legend>Files in {container.name}</legend>
      {files.map((file) => (
        <label key={file.id}>
          <input
            type="checkbox"
            checked={selected.includes(file.id)}
            disabled={busy}
            onChange={(event) => void toggle(file.id, event.target.checked)}
          />
          {file.filename}
        </label>
      ))}
      {message && <p role="status">{message}</p>}
    </fieldset>
  );
}
