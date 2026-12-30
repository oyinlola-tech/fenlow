import { useState, type FormEvent } from "react";
import type { StaffProof } from "@fenlow/admin-api-client";

export function ProofForm({
  onConfirm,
  children,
  disabled = false,
}: {
  onConfirm: (proof: StaffProof, data: FormData) => Promise<void>;
  children?: React.ReactNode;
  disabled?: boolean;
}) {
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    setBusy(true);
    setFailed(false);
    try {
      await onConfirm(
        {
          password: String(data.get("password")),
          code: String(data.get("code")),
          reason: String(data.get("reason")),
          confirmation: String(data.get("confirmation")),
        },
        data,
      );
      form.reset();
    } catch {
      setFailed(true);
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="admin-form" onSubmit={submit}>
      {children}
      <label>
        Current password
        <input
          name="password"
          type="password"
          autoComplete="current-password"
          required
        />
      </label>
      <label>
        Fresh MFA code
        <input
          name="code"
          inputMode="numeric"
          pattern="[0-9]{6}"
          autoComplete="one-time-code"
          required
        />
      </label>
      <label>
        Reason
        <textarea name="reason" minLength={10} maxLength={500} required />
      </label>
      <label>
        Type CONFIRM
        <input name="confirmation" pattern="CONFIRM" required />
      </label>
      <button disabled={busy || disabled}>Confirm action</button>
      {failed && (
        <p role="alert">Action failed. Review the details and try again.</p>
      )}
    </form>
  );
}
