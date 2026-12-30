"use client";

import { useEffect, useRef, useState } from "react";

export function PasswordFields({
  registering = false,
  reset = false,
  name = "password",
}: {
  registering?: boolean;
  reset?: boolean;
  name?: string;
}) {
  const [password, setPassword] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [visible, setVisible] = useState(false);
  const confirmationInput = useRef<HTMLInputElement>(null);
  useEffect(() => {
    confirmationInput.current?.setCustomValidity(
      confirmation && confirmation !== password ? "Passwords do not match." : "",
    );
  }, [password, confirmation]);
  const score = [
    password.length >= 12,
    password.length >= 16,
    /[a-z]/.test(password) && /[A-Z]/.test(password),
    /[0-9]/.test(password) || /[^a-zA-Z0-9]/.test(password),
  ].filter(Boolean).length;
  const strong = registering || reset;

  return (
    <>
      <div className="password-field">
        <label>
          {reset ? "New password" : "Password"}
          <input
            name={name}
            type={visible ? "text" : "password"}
            autoComplete={strong ? "new-password" : "current-password"}
            minLength={strong ? 12 : undefined}
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            required
          />
        </label>
        <button
          type="button"
          className="password-toggle"
          onClick={() => setVisible(!visible)}
          aria-label={visible ? "Hide passwords" : "Show passwords"}
          aria-pressed={visible}
        >
          {visible ? "Hide" : "Show"}
        </button>
      </div>
      {strong && (
        <>
          <div className="password-strength" aria-live="polite">
            <span>
              Password strength{" "}
              {password
                ? ["Very weak", "Weak", "Fair", "Good", "Strong"][score]
                : "· At least 12 characters"}
            </span>
            <div className="strength-bars" aria-hidden="true">
              {[1, 2, 3, 4].map((part) => (
                <i key={part} data-filled={part <= score} />
              ))}
            </div>
          </div>
          <label>
            Confirm password
            <input
              ref={confirmationInput}
              name="confirmPassword"
              type={visible ? "text" : "password"}
              autoComplete="new-password"
              value={confirmation}
              onChange={(event) => {
                const input = event.currentTarget;
                input.setCustomValidity(input.value === password ? "" : "Passwords do not match.");
                setConfirmation(input.value);
              }}
              required
            />
          </label>
          {confirmation && confirmation !== password && (
            <span className="password-mismatch" role="status">
              Passwords do not match.
            </span>
          )}
        </>
      )}
    </>
  );
}
