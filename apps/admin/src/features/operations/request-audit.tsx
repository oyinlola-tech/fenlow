import { useState } from "react";
import { staffFetch } from "../../shared/fenlow-fetch";

type RequestRecord = {
  id: string;
  source: string | null;
  method: string;
  route: string;
  actor_id: string | null;
  workspace_id: string | null;
  app_version: string;
  platform: string;
  origin: string;
  hostname: string;
  started_at: string;
  status: number | null;
  duration_ms: number | null;
  decision: string;
  challenge_action: string;
  challenge_outcome: string;
  auth_outcome: string;
};

export function RequestAudit({
  token,
  identifiers,
}: {
  token: string;
  identifiers: boolean;
}) {
  const [records, setRecords] = useState<RequestRecord[] | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const sourceCounts = (records ?? []).reduce<Record<string, number>>(
    (counts, record) => {
      const source = record.source ?? "unclassified";
      counts[source] = (counts[source] ?? 0) + 1;
      return counts;
    },
    {},
  );
  const failedChallenges = (records ?? []).filter(
    (record) => record.challenge_outcome === "failed",
  ).length;
  async function load(data: FormData) {
    setBusy(true);
    setError("");
    try {
      const base = import.meta.env.VITE_FENLOW_API_URL as string | undefined;
      if (!base) throw new Error();
      const params: Record<string, string> = {};
      data.forEach((value, key) => {
        if (typeof value !== "string" || !value) return;
        params[key] =
          key === "from" || key === "until"
            ? new Date(value).toISOString()
            : value;
      });
      const response = await staffFetch(`${base}/v1/admin/requests/search`, {
        method: "POST",
        headers: {
          Authorization: `Bearer ${token}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify(params),
      });
      if (!response.ok) throw new Error();
      setRecords(await response.json());
    } catch {
      setError("Could not load request records.");
    } finally {
      setBusy(false);
    }
  }
  return (
    <section>
      <p className="eyebrow">Security</p>
      <h1>Request activity</h1>
      <p>
        Inspect the most recent matching requests. Client source is a claim and
        may be independently verified.
      </p>
      <form
        onSubmit={(event) => {
          event.preventDefault();
          void load(new FormData(event.currentTarget));
        }}
      >
        <label>
          Source
          <select name="source" defaultValue="">
            <option value="">All sources</option>
            {[
              "web",
              "mobile",
              "desktop",
              "admin_desktop",
              "public_client",
              "internal_service",
            ].map((source) => (
              <option key={source} value={source}>
                {source}
              </option>
            ))}
          </select>
        </label>
        {[
          ["from", "From", "datetime-local"],
          ["until", "Until", "datetime-local"],
          ["actor", "User ID", "text"],
          ["workspace", "Workspace ID", "text"],
          ["route", "Route pattern", "text"],
          ["status", "HTTP status", "number"],
          ["decision", "Security decision", "text"],
          ["version", "App version", "text"],
          ["id", "Request ID", "text"],
        ].map(([name, label, type]) => (
          <label key={name}>
            {label}
            <input name={name} type={type} />
          </label>
        ))}
        {identifiers && (
          <>
            <label>
              IP address
              <input name="ip" autoComplete="off" />
            </label>
            <label>
              Installation ID
              <input name="installation" autoComplete="off" />
            </label>
          </>
        )}
        <button disabled={busy}>{busy ? "Loading…" : "Search requests"}</button>
      </form>
      {error && <p role="alert">{error}</p>}
      {records && records.length > 0 && (
        <div className="admin-panel">
          <h2>Returned requests</h2>
          <p>Counts cover the latest matching results, up to 100 requests.</p>
          <ul>
            {Object.entries(sourceCounts).map(([source, count]) => (
              <li key={source}>
                {source} · {count}
              </li>
            ))}
          </ul>
          <p>Failed challenges · {failedChallenges}</p>
        </div>
      )}
      {records?.length === 0 && <p>No matching requests.</p>}
      {records?.map((record) => (
        <details className="admin-panel" key={record.id}>
          <summary>
            {record.started_at} · {record.source ?? "unclassified"} ·{" "}
            {record.method} {record.route} · {record.status ?? "pending"}
          </summary>
          <dl>
            {Object.entries(record).map(([key, value]) => (
              <div key={key}>
                <dt>{key}</dt>
                <dd>{String(value ?? "—")}</dd>
              </div>
            ))}
          </dl>
        </details>
      ))}
    </section>
  );
}
