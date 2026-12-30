import { useEffect, useState } from "react";
import type { DefaultApi, StaffAuditEvent } from "@fenlow/admin-api-client";

export function AuditLog({ api }: { api: DefaultApi }) {
  const [events, setEvents] = useState<StaffAuditEvent[] | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    api
      .listStaffAudit()
      .then((result) => {
        if (active) setEvents(result);
      })
      .catch(() => {
        if (active) setError("Audit log unavailable.");
      });
    return () => {
      active = false;
    };
  }, [api]);

  return (
    <section>
      <p className="eyebrow">Security</p>
      <h1>Audit logs</h1>
      {error && <p role="alert">{error}</p>}
      {!events && !error && <p>Loading audit events…</p>}
      <div className="result-list">
        {events?.map((event) => (
          <article key={event.id}>
            <strong>{event.action}</strong>
            <span>{event.reason}</span>
            <span>
              {event.actorId} · {event.target} ·{" "}
              {event.createdAt.toLocaleString()}
            </span>
          </article>
        ))}
      </div>
    </section>
  );
}
