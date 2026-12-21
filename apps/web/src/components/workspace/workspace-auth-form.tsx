"use client";

import { useState } from "react";
import Link from "next/link";
import { AuthBrand } from "./auth-brand";
import { SignupChallenge } from "./turnstile";
import { PasswordFields } from "./password-fields";
import { registerAccount } from "../../lib/signup";
import { LoginChallengeRequired, LoginMFARequired, LoginPasskeyRequired, signIn } from "../../lib/login";
import { completePasskeyLogin } from "../../lib/passkeys";

export function WorkspaceAuthForm({ mode, authOnly, busy, message, run, refresh }: {
  mode: "login" | "register";
  authOnly: boolean;
  busy: boolean;
  message: string;
  run: (action: () => Promise<void>) => Promise<void>;
  refresh: () => Promise<void>;
}) {
  const [challenge, setChallenge] = useState("");
  const [challengeReset, setChallengeReset] = useState(0);
  const [mfaRequired, setMfaRequired] = useState(false);
  return (
        <div className="console-auth">
          <AuthBrand />
          <section className="console-auth-card">
            <p className="console-kicker">Fenlow workspace</p>
            <h1>{mode === "login" ? "Welcome back" : "Create an account"}</h1>
            <p className="console-muted">
              {mode === "login"
                ? "Sign in to your Fenlow workspace."
                : "Create your Fenlow account."}
            </p>
            <form
              className="console-form"
              onSubmit={(event) => {
                event.preventDefault();
                const data = new FormData(event.currentTarget);
                void run(async () => {
                  const email = String(data.get("email"));
                  const password = String(data.get("password"));
                  if (mode === "register") {
                    try {
                      await registerAccount({
                        email,
                        password,
                        name: String(data.get("name")),
                        turnstileToken: challenge,
                      });
                    } finally {
                      setChallenge("");
                      setChallengeReset((value) => value + 1);
                    }
                    try {
                      sessionStorage.setItem("fenlow-verification-email", email);
                    } catch {}
                    window.location.assign("/verify-email");
                  } else {
                    try {
                      await signIn(email, password, challenge, String(data.get("code") ?? ""));
                      setMfaRequired(false);
                      if (authOnly) {
                        window.location.assign("/workspace");
                        return;
                      }
                      await refresh();
                    } catch (error) {
                      if (error instanceof LoginPasskeyRequired) {
                        await completePasskeyLogin(error.assertion);
                        setMfaRequired(false);
                        if (authOnly) {
                          window.location.assign("/workspace");
                          return;
                        }
                        await refresh();
                        return;
                      }
                      if (error instanceof LoginMFARequired) {
                        setMfaRequired(true);
                        throw new Error("Enter the code from your authenticator app to continue.");
                      }
                      if (error instanceof LoginChallengeRequired) {
                        throw new Error("Complete the verification challenge to sign in.");
                      }
                      throw error;
                    } finally {
                      setChallenge("");
                      setChallengeReset((value) => value + 1);
                    }
                  }
                });
              }}
            >
              {mode === "register" && (
                <label>
                  Name
                  <input name="name" required minLength={2} />
                </label>
              )}
              <label>
                Email
                <input name="email" type="email" autoComplete="email" required />
              </label>
              <PasswordFields registering={mode === "register"} />
              {mode === "login" && mfaRequired && (
                <label>
                  Authenticator code
                  <input
                    name="code"
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    pattern="[0-9]{6}"
                    maxLength={6}
                    required
                    autoFocus
                  />
                </label>
              )}
              <SignupChallenge
                onToken={setChallenge}
                reset={challengeReset}
                action={mode === "register" ? "web_signup" : "web_login"}
              />
              <button className="console-button is-primary" disabled={busy || !challenge}>
                {mode === "login" ? "Sign in" : "Register"}
              </button>
            </form>
            {mode === "login" && (
              <nav className="auth-recovery-links" aria-label="Account recovery">
                <Link className="console-text-button" href="/forgot-password">
                  Forgot password?
                </Link>
              </nav>
            )}
            <div className="auth-switch">
              <Link
                className="console-text-button"
                href={mode === "login" ? "/register" : "/login"}
              >
                {mode === "login" ? "Create an account" : "Back to sign in"}
              </Link>
            </div>
            {message && (
              <p className="console-message is-error" role="status">
                {message}
              </p>
            )}
          </section>
        </div>
  );
}
