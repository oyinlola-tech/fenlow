"use client";

import { useState } from "react";

export function BillingCheckout({ workspaceId, purpose }: { workspaceId: string; purpose: "fixed" | "topup" }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  async function checkout() {
    setBusy(true);
    setError("");
    try {
      const base = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
      const response = await fetch(`${base}/v1/workspaces/${encodeURIComponent(workspaceId)}/billing/checkout`, {
        method: "POST", credentials: "include", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ purpose }),
      });
      if (!response.ok) throw new Error("Checkout unavailable");
      const result = await response.json() as { url: string; sandbox: boolean };
      const url = new URL(result.url);
      if (url.protocol !== "https:" || !["checkout.bachs.io", "sandbox-checkout.bachs.io"].includes(url.hostname)) {
        throw new Error("Invalid checkout");
      }
      window.location.assign(url.toString());
    } catch {
      setError("Could not open checkout. Please try again.");
      setBusy(false);
    }
  }

  return <div>
    <button className="console-button" disabled={busy} onClick={() => void checkout()}>
      {busy ? "Opening checkout…" : purpose === "fixed" ? "Buy fixed capacity" : "Add prepaid balance"}
    </button>
    {error && <p role="alert">{error}</p>}
  </div>;
}
