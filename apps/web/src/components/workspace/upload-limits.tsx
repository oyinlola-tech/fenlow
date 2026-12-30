"use client";

import { useEffect, useState } from "react";
import { ResponseError } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { SensitiveVerification } from "./sensitive-verification";

export function UploadLimits({ workspaceId }: { workspaceId: string }) {
  const [files, setFiles] = useState("");
  const [bytes, setBytes] = useState("");
  const [ready, setReady] = useState(false);
  const [verify, setVerify] = useState(false);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    setReady(false);
    setError("");
    api
      .getUploadLimits({ id: workspaceId })
      .then((limits) => {
        if (!active) return;
        setFiles(limits.monthlyMaxFiles?.toString() ?? "");
        setBytes(limits.monthlyMaxBytes?.toString() ?? "");
        setReady(true);
      })
      .catch(() => {
        if (active) setError("Could not load upload limits.");
      });
    return () => {
      active = false;
    };
  }, [workspaceId]);

  async function save() {
    setError("");
    setMessage("");
    const limits = {
      monthlyMaxFiles: files ? Number(files) : null,
      monthlyMaxBytes: bytes ? Number(bytes) : null,
    };
    if (
      Object.values(limits).some(
        (value) => value !== null && (!Number.isSafeInteger(value) || value <= 0),
      )
    ) {
      setError("Enter positive whole numbers or leave the limits empty.");
      return;
    }
    setBusy(true);
    try {
      await api.setUploadLimits({ id: workspaceId, getUploadLimits200Response: limits });
      setVerify(false);
      setMessage("Upload limits saved.");
    } catch (error) {
      if (error instanceof ResponseError && error.response.status === 403) {
        const body = await error.response.json().catch(() => null);
        if (body?.error === "sensitive_verification_required") {
          setVerify(true);
          return;
        }
      }
      setError("Could not save upload limits.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <section className="console-record-section">
      <h2>Monthly upload limits</h2>
      <p className="console-muted">
        Optional limits apply to all upload reservations, including guest uploads, in UTC.
        Interrupted or canceled reservations count toward the month. Leave a field empty for no
        limit.
      </p>
      {error && <p role="alert">{error}</p>}
      {message && <p role="status">{message}</p>}
      {verify ? (
        <SensitiveVerification
          onCancel={() => setVerify(false)}
          onVerified={async () => {
            setVerify(false);
            await save();
          }}
        />
      ) : (
        <form
          className="console-form"
          onSubmit={(event) => {
            event.preventDefault();
            void save();
          }}
        >
          <label>
            Maximum files per month
            <input
              type="number"
              min="1"
              step="1"
              value={files}
              onChange={(e) => setFiles(e.target.value)}
            />
          </label>
          <label>
            Maximum bytes per month
            <input
              type="number"
              min="1"
              step="1"
              value={bytes}
              onChange={(e) => setBytes(e.target.value)}
            />
          </label>
          <button className="console-button" disabled={!ready || busy}>
            {busy ? "Saving…" : "Save limits"}
          </button>
        </form>
      )}
    </section>
  );
}
