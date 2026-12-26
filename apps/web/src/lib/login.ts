import { fenlowFetch } from "./fenlow-fetch";
import type { PasskeyLoginChallenge } from "./passkeys";
export class LoginChallengeRequired extends Error {}
export class LoginMFARequired extends Error {}
export class LoginPasskeyRequired extends Error {
  constructor(public readonly assertion: PasskeyLoginChallenge) {
    super("Passkey verification required.");
  }
}

export async function signIn(
  email: string,
  password: string,
  turnstileToken?: string,
  code?: string,
) {
  const response = await fenlowFetch(
    `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/login`,
    {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        email,
        password,
        code,
        ...(turnstileToken ? { turnstileToken } : {}),
      }),
    },
  );
  if (response.status === 403) {
    const body = await response.json().catch(() => null);
    if (body?.error === "challenge_required") throw new LoginChallengeRequired();
    if (body?.error === "mfa_required") throw new LoginMFARequired();
    if (body?.error === "passkey_required" && body.options && body.challenge)
      throw new LoginPasskeyRequired(body);
  }
  if (!response.ok) throw new Error("Sign in failed. Check your credentials and verification.");
}
