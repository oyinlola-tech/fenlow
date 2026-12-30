"use client";

import { useEffect, useState } from "react";
import {
  enableBrowserPush,
  notificationRequest,
  removeBrowserPush,
} from "../../lib/notification-settings";

export function NotificationSettings() {
  const [settings, setSettings] = useState<{
    email: boolean;
    push: boolean;
    publicKey: string;
  } | null>(null);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    notificationRequest("/notification-settings")
      .then(setSettings)
      .catch(() => setMessage("Sign in to manage notification settings."));
  }, []);

  async function update(email: boolean, push: boolean) {
    if (!settings) return;
    setBusy(true);
    try {
      await notificationRequest("/notification-settings", { email, push });
      setSettings({ ...settings, email, push });
      setMessage("Preferences saved.");
    } catch {
      setMessage("Could not save preferences.");
    } finally {
      setBusy(false);
    }
  }

  async function device(enable: boolean) {
    if (!settings) return;
    setBusy(true);
    try {
      if (enable) await enableBrowserPush(settings.publicKey);
      else await removeBrowserPush();
      setMessage(
        enable ? "Browser push enabled on this device." : "Browser push removed from this device.",
      );
    } catch (error) {
      setMessage(error instanceof Error ? error.message : "Could not update browser push.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="notification-settings">
      <h2>Notifications</h2>
      {settings && (
        <>
          <label>
            <input
              type="checkbox"
              checked={settings.email}
              disabled={busy}
              onChange={(event) => void update(event.target.checked, settings.push)}
            />{" "}
            Email for messages still unread after the configured delay
          </label>
          <label>
            <input
              type="checkbox"
              checked={settings.push}
              disabled={busy}
              onChange={(event) => void update(settings.email, event.target.checked)}
            />{" "}
            Browser push for unread messages
          </label>
          <div className="notification-actions">
            <button
              className="console-button"
              disabled={busy || !settings.publicKey}
              onClick={() => void device(true)}
            >
              Enable on this browser
            </button>
            <button className="console-button" disabled={busy} onClick={() => void device(false)}>
              Remove from this browser
            </button>
          </div>
          {!settings.publicKey && <p>Browser push has not been configured for this server.</p>}
        </>
      )}
      {message && <p role="status">{message}</p>}
    </section>
  );
}
