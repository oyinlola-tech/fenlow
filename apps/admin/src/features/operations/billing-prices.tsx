import { staffFetch } from "../../shared/fenlow-fetch";
import { useCallback, useEffect, useState } from "react";
import { ProofForm } from "../../shared/proof-form";

type Price = { currency: string; rateMinorPerGb: number | null };

async function pricesRequest(
  token: string,
  body?: unknown,
): Promise<Price[] | undefined> {
  const base = import.meta.env.VITE_FENLOW_API_URL as string | undefined;
  if (!base) throw new Error("API unavailable");
  const response = await staffFetch(`${base}/v1/admin/billing-prices`, {
    method: body ? "POST" : "GET",
    headers: {
      Authorization: `Bearer ${token}`,
      ...(body ? { "Content-Type": "application/json" } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!response.ok) throw new Error("Price request failed");
  return response.status === 204 ? undefined : response.json();
}

export function BillingPrices({
  token,
  manage,
}: {
  token: string;
  manage: boolean;
}) {
  const [prices, setPrices] = useState<Price[] | null>(null);
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try {
      setPrices((await pricesRequest(token)) ?? []);
      setError("");
    } catch {
      setError("Could not load billing prices.");
    }
  }, [token]);
  useEffect(() => {
    void load();
  }, [load]);
  return (
    <section>
      <p className="eyebrow">Billing</p>
      <h1>Starter pricing</h1>
      <p>
        Rates apply to new billing agreements. Existing agreements retain their
        saved rates.
      </p>
      {error && (
        <p role="alert">
          {error} <button onClick={() => void load()}>Retry</button>
        </p>
      )}
      {!prices && !error && <p>Loading prices…</p>}
      {prices?.map((price) => (
        <article key={price.currency} className="admin-panel">
          <h2>{price.currency}</h2>
          <p>
            {price.rateMinorPerGb === null
              ? "Not configured"
              : new Intl.NumberFormat("en", {
                  style: "currency",
                  currency: price.currency,
                }).format(price.rateMinorPerGb / 100)}{" "}
            per GB
          </p>
          {manage && (
            <details>
              <summary>Change rate</summary>
              <ProofForm
                onConfirm={async (proof, data) => {
                  const rateMinorPerGb = Math.round(
                    Number(data.get("rate")) * 100,
                  );
                  if (
                    !Number.isSafeInteger(rateMinorPerGb) ||
                    rateMinorPerGb <= 0
                  )
                    throw new Error("Invalid rate");
                  await pricesRequest(token, {
                    currency: price.currency,
                    rateMinorPerGb,
                    proof,
                  });
                  await load();
                }}
              >
                <label>
                  Price per GB ({price.currency})
                  <input
                    name="rate"
                    type="number"
                    min="0.01"
                    max="10000000"
                    step="0.01"
                    defaultValue={
                      price.rateMinorPerGb === null
                        ? ""
                        : price.rateMinorPerGb / 100
                    }
                    required
                  />
                </label>
              </ProofForm>
            </details>
          )}
        </article>
      ))}
    </section>
  );
}
