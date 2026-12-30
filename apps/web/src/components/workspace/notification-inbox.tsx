"use client";

import { useState } from "react";
import { useNotificationSocket } from "../../lib/use-notification-socket";
import {
  notificationInbox,
  readNotification,
  type MessageNotification,
} from "../../lib/message-notifications";

export function NotificationInbox({
  workspace,
  onOpen,
}: {
  workspace: string;
  onOpen: (conversation: string) => void;
}) {
  const [open, setOpen] = useState(false);
  const [items, setItems] = useState<MessageNotification[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [loaded, setLoaded] = useState(false);

  async function load(before?: string) {
    setBusy(true);
    setError("");
    try {
      const rows = await notificationInbox(workspace, before);
      setItems((old) =>
        before ? [...old, ...rows.filter((row) => !old.some((item) => item.id === row.id))] : rows,
      );
      setLoaded(true);
    } catch {
      setError("Could not load notifications.");
    } finally {
      setBusy(false);
    }
  }

  useNotificationSocket(workspace, () => {
    void notificationInbox(workspace)
      .then((rows) => {
        setItems(rows);
        setLoaded(true);
      })
      .catch(() => setError("Could not refresh notifications."));
  });

  async function visit(item: MessageNotification) {
    setBusy(true);
    setError("");
    try {
      await readNotification(workspace, item.id);
      setItems((old) =>
        old.map((entry) => (entry.id === item.id ? { ...entry, read: true } : entry)),
      );
      setOpen(false);
      onOpen(item.conversationId);
    } catch {
      setError("Could not open this notification.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="notification-inbox">
      <button
        type="button"
        className="console-button"
        aria-expanded={open}
        onClick={() => {
          setOpen(!open);
          if (!open) void load();
        }}
      >
        Notifications{" "}
        {items.some((item) => !item.read) && (
          <span className="notification-dot" aria-label="Unread notifications" />
        )}
      </button>
      {open && (
        <section className="notification-panel" aria-label="Message notifications">
          <div className="console-section-heading">
            <h2>Notifications</h2>
            <button type="button" disabled={busy} onClick={() => void load()}>
              Refresh
            </button>
          </div>
          {busy && <p role="status">Loading…</p>}
          {error && <p role="alert">{error}</p>}
          {loaded && !items.length && <p>No message notifications.</p>}
          <ul>
            {items.map((item) => (
              <li key={item.id}>
                <button type="button" disabled={busy} onClick={() => void visit(item)}>
                  <strong>{item.conversationName}</strong>
                  <span>
                    {item.read ? "Message read" : "New message"} ·{" "}
                    {new Date(item.createdAt).toLocaleString()}
                  </span>
                </button>
              </li>
            ))}
          </ul>
          {items.length >= 50 && (
            <button
              type="button"
              disabled={busy}
              onClick={() => void load(items[items.length - 1].id)}
            >
              Load older
            </button>
          )}
        </section>
      )}
    </div>
  );
}
