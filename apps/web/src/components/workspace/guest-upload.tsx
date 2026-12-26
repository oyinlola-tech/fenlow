"use client";

import { useRef, useState } from "react";
import { transferGuestFile } from "../../lib/media-transfer";
import { Logo } from "../logo";

export function GuestUpload({ token }: { token: string }) {
  const [progress, setProgress] = useState<number | null>(null);
  const [message, setMessage] = useState("");
  const [failed, setFailed] = useState(false);
  const controller = useRef<AbortController | null>(null);
  return (
    <div className="console-auth">
      <section className="console-auth-card">
        <Logo />
        <h1>Upload to Fenlow</h1>
        <form
          className="console-form"
          onSubmit={async (event) => {
            event.preventDefault();
            const form = event.currentTarget;
            const file = new FormData(form).get("file");
            if (!(file instanceof File) || controller.current) return;
            const abort = new AbortController();
            controller.current = abort;
            setProgress(0);
            setMessage("");
            setFailed(false);
            try {
              await transferGuestFile(token, file, abort.signal, setProgress);
              setMessage("Upload submitted for verification.");
              form.reset();
            } catch {
              setFailed(true);
              setMessage("Upload unavailable or interrupted. Select the same file to retry.");
            } finally {
              controller.current = null;
              setProgress(null);
            }
          }}
        >
          <label>
            Original file
            <input
              type="file"
              name="file"
              accept="image/jpeg,image/png,image/gif,image/webp,image/heic,video/mp4,video/quicktime"
              required
              disabled={progress !== null}
            />
          </label>
          <button className="console-button" disabled={progress !== null}>
            Upload or resume
          </button>
          {progress !== null && (
            <>
              <progress aria-label="Upload progress" max={100} value={progress} />
              <button type="button" onClick={() => controller.current?.abort()}>
                Pause
              </button>
            </>
          )}
        </form>
        {message && (
          <p
            className={`console-message${failed ? " is-error" : ""}`}
            role={failed ? "alert" : "status"}
          >
            {message}
          </p>
        )}
      </section>
    </div>
  );
}
