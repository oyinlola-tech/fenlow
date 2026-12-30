"use client";

import { fenlowFetch } from "../../lib/fenlow-fetch";

import Link from "next/link";
import { useEffect, useState } from "react";
import { performPasskey } from "../../lib/passkeys";
import { PasswordFields } from "./password-fields";

const endpoint = `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/security`;

async function request(path: string, body?: Record<string, string>) {
  const response = await fenlowFetch(endpoint + path, {
    method: body ? "POST" : "GET",
    credentials: "include",
    headers: body ? { "Content-Type": "application/json" } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!response.ok) throw new Error("Request failed");
  return response.status === 204 ? {} : response.json();
}

export function AccountSecurity() {
  const [enabled, setEnabled] = useState<boolean | null>(null);
  const [passkey, setPasskey] = useState(false);
  const [secret, setSecret] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    request("")
      .then((data) => {
        setEnabled(data.authenticatorEnabled);
        setPasskey(data.passkeyEnabled);
      })
      .catch(() => setMessage("Sign in to manage account security, or check your connection."));
  }, []);

  async function passkeyAction(mode: "register" | "remove", data: FormData) {
    setBusy(true);
    setMessage("");
    try {
      await performPasskey(
        mode,
        Object.fromEntries(Array.from(data.entries(), ([key, value]) => [key, String(value)])),
      );
      setEnabled(null);
      setSecret("");
      setMessage("Passkey settings updated. Sign in again to continue.");
    } catch {
      setMessage("Could not complete the passkey request. Check your details and try again.");
    } finally {
      setBusy(false);
    }
  }

  async function submit(path: string, data: FormData) {
    setBusy(true);
    setMessage("");
    try {
      const payload = Object.fromEntries(
        Array.from(data.entries(), ([key, value]) => [key, String(value)]),
      );
      delete payload.confirmPassword;
      if (passkey && (path === "/authenticator/begin" || path === "/authenticator/disable")) {
        const result = await performPasskey("stepup", {});
        payload.proof = result.proof;
      }
      const result = await request(path, payload);
      if (path.endsWith("/begin")) {
        setSecret(new URL(result.uri).searchParams.get("secret") ?? "");
      } else {
        setSecret("");
        setEnabled(null);
        setMessage("Security settings updated. Sign in again to continue.");
      }
    } catch {
      setMessage("Could not complete the request. Check your password and code.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="account-security">
      <h1>Account security</h1>
      <p>Manage your password and authenticator app.</p>
      {message && <p role="status">{message}</p>}
      {enabled !== null && (
        <section>
          <h2>Authenticator app</h2>
          <p>{enabled ? "Enabled" : "Add Fenlow to Google Authenticator or another TOTP app."}</p>
          {secret && (
            <p>
              Enter this setup key in your authenticator app{" "}
              <code className="auth-setup-key">{secret}</code>
            </p>
          )}
          <form
            className="console-form"
            onSubmit={(event) => {
              event.preventDefault();
              void submit(
                enabled
                  ? "/authenticator/disable"
                  : secret
                    ? "/authenticator/confirm"
                    : "/authenticator/begin",
                new FormData(event.currentTarget),
              );
            }}
          >
            {(!secret || enabled) && (
              <label>
                Current password
                <input name="password" type="password" autoComplete="current-password" required />
              </label>
            )}
            {(secret || (enabled && !passkey)) && (
              <label>
                Authenticator code
                <input
                  name="code"
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  pattern="[0-9]{6}"
                  maxLength={6}
                  required
                />
              </label>
            )}
            <button className="console-button is-primary" disabled={busy}>
              {enabled
                ? "Disable authenticator"
                : secret
                  ? "Confirm authenticator"
                  : "Set up authenticator"}
            </button>
          </form>
        </section>
      )}
      {enabled !== null && (
        <section>
          <h2>Passkey</h2>
          <p>
            {passkey
              ? "A passkey is registered to your account."
              : "Use your device or password manager to sign in securely."}
          </p>
          <form
            className="console-form"
            onSubmit={(event) => {
              event.preventDefault();
              void passkeyAction(
                passkey ? "remove" : "register",
                new FormData(event.currentTarget),
              );
            }}
          >
            {!passkey && (
              <label>
                Current password
                <input name="password" type="password" autoComplete="current-password" required />
              </label>
            )}
            {!passkey && enabled && (
              <label>
                Authenticator code
                <input
                  name="code"
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  pattern="[0-9]{6}"
                  maxLength={6}
                  required
                />
              </label>
            )}
            <button className="console-button" disabled={busy}>
              {passkey ? "Remove passkey" : "Add passkey"}
            </button>
          </form>
        </section>
      )}
      {enabled !== null && (
        <section>
          <h2>Change password</h2>
          <form
            className="console-form"
            onSubmit={async (event) => {
              event.preventDefault();
              const data = new FormData(event.currentTarget);
              if (passkey) {
                setBusy(true);
                try {
                  const result = await performPasskey("stepup", {});
                  data.set("proof", result.proof);
                } catch {
                  setMessage("Passkey verification was cancelled or failed.");
                  setBusy(false);
                  return;
                }
                setBusy(false);
              }
              void submit("/password", data);
            }}
          >
            <label>
              Current password
              <input name="password" type="password" autoComplete="current-password" required />
            </label>
            <PasswordFields reset name="nextPassword" />
            {enabled && !passkey && (
              <label>
                Authenticator code
                <input
                  name="code"
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  pattern="[0-9]{6}"
                  maxLength={6}
                  required
                />
              </label>
            )}
            <button className="console-button is-primary" disabled={busy}>
              Change password
            </button>
          </form>
        </section>
      )}
      <Link className="console-text-button" href="/workspace">
        Back to sign in or workspace
      </Link>
    </main>
  );
}
