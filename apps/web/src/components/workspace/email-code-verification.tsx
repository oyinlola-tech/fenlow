"use client";

import { fenlowFetch } from "../../lib/fenlow-fetch";

import { SignupChallenge } from "./turnstile";
import Link from "next/link";
import { useEffect, useState } from "react";

export function EmailCodeVerification() {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [challenge, setChallenge] = useState("");
  const [resetChallenge, setResetChallenge] = useState(0);
  const [email, setEmail] = useState("");
  const [requested, setRequested] = useState(false);
  useEffect(() => {
    try {
      const address = sessionStorage.getItem("fenlow-verification-email") ?? "";
      setEmail(address);
      setRequested(Boolean(address));
      sessionStorage.removeItem("fenlow-verification-email");
    } catch {}
  }, []);

  return (
    <form
      className="console-form"
      onSubmit={async (event) => {
        event.preventDefault();
        const data = new FormData(event.currentTarget);
        setBusy(true);
        setMessage("");
        try {
          const response = await fenlowFetch(
            `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/verify-code`,
            {
              method: "POST",
              headers: { "Content-Type": "application/json" },
              body: JSON.stringify({
                email: data.get("email"),
                code: data.get("code"),
                turnstileToken: challenge,
              }),
            },
          );
          if (!response.ok) throw new Error();
          setMessage("Email verified. You can sign in now.");
        } catch {
          setMessage("The code could not be verified. Request a new email if it has expired.");
        } finally {
          setBusy(false);
          setChallenge("");
          setResetChallenge((value) => value + 1);
        }
      }}
    >
      {requested && (
        <p role="status">
          Verification email requested for {email}. It may take a few minutes to arrive. Check your
          spam or junk folder if you cannot find it.
        </p>
      )}
      <label>
        Email address
        <input
          type="email"
          name="email"
          autoComplete="email"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          required
        />
      </label>
      <label>
        Verification code
        <input
          name="code"
          inputMode="numeric"
          autoComplete="one-time-code"
          pattern="[0-9]{6}"
          maxLength={6}
          required
        />
      </label>
      <SignupChallenge
        onToken={setChallenge}
        reset={resetChallenge}
        action="web_email_verification"
      />
      <button className="console-button is-primary" disabled={busy || !challenge}>
        Verify email
      </button>
      {message && <p role="status">{message}</p>}
      <Link className="console-text-button" href="/resend-verification">
        Request a new code
      </Link>
      <Link className="console-text-button" href="/login">
        Back to sign in
      </Link>
    </form>
  );
}
