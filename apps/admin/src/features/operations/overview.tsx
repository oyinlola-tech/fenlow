import { useEffect, useState } from "react";
import type { DefaultApi, PlatformOverview } from "@fenlow/admin-api-client";

export function Overview({ api }: { api: DefaultApi }) {
  const [data, setData] = useState<PlatformOverview | null>(null);
  const [error, setError] = useState("");
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let active = true;
    api
      .getPlatformOverview()
      .then((result) => {
        if (active) setData(result);
      })
      .catch(() => {
        if (active) setError("Overview unavailable.");
      });
    return () => {
      active = false;
    };
  }, [api, attempt]);

  return (
    <section>
      <p className="eyebrow">Platform</p>
      <h1>Platform overview</h1>
      {error && (
        <p role="alert">
          {error}{" "}
          <button
            className="secondary"
            onClick={() => {
              setError("");
              setAttempt(attempt + 1);
            }}
          >
            Retry
          </button>
        </p>
      )}
      {!data && !error && <p>Loading overview…</p>}
      {data && (
        <div className="metric-grid">
          <article>
            <span>Registered users</span>
            <strong>{data.registeredUsers.toLocaleString()}</strong>
          </article>
          <article>
            <span>Workspaces</span>
            <strong>{data.workspaces.toLocaleString()}</strong>
          </article>
        </div>
      )}
      <p className="muted">
        Storage, payment and worker health metrics are unavailable until their
        integrations are connected.
      </p>
    </section>
  );
}
