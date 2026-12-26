"use client";

import { fenlowFetch } from "../../lib/fenlow-fetch";

import { useState } from "react";
import { SensitiveVerification } from "./sensitive-verification";

export function BillingCheckout({
  workspaceId,
  purpose,
  country,
}: {
  workspaceId: string;
  purpose: "fixed" | "topup" | "subscription" | "subscription_portal";
  country: string;
}) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [verify, setVerify] = useState(false);

  async function checkout() {
    setBusy(true);
    setError("");
    try {
      const base = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
      const response = await fenlowFetch(
        `${base}/v1/workspaces/${encodeURIComponent(workspaceId)}/billing/checkout`,
        {
          method: "POST",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ purpose, country }),
        },
      );
      if (response.status === 403) {
        const body = await response.json().catch(() => null);
        if (body?.error === "sensitive_verification_required") {
          setVerify(true);
          setBusy(false);
          return;
        }
      }
      if (!response.ok) throw new Error("Checkout unavailable");
      const result = (await response.json()) as { url: string; sandbox: boolean };
      const url = new URL(result.url);
      if (
        url.protocol !== "https:" ||
        ![
          "checkout.bachs.io",
          "sandbox-checkout.bachs.io",
          ...(purpose === "subscription_portal" ? ["portal.bachs.io"] : []),
        ].includes(url.hostname)
      ) {
        throw new Error("Invalid checkout");
      }
      window.location.assign(url.toString());
    } catch {
      setError("Could not open checkout. Please try again.");
      setBusy(false);
    }
  }

  return (
    <div>
      {verify ? (
        <SensitiveVerification
          onCancel={() => setVerify(false)}
          onVerified={async () => {
            setVerify(false);
            await checkout();
          }}
        />
      ) : (
        <button
          className="console-button"
          disabled={busy || !country}
          onClick={() => void checkout()}
        >
          {busy
            ? "Opening checkout…"
            : purpose === "fixed"
              ? "Buy fixed capacity"
              : purpose === "subscription"
                ? "Continue monthly auto-renewal checkout"
                : purpose === "subscription_portal"
                  ? "Manage subscription"
                  : "Add prepaid balance"}
        </button>
      )}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
