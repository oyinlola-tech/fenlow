"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { api } from "./api-client";

const pageSize = 100;

export function useMediaPages(workspaceId: string) {
  const [files, setFiles] = useState<MediaFile[]>([]);
  const [loading, setLoading] = useState(false);
  const [hasMore, setHasMore] = useState(false);
  const [error, setError] = useState("");
  const generation = useRef(0);
  const pending = useRef(false);

  const refresh = useCallback(async () => {
    const current = ++generation.current;
    pending.current = true;
    setLoading(true);
    setError("");
    setFiles([]);
    setHasMore(false);
    try {
      const rows = await api.listMedia({ id: workspaceId });
      if (current !== generation.current) return;
      setFiles(rows);
      setHasMore(rows.length === pageSize);
    } catch {
      if (current === generation.current) setError("Could not load media.");
    } finally {
      if (current === generation.current) {
        pending.current = false;
        setLoading(false);
      }
    }
  }, [workspaceId]);

  useEffect(() => {
    void refresh();
    return () => {
      generation.current++;
      pending.current = false;
    };
  }, [refresh]);

  async function loadMore() {
    const before = files.at(-1)?.id;
    if (!before || !hasMore || pending.current) return;
    const current = generation.current;
    pending.current = true;
    setLoading(true);
    setError("");
    try {
      const rows = await api.listMedia({ id: workspaceId, before });
      if (current !== generation.current) return;
      setFiles((existing) => {
        const ids = new Set(existing.map((file) => file.id));
        return [...existing, ...rows.filter((file) => !ids.has(file.id))];
      });
      setHasMore(rows.length === pageSize);
    } catch {
      if (current === generation.current) setError("Could not load more media.");
    } finally {
      if (current === generation.current) {
        pending.current = false;
        setLoading(false);
      }
    }
  }

  return { files, loading, hasMore, error, refresh, loadMore };
}
