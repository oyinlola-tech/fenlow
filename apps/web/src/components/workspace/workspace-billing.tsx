"use client";

import { useEffect, useState } from "react";
import { workspaceRequest } from "../../lib/workspace-http";
import { BillingCheckout } from "./billing-checkout";
import { formatBytes } from "./workspace-home";

type Billing = {
  enabled: boolean; mode: string; currency: string; fixedBytes: number; balanceMinor: number;
  monthlyCapMinor: number; paidUntil?: string; trialUntil?: string; invoices: { periodStart: string; amountMinor: number; currency: string }[];
};

export function WorkspaceBilling({ workspaceId, owner }: { workspaceId: string; owner: boolean }) {
  const [data, setData] = useState<Billing | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let active = true;
    if (owner) workspaceRequest<Billing>(workspaceId, "billing").then((result) => { if (active) setData(result); })
      .catch((err: Error) => { if (active) setError(err.message); });
    return () => { active = false; };
  }, [workspaceId, owner]);
  const money = (amount: number, currency: string) => new Intl.NumberFormat(undefined, { style: "currency", currency }).format(amount / 100);
  if (!owner) return <p>Billing information is available to the workspace owner.</p>;
  if (error) return <p role="alert">{error}</p>;
  if (!data) return <p role="status">Loading billing…</p>;
  return <div className="console-overview">
    <section className="console-record-section"><h2>Billing overview</h2>
      <div className="console-record"><span>Mode</span><strong>{data.mode === "none" ? "No active plan" : data.mode}</strong></div>
      <div className="console-record"><span>Fixed capacity</span><strong>{formatBytes(data.fixedBytes)}</strong></div>
      <div className="console-record"><span>Balance</span><strong>{money(data.balanceMinor, data.currency)}</strong></div>
      <div className="console-record"><span>Monthly cap</span><strong>{money(data.monthlyCapMinor, data.currency)}</strong></div>
      {data.trialUntil && <p>Trial ends {new Date(data.trialUntil).toLocaleDateString()}</p>}
      {data.paidUntil && <p>Paid until {new Date(data.paidUntil).toLocaleDateString()}</p>}
      {!data.enabled && <p className="console-muted">Payments are currently unavailable.</p>}
      {data.enabled && data.mode !== "payg" && <BillingCheckout workspaceId={workspaceId} purpose="fixed" />}
      {data.enabled && data.mode !== "fixed" && <BillingCheckout workspaceId={workspaceId} purpose="topup" />}
    </section>
    <section className="console-record-section"><h2>Invoices</h2>
      {!data.invoices.length && <p className="console-muted">No invoices yet.</p>}
      {data.invoices.map((invoice) => <div className="console-record" key={invoice.periodStart}>
        <span>{new Date(invoice.periodStart).toLocaleDateString()}</span><strong>{money(invoice.amountMinor, invoice.currency)}</strong>
      </div>)}
    </section>
  </div>;
}
