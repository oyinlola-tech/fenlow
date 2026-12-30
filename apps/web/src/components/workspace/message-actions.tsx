"use client";

import { useState } from "react";

export function MessageActions({
  body,
  onMutate,
}: {
  body: string;
  onMutate: (body: string | null) => void;
}) {
  const [mode, setMode] = useState<"edit" | "delete" | null>(null);
  const [draft, setDraft] = useState(body);

  if (mode === "edit") {
    return (
      <form
        className="chat-message-actions"
        onSubmit={(event) => {
          event.preventDefault();
          if (!draft.trim()) return;
          onMutate(draft.trim());
          setMode(null);
        }}
      >
        <textarea
          aria-label="Edit message"
          value={draft}
          maxLength={4000}
          onChange={(event) => setDraft(event.target.value)}
        />
        <div>
          <button disabled={!draft.trim()}>Save</button>{" "}
          <button type="button" onClick={() => setMode(null)}>
            Cancel
          </button>
        </div>
      </form>
    );
  }

  if (mode === "delete") {
    return (
      <div className="chat-message-actions" role="group" aria-label="Confirm deletion">
        <p>Delete this message for everyone?</p>
        <button
          type="button"
          onClick={() => {
            onMutate(null);
            setMode(null);
          }}
        >
          Delete
        </button>
        <button type="button" onClick={() => setMode(null)}>
          Cancel
        </button>
      </div>
    );
  }

  return (
    <div className="chat-message-actions">
      <button
        type="button"
        onClick={() => {
          setDraft(body);
          setMode("edit");
        }}
      >
        Edit
      </button>
      <button type="button" onClick={() => setMode("delete")}>
        Delete
      </button>
    </div>
  );
}
