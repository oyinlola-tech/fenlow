"use client";

import { useEffect, useState } from "react";
import { workspaceRequest } from "../../lib/workspace-http";
import { BillingCheckout } from "./billing-checkout";
import { UploadLimits } from "./upload-limits";
import { formatBytes } from "./workspace-home";
import { billingCountries } from "../../lib/billing-countries";

type Billing = {
  enabled: boolean;
  subscriptionAvailable: boolean;
  subscriptionStatus: string;
  mode: string;
  currency: string;
  billingCountry: string;
  fixedBytes: number;
  balanceMinor: number;
  rateMinorPerGb: number;
  fixedPriceMinor: number;
  monthlyCapMinor: number;
  paidUntil?: string;
  trialUntil?: string;
  invoices: { periodStart: string; amountMinor: number; currency: string }[];
  usageWarnings: { thresholdPercent: number; usedBytes: number; limitBytes: number }[];
};

export function WorkspaceBilling({ workspaceId, owner }: { workspaceId: string; owner: boolean }) {
  const [data, setData] = useState<Billing | null>(null);
  const [error, setError] = useState("");
  const [country, setCountry] = useState("");
  useEffect(() => {
    let active = true;
    setError("");
    setData(null);
    if (owner)
      workspaceRequest<Billing>(
        workspaceId,
        `billing${country ? "?country=" + encodeURIComponent(country) : ""}`,
      )
        .then((result) => {
          if (active) {
            setData(result);
            if (!country && result.billingCountry) setCountry(result.billingCountry);
          }
        })
        .catch((err: Error) => {
          if (active) setError(err.message);
        });
    return () => {
      active = false;
    };
  }, [workspaceId, owner, country]);
  const money = (amount: number, currency: string) =>
    new Intl.NumberFormat(undefined, { style: "currency", currency }).format(amount / 100);
  if (!owner) return <p>Billing information is available to the workspace owner.</p>;
  return (
    <div className="console-overview">
      <section className="console-record-section">
        <h2>Billing country</h2>
        <label>
          Country of billing
          <select
            value={country}
            disabled={Boolean(data?.billingCountry)}
            onChange={(event) => setCountry(event.target.value)}
          >
            <option value="">Select a country</option>
            {billingCountries("en").map(({ code, name }) => (
              <option key={code} value={code}>
                {name}
              </option>
            ))}
          </select>
        </label>
        <p className="console-muted">
          Nigeria is billed in naira. Other countries are billed in US dollars.
        </p>
      </section>
      {error && <p role="alert">{error}</p>}
      {!data && !error && <p role="status">Loading billing…</p>}
      {data && (
        <>
          {data.usageWarnings?.[0] && (
            <p role="status">
              Storage reached {data.usageWarnings[0].thresholdPercent}% of its limit during this
              billing month. At the time, {formatBytes(data.usageWarnings[0].usedBytes)} of{" "}
              {formatBytes(data.usageWarnings[0].limitBytes)} was used.
            </p>
          )}
          <section className="console-record-section">
            <h2>Billing overview</h2>
            {data.rateMinorPerGb > 0 && (
              <div className="console-record">
                <span>Starter rate per GB</span>
                <strong>{money(data.rateMinorPerGb, data.currency)}</strong>
              </div>
            )}
            <div className="console-record">
              <span>Mode</span>
              <strong>{data.mode === "none" ? "No active plan" : data.mode}</strong>
            </div>
            <div className="console-record">
              <span>Fixed capacity</span>
              <strong>{formatBytes(data.fixedBytes)}</strong>
            </div>
            <div className="console-record">
              <span>Balance</span>
              <strong>{money(data.balanceMinor, data.currency)}</strong>
            </div>
            <div className="console-record">
              <span>Monthly cap</span>
              <strong>{money(data.monthlyCapMinor, data.currency)}</strong>
            </div>
            {data.trialUntil && <p>Trial ends {new Date(data.trialUntil).toLocaleDateString()}</p>}
            {data.paidUntil && <p>Paid until {new Date(data.paidUntil).toLocaleDateString()}</p>}
            {!data.enabled && <p className="console-muted">Payments are currently unavailable.</p>}
            {data.subscriptionStatus &&
            ["pending", "active", "past_due"].includes(data.subscriptionStatus) ? (
              <>
                <p>Subscription status: {data.subscriptionStatus}</p>
                {data.subscriptionStatus === "pending" && (
                  <BillingCheckout
                    workspaceId={workspaceId}
                    purpose="subscription"
                    country={country}
                  />
                )}
                {data.subscriptionStatus !== "pending" && (
                  <BillingCheckout
                    workspaceId={workspaceId}
                    purpose="subscription_portal"
                    country={country}
                  />
                )}
              </>
            ) : (
              data.subscriptionAvailable &&
              data.mode !== "payg" && (
                <>
                  <p>
                    Auto-renewal charges {money(data.fixedPriceMinor, data.currency)} each month
                    until canceled. Manage or cancel in the billing portal.
                  </p>
                  <BillingCheckout
                    workspaceId={workspaceId}
                    purpose="subscription"
                    country={country}
                  />
                </>
              )
            )}
            {!["pending", "active", "past_due"].includes(data.subscriptionStatus) &&
              data.enabled &&
              data.mode !== "payg" && (
                <BillingCheckout workspaceId={workspaceId} purpose="fixed" country={country} />
              )}
            {!["pending", "active", "past_due"].includes(data.subscriptionStatus) &&
              data.enabled &&
              data.mode !== "fixed" && (
                <BillingCheckout workspaceId={workspaceId} purpose="topup" country={country} />
              )}
          </section>
          <UploadLimits workspaceId={workspaceId} />
          <section className="console-record-section">
            <h2>Invoices</h2>
            {!data.invoices.length && <p className="console-muted">No invoices yet.</p>}
            {data.invoices.map((invoice) => (
              <div className="console-record" key={invoice.periodStart}>
                <span>{new Date(invoice.periodStart).toLocaleDateString()}</span>
                <strong>{money(invoice.amountMinor, invoice.currency)}</strong>
              </div>
            ))}
          </section>
        </>
      )}
    </div>
  );
}
