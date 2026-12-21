"use client";

import { fenlowFetch } from "../../lib/fenlow-fetch";

import { useState } from "react";
import { performPasskey } from "../../lib/passkeys";

const base = `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/security`;

export function SensitiveVerification({
  onVerified,
  onCancel,
}: {
  onVerified: () => Promise<void>;
  onCancel: () => void;
}) {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function verify(data: FormData) {
    setBusy(true);
    setError("");
    try {
      const status = await fenlowFetch(base, { credentials: "include", cache: "no-store" });
      if (!status.ok) throw new Error();
      const security = (await status.json()) as { passkeyEnabled: boolean };
      if (security.passkeyEnabled) {
        await performPasskey("stepup", {});
      } else {
        const response = await fenlowFetch(base + "/verify-sensitive", {
          method: "POST",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ password: data.get("password"), code: data.get("code") }),
        });
        if (!response.ok) throw new Error();
      }
      await onVerified();
    } catch {
      setError("Identity verification failed. Check your credentials or passkey and try again.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <form
      className="console-form"
      onSubmit={(event) => {
        event.preventDefault();
        void verify(new FormData(event.currentTarget));
      }}
    >
      <h3>Confirm your identity</h3>
      <p>
        Verify with your passkey if enrolled. Otherwise enter your password and authenticator code
        if enabled.
      </p>
      <label>
        Password
        <input name="password" type="password" autoComplete="current-password" />
      </label>
      <label>
        Authenticator code, if enabled
        <input name="code" inputMode="numeric" autoComplete="one-time-code" />
      </label>
      <button className="console-button is-primary" disabled={busy}>
        Verify identity
      </button>
      <button className="console-button" type="button" onClick={onCancel}>
        Cancel
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}
