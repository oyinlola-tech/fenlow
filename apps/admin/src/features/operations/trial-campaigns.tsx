import { staffFetch } from "../../shared/fenlow-fetch";
import { useCallback, useEffect, useState } from "react";
import { ProofForm } from "../../shared/proof-form";

type Award = {
  id: string;
  email: string;
  name: string;
  status: string;
  expires_at: string | null;
  selected_at: string;
};
type Event = {
  id: string;
  outcome: string;
  reason: string;
  created_at: string;
  user_id: string | null;
};
type Signal = {
  id: string;
  email: string;
  excluded: boolean;
  reason: string | null;
};
type Campaign = {
  id: string;
  starts_at: string;
  closes_at: string;
  status: string;
  max_winners: number;
  registered_count: number;
  eligible_count: number;
  winner_count: number;
  remaining_slots: number;
  awards: Award[];
  events: Event[];
  review_signals: Signal[];
};

async function request(
  token: string,
  path = "",
  body?: unknown,
  review = false,
) {
  const base = import.meta.env.VITE_FENLOW_API_URL as string | undefined;
  if (!base) throw new Error("API unavailable");
  const response = await staffFetch(
    `${base}/v1/admin/${review ? "signup-reviews" : "trial-campaigns"}${path}`,
    {
      method: body ? "POST" : "GET",
      headers: {
        Authorization: `Bearer ${token}`,
        ...(body ? { "Content-Type": "application/json" } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    },
  );
  if (!response.ok) throw new Error("Request failed");
  return response.status === 204 ? undefined : response.json();
}

export function TrialCampaigns({
  token,
  manage,
}: {
  token: string;
  manage: boolean;
}) {
  const [campaigns, setCampaigns] = useState<Campaign[] | null>(null);
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try {
      setCampaigns(await request(token));
      setError("");
    } catch {
      setError("Could not load campaigns.");
    }
  }, [token]);
  useEffect(() => {
    void load();
  }, [load]);
  return (
    <section>
      <p className="eyebrow">Promotions</p>
      <h1>Trial campaigns</h1>
      {error && (
        <p role="alert">
          {error} <button onClick={() => void load()}>Retry</button>
        </p>
      )}
      {!campaigns && !error && <p>Loading campaigns…</p>}
      {campaigns?.length === 0 && <p>No campaigns yet.</p>}
      {campaigns?.map((campaign) => (
        <article className="admin-panel" key={campaign.id}>
          <h2>{campaign.status} campaign</h2>
          <p>
            {new Date(campaign.starts_at).toLocaleString()} –{" "}
            {new Date(campaign.closes_at).toLocaleString()}
          </p>
          <p>
            {campaign.registered_count} registered · {campaign.eligible_count}{" "}
            eligible · {campaign.winner_count} winners ·{" "}
            {campaign.remaining_slots} slots remaining
          </p>
          {campaign.awards.map((award) => (
            <div key={award.id}>
              <p>
                {award.name} · {award.email} · {award.status} · Selected{" "}
                {new Date(award.selected_at).toLocaleString()} ·{" "}
                {award.expires_at
                  ? new Date(award.expires_at).toLocaleString()
                  : "No expiry assigned"}
              </p>
              {manage && award.status !== "disqualified" && (
                <details>
                  <summary>Disqualify and select replacement</summary>
                  <ProofForm
                    onConfirm={async (proof) => {
                      await request(token, `/${award.id}/disqualify`, {
                        proof,
                      });
                      await load();
                    }}
                  />
                </details>
              )}
            </div>
          ))}
          {campaign.review_signals.length > 0 && (
            <details>
              <summary>Similar-address review signals (up to 100)</summary>
              <p>
                These signals do not establish abuse. Exclude only after
                confirming an eligibility violation.
              </p>
              {campaign.review_signals.map((signal) => (
                <div key={signal.id}>
                  <p>
                    {signal.email} ·{" "}
                    {signal.excluded ? "Excluded" : "Not excluded"} ·{" "}
                    {signal.reason}
                  </p>
                  {manage && (
                    <ProofForm
                      onConfirm={async (proof) => {
                        await request(
                          token,
                          `/${signal.id}`,
                          { excluded: !signal.excluded, proof },
                          true,
                        );
                        await load();
                      }}
                    >
                      <p>
                        {signal.excluded
                          ? "Restore eligibility"
                          : "Confirm ineligibility and exclude"}
                      </p>
                    </ProofForm>
                  )}
                </div>
              ))}
            </details>
          )}
          {campaign.events.map((event) => (
            <p key={event.id}>
              {event.outcome} · {new Date(event.created_at).toLocaleString()} ·{" "}
              {event.reason}
            </p>
          ))}
          {manage && campaign.status === "open" && (
            <details>
              <summary>Close campaign early</summary>
              <ProofForm
                onConfirm={async (proof) => {
                  await request(token, `/${campaign.id}/close`, { proof });
                  await load();
                }}
              />
            </details>
          )}
        </article>
      ))}
      {manage && (
        <details>
          <summary>Create campaign</summary>
          <ProofForm
            onConfirm={async (proof, data) => {
              await request(token, "", {
                start: new Date(String(data.get("start"))).toISOString(),
                end: new Date(String(data.get("end"))).toISOString(),
                max: Number(data.get("max")),
                proof,
              });
              await load();
            }}
          >
            <label>
              Start
              <input name="start" type="datetime-local" required />
            </label>
            <label>
              Close
              <input name="end" type="datetime-local" required />
            </label>
            <label>
              Maximum winners
              <input
                name="max"
                type="number"
                min="1"
                max="5"
                defaultValue="5"
                required
              />
            </label>
          </ProofForm>
        </details>
      )}
    </section>
  );
}
