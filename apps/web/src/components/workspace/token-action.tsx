"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { AuthBrand } from "./auth-brand";
import { SignupChallenge } from "./turnstile";
import { fenlowFetch } from "../../lib/fenlow-fetch";
import { api } from "../../lib/api-client";
import { EmailCodeVerification } from "./email-code-verification";

export function TokenAction({ kind }: { kind: "verify" | "invite" }) {
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [challenge, setChallenge] = useState("");
  const [resetChallenge, setResetChallenge] = useState(0);
  const [hasToken, setHasToken] = useState(false);
  useEffect(() => {
    setHasToken(Boolean(new URLSearchParams(window.location.search).get("token")));
  }, []);
  return (
    <div className="console-auth">
      <AuthBrand />
      <section className="console-auth-card">
        <p className="console-kicker">Fenlow</p>
        <h1>{kind === "verify" ? "Verify email" : "Accept invitation"}</h1>
        {kind === "verify" && !hasToken && (
          <>
            <p className="console-muted">Enter the six-digit code sent to your email address.</p>
            <EmailCodeVerification />
          </>
        )}
        {(kind === "invite" || hasToken) && (
          <form
            className="console-form"
            onSubmit={async (event) => {
              event.preventDefault();
              setBusy(true);
              const token = new URLSearchParams(window.location.search).get("token") ?? "";
              if (!token) {
                setMessage("This link is missing its token.");
                setBusy(false);
                return;
              }
              try {
                if (kind === "verify") {
                  const response = await fenlowFetch(
                    `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/verify`,
                    {
                      method: "POST",
                      headers: { "Content-Type": "application/json" },
                      body: JSON.stringify({ token, turnstileToken: challenge }),
                    },
                  );
                  if (!response.ok) throw new Error();
                } else await api.acceptInvitation({ tokenRequest: { token } });
                setMessage("Completed successfully.");
                window.history.replaceState(null, "", window.location.pathname);
              } catch {
                setMessage("This link is invalid or expired. For invitations, sign in first.");
              } finally {
                setBusy(false);
                setChallenge("");
                setResetChallenge((value) => value + 1);
              }
            }}
          >
            {kind === "verify" && (
              <SignupChallenge
                onToken={setChallenge}
                reset={resetChallenge}
                action="web_email_verification"
              />
            )}
            <button className="console-button" disabled={busy || (kind === "verify" && !challenge)}>
              {kind === "verify" ? "Verify email" : "Join workspace"}
            </button>
            {message && <p role="status">{message}</p>}
            <Link href="/workspace">Go to workspace</Link>
          </form>
        )}
      </section>
    </div>
  );
}
