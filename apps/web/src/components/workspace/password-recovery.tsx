"use client";

import { fenlowFetch } from "../../lib/fenlow-fetch";

import Link from "next/link";
import { useState } from "react";
import { AuthBrand } from "./auth-brand";
import { SignupChallenge } from "./turnstile";
import { PasswordFields } from "./password-fields";

export function PasswordRecovery({
  reset = false,
  verification = false,
}: {
  reset?: boolean;
  verification?: boolean;
}) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [challenge, setChallenge] = useState("");
  const [resetChallenge, setResetChallenge] = useState(0);

  return (
    <div className="console-auth">
      <AuthBrand />
      <section className="console-auth-card">
        <p className="console-kicker">Fenlow workspace</p>
        <h1>
          {verification ? "Resend verification" : reset ? "Reset password" : "Forgot password"}
        </h1>
        <p className="console-muted">
          {verification
            ? "Enter the email address used to create your account."
            : reset
              ? "Choose a new password for your account."
              : "Enter your email to request a reset link."}
        </p>
        <form
          className="console-form"
          onSubmit={async (event) => {
            event.preventDefault();
            const data = new FormData(event.currentTarget);
            const token = new URLSearchParams(window.location.search).get("token") ?? "";
            setBusy(true);
            setMessage("");
            try {
              const response = await fenlowFetch(
                `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/${verification ? "verification/resend" : reset ? "password/reset" : "password/forgot"}`,
                {
                  method: "POST",
                  headers: { "Content-Type": "application/json" },
                  body: JSON.stringify(
                    reset
                      ? { token, password: data.get("password"), turnstileToken: challenge }
                      : { email: data.get("email"), turnstileToken: challenge },
                  ),
                },
              );
              if (!response.ok) throw new Error();
              setMessage(
                verification
                  ? "If verification is needed, an email has been sent. Check your spam or junk folder too."
                  : reset
                    ? "Password updated. You can sign in now."
                    : "If an eligible account exists, a reset link has been sent. Check your spam or junk folder too.",
              );
              if (reset) window.history.replaceState(null, "", window.location.pathname);
            } catch {
              setMessage(
                "Could not complete the request. Check your details or request a new link.",
              );
            } finally {
              setBusy(false);
              setChallenge("");
              setResetChallenge((value) => value + 1);
            }
          }}
        >
          {reset && !verification ? (
            <PasswordFields reset />
          ) : (
            <label>
              Email address
              <input name="email" type="email" autoComplete="email" required />
            </label>
          )}
          <SignupChallenge
            onToken={setChallenge}
            reset={resetChallenge}
            action={verification ? "web_resend_verification" : "web_password_recovery"}
          />
          <button className="console-button is-primary" disabled={busy || !challenge}>
            {verification
              ? "Send verification email"
              : reset
                ? "Update password"
                : "Send reset link"}
          </button>
          {message && <p role="status">{message}</p>}
          <Link className="console-text-button" href="/login">
            Back to sign in
          </Link>
        </form>
      </section>
    </div>
  );
}
