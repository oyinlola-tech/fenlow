import { useEffect, useState } from "react";
import type { DefaultApi, SupportView } from "@fenlow/admin-api-client";
import { SupportNotes } from "./support-notes";

export function SupportBanner({
  view,
  api,
  permissions,
  onEnd,
}: {
  view: SupportView;
  api: DefaultApi;
  permissions: string[];
  onEnd: () => void;
}) {
  const [message, setMessage] = useState("");

  useEffect(() => {
    const remaining = view.expiresAt.getTime() - Date.now();
    const timer = window.setTimeout(onEnd, Math.max(0, remaining));
    return () => window.clearTimeout(timer);
  }, [view.expiresAt, onEnd]);

  async function end() {
    try {
      await api.endSupport({ id: view.id });
      onEnd();
    } catch {
      setMessage(
        "Unable to end access. The session will expire automatically.",
      );
    }
  }

  return (
    <>
      <aside className="support-banner" role="status">
        <strong>Support access · {view.workspaceName}</strong>
        <span>
          Restricted workspace metadata · Expires{" "}
          {view.expiresAt.toLocaleTimeString()}
        </span>
        <span>
          {view.members} members · Trial ends{" "}
          {view.trialEndsAt.toLocaleDateString()}
        </span>
        <button className="secondary" onClick={end}>
          End access
        </button>
        {message && <span>{message}</span>}
      </aside>
      <SupportNotes api={api} sessionId={view.id} permissions={permissions} />
    </>
  );
}
