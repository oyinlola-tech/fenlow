"use client";

import { useState } from "react";
import type { MediaFile } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { Logo } from "../logo";

export function SharedDelivery({ token }: { token: string }) {
  const [password, setPassword] = useState("");
  const [files, setFiles] = useState<MediaFile[] | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function access() {
    setBusy(true);
    setError("");
    try {
      setFiles(await api.accessShare({ token, sharePassword: { password } }));
    } catch {
      setError("This link is unavailable or the password is incorrect.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="console-auth">
      <section className="console-auth-card">
        <Logo />
        <h1>Shared delivery</h1>
        {files === null ? (
          <form
            className="console-form"
            onSubmit={(event) => {
              event.preventDefault();
              void access();
            }}
          >
            <label>
              Password, if required
              <input
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                maxLength={128}
              />
            </label>
            <button className="console-button" disabled={busy}>
              Open delivery
            </button>
          </form>
        ) : (
          <div className="console-record-list">
            {!files.length && (
              <p className="console-muted">No files are available in this delivery.</p>
            )}
            {files.map((file) => (
              <div className="console-record" key={file.id}>
                <strong>{file.filename}</strong>
                <button
                  className="console-button"
                  disabled={busy}
                  onClick={async () => {
                    setBusy(true);
                    setError("");
                    try {
                      const result = await api.downloadSharedFile({
                        token,
                        file: file.id,
                        sharePassword: { password },
                      });
                      window.location.assign(result.url);
                    } catch {
                      setError("Download is unavailable.");
                    } finally {
                      setBusy(false);
                    }
                  }}
                >
                  Download
                </button>
              </div>
            ))}
          </div>
        )}
        {error && (
          <p className="console-message is-error" role="alert">
            {error}
          </p>
        )}
      </section>
    </div>
  );
}
