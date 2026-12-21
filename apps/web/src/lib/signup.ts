import { fenlowFetch } from "./fenlow-fetch";
export async function registerAccount(input: {
  email: string;
  name: string;
  password: string;
  turnstileToken: string;
}) {
  const response = await fenlowFetch(
    `${process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080"}/v1/auth/register`,
    {
      method: "POST",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(input),
    },
  );
  if (!response.ok)
    throw new Error("Signup failed. Check your details and complete verification again.");
}
