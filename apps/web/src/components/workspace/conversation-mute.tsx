"use client";

import { useEffect, useState } from "react";
import { conversationMuted, setConversationMuted } from "../../lib/message-notifications";

export function ConversationMute({
  workspace,
  conversation,
}: {
  workspace: string;
  conversation: string;
}) {
  const [muted, setMuted] = useState<boolean | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    let active = true;
    conversationMuted(workspace, conversation)
      .then((value) => {
        if (active) setMuted(value.muted);
      })
      .catch(() => {
        if (active) setError("Could not load notification preferences.");
      });
    return () => {
      active = false;
    };
  }, [workspace, conversation]);

  return (
    <div>
      <button
        type="button"
        className="console-button"
        disabled={muted === null || busy}
        onClick={async () => {
          if (muted === null) return;
          setBusy(true);
          setError("");
          try {
            await setConversationMuted(workspace, conversation, !muted);
            setMuted(!muted);
          } catch {
            setError("Could not update notification preferences.");
          } finally {
            setBusy(false);
          }
        }}
      >
        {muted ? "Unmute notifications" : "Mute notifications"}
      </button>
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
