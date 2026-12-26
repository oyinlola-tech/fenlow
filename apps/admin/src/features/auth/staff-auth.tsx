import { useState, type FormEvent } from "react";
import { createStaffApi } from "../../shared/api";
import type { StaffSession } from "../../shared/session";

export function StaffAuth({
  onSession,
}: {
  onSession: (session: StaffSession) => void;
}) {
  const [enrolling, setEnrolling] = useState(false);
  const [secret, setSecret] = useState("");
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setBusy(true);
    setMessage("");
    try {
      const api = createStaffApi();
      if (!enrolling) {
        const result = await api.staffLogin({
          staffLoginRequest: {
            email: String(data.get("email")),
            password: String(data.get("password")),
            code: String(data.get("code")),
          },
        });
        onSession(result);
      } else {
        const request = {
          token: String(data.get("token")),
          password: String(data.get("password")),
          code: String(data.get("code") ?? ""),
        };
        if (!secret) {
          const result = await api.beginStaffEnrollment({
            staffEnrollmentRequest: request,
          });
          setSecret(result.secret);
        } else {
          await api.completeStaffEnrollment({
            staffEnrollmentRequest: request,
          });
          setSecret("");
          setEnrolling(false);
          setMessage("Enrollment complete. Sign in with a new MFA code.");
        }
      }
    } catch {
      setMessage(
        "Request failed. Check your credentials, MFA code and API configuration.",
      );
    } finally {
      setBusy(false);
    }
  }

  function switchMode() {
    setEnrolling(!enrolling);
    setSecret("");
    setMessage("");
  }

  return (
    <div className="staff-auth-layout">
      <aside className="staff-auth-brand">
        <div className="staff-auth-art" aria-hidden="true">
          <div className="staff-auth-sheet staff-auth-sheet-back" />
          <div className="staff-auth-sheet staff-auth-sheet-front">
            <div className="staff-auth-art-image" />
            <div className="staff-auth-art-lines">
              <i />
              <i />
            </div>
          </div>
        </div>
        <div>
          <h2>Fenlow operations</h2>
          <p>Secure access to workspace support and platform operations.</p>
        </div>
      </aside>
      <main className="auth-panel">
        <p className="eyebrow">Fenlow Admin</p>
        <h1>{enrolling ? "Staff enrollment" : "Staff sign in"}</h1>
        <p>Internal operations access requires an enrolled authenticator.</p>
        <form key={String(enrolling)} className="admin-form" onSubmit={submit}>
          {enrolling ? (
            <label>
              Invitation token
              <input name="token" autoComplete="off" required />
            </label>
          ) : (
            <label>
              Email
              <input
                name="email"
                type="email"
                autoComplete="username"
                required
              />
            </label>
          )}
          <label>
            Password
            <input
              name="password"
              type="password"
              autoComplete="current-password"
              required
            />
          </label>
          {secret && (
            <p className="secret">
              Add this secret to your authenticator <strong>{secret}</strong>
            </p>
          )}
          {(!enrolling || secret) && (
            <label>
              MFA code
              <input
                name="code"
                inputMode="numeric"
                pattern="[0-9]{6}"
                autoComplete="one-time-code"
                required
              />
            </label>
          )}
          <button disabled={busy}>
            {enrolling
              ? secret
                ? "Complete enrollment"
                : "Reveal enrollment secret"
              : "Sign in"}
          </button>
        </form>
        {message && <p role="status">{message}</p>}
        <button className="secondary" onClick={switchMode}>
          {enrolling ? "Back to sign in" : "Enroll with invitation"}
        </button>
      </main>
    </div>
  );
}
