import { useEffect, useState } from "react";
import type {
  DefaultApi,
  SystemHealth as Health,
} from "@fenlow/admin-api-client";

export function SystemHealth({ api }: { api: DefaultApi }) {
  const [health, setHealth] = useState<Health | null>(null);
  const [error, setError] = useState("");
  const [refresh, setRefresh] = useState(0);

  useEffect(() => {
    let active = true;
    api
      .getSystemHealth()
      .then((result) => {
        if (active) setHealth(result);
      })
      .catch(() => {
        if (active) setError("System health unavailable.");
      });
    return () => {
      active = false;
    };
  }, [api, refresh]);

  return (
    <section>
      <p className="eyebrow">Operations</p>
      <h1>System health</h1>
      {error && <p role="alert">{error}</p>}
      {!health && !error && <p>Loading health…</p>}
      {health && (
        <div className="metric-grid">
          <article>
            <span>Redis connection</span>
            <strong>
              {health.redisConnected ? "Connected" : "Unavailable"}
            </strong>
          </article>
          <article>
            <span>Available jobs</span>
            <strong>{health.available}</strong>
          </article>
          <article>
            <span>Running jobs</span>
            <strong>{health.running}</strong>
          </article>
          <article>
            <span>Retryable jobs</span>
            <strong>{health.retryable}</strong>
          </article>
          <article>
            <span>Discarded jobs</span>
            <strong>{health.discarded}</strong>
          </article>
        </div>
      )}
      <button
        className="secondary"
        onClick={() => {
          setError("");
          setHealth(null);
          setRefresh(refresh + 1);
        }}
      >
        Refresh
      </button>
    </section>
  );
}
