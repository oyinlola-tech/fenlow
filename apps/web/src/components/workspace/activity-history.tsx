"use client";

import { useEffect, useState } from "react";
import { workspaceRequest } from "../../lib/workspace-http";

type Event = {
  id: string;
  action: string;
  actor?: string;
  actorType?: string;
  target: string;
  targetType: string;
  outcome: string;
  device?: string;
  session?: string;
  requestedBytes?: number;
  createdAt: string;
  correlation: string;
};
type Page = { events: Event[]; next?: string };

function eventName(action: string) {
  return action.replaceAll(".", " ").replace(/^./, (letter) => letter.toUpperCase());
}

function queryString(filters: URLSearchParams, cursor?: string) {
  const query = new URLSearchParams(filters);
  if (cursor) query.set("cursor", cursor);
  return query.toString() ? `?${query}` : "";
}

function csvCell(value: unknown) {
  const text = String(value ?? "");
  const safe = /^[\s]*[=+\-@]/.test(text) ? "'" + text : text;
  return '"' + safe.replaceAll('"', '""') + '"';
}

export function ActivityHistory({
  workspaceId,
  initialTarget = "",
}: {
  workspaceId: string;
  initialTarget?: string;
}) {
  const [family, setFamily] = useState<"activity" | "client-access">("activity");
  const [filters, setFilters] = useState(() => {
    const params = new URLSearchParams();
    if (initialTarget) params.set("target", initialTarget);
    return params;
  });
  const [events, setEvents] = useState<Event[]>([]);
  const [next, setNext] = useState<string>();
  const [selected, setSelected] = useState<Event | null>(null);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setEvents([]);
    setNext(undefined);
    setSelected(null);
    setMessage("");
    workspaceRequest<Page>(workspaceId, family + queryString(filters))
      .then((page) => {
        if (active) {
          setEvents(page.events);
          setNext(page.next);
        }
      })
      .catch((error: Error) => {
        if (active) setMessage(error.message);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [workspaceId, family, filters]);

  async function more() {
    if (!next) return;
    setLoading(true);
    setMessage("");
    try {
      const page = await workspaceRequest<Page>(workspaceId, family + queryString(filters, next));
      setEvents((old) => [...old, ...page.events]);
      setNext(page.next);
    } catch (error) {
      setMessage((error as Error).message);
    } finally {
      setLoading(false);
    }
  }

  async function exportCsv() {
    setLoading(true);
    setMessage("");
    try {
      const rows: Event[] = [];
      let cursor: string | undefined;
      do {
        const page: Page = await workspaceRequest<Page>(
          workspaceId,
          family + queryString(filters, cursor),
        );
        rows.push(...page.events);
        cursor = page.next;
        if (cursor && rows.length >= 1000)
          throw new Error("More than 1,000 records match. Narrow the filters before exporting.");
      } while (cursor);
      await workspaceRequest<void>(workspaceId, "activity/export", "POST");
      const content = [
        ["Event ID", "Action", "Actor", "Target", "Outcome", "Device", "Session", "UTC timestamp"],
        ...rows.map((row) => [
          row.id,
          row.action,
          row.actor,
          row.target,
          row.outcome,
          row.device,
          row.session,
          row.createdAt,
        ]),
      ]
        .map((row) => row.map(csvCell).join(","))
        .join("\r\n");
      const url = URL.createObjectURL(new Blob([content], { type: "text/csv;charset=utf-8" }));
      const link = document.createElement("a");
      link.href = url;
      link.download = `fenlow-${family}.csv`;
      link.click();
      URL.revokeObjectURL(url);
      setMessage("CSV export prepared.");
    } catch (error) {
      setMessage((error as Error).message);
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="console-record-section activity-history">
      <div className="console-section-heading">
        <h2>Activity history</h2>
        <button className="console-button" disabled={loading} onClick={() => void exportCsv()}>
          Export CSV
        </button>
      </div>
      <div className="activity-tabs">
        {(["activity", "client-access"] as const).map((item) => (
          <button
            key={item}
            type="button"
            aria-pressed={family === item}
            onClick={() => {
              setFamily(item);
              setFilters(new URLSearchParams());
            }}
          >
            {item === "activity" ? "Workspace activity" : "Client access"}
          </button>
        ))}
      </div>
      <form
        className="activity-filters"
        key={family + initialTarget}
        onSubmit={(event) => {
          event.preventDefault();
          const data = new FormData(event.currentTarget);
          const params = new URLSearchParams();
          for (const [key, value] of data.entries())
            if (String(value).trim()) params.set(key, String(value).trim());
          setFilters(params);
        }}
      >
        {family === "activity" ? (
          <>
            <label>
              Action
              <input name="action" placeholder="e.g. share.created" />
            </label>
            <label>
              Target ID
              <input name="target" defaultValue={initialTarget} placeholder="UUID" />
            </label>
          </>
        ) : (
          <>
            <label>
              Delivery ID
              <input name="share" placeholder="UUID" />
            </label>
            <label>
              File ID
              <input name="file" placeholder="UUID" />
            </label>
          </>
        )}
        <button className="console-button">Apply filters</button>
      </form>
      {loading && <p role="status">Loading activity…</p>}
      {message && <p role="status">{message}</p>}
      {!loading && !events.length && !message && (
        <p className="console-muted">No matching events.</p>
      )}
      <div className="activity-records">
        {events.map((event) => (
          <button key={event.id} type="button" onClick={() => setSelected(event)}>
            <span>
              <strong>{eventName(event.action)}</strong>
              <small>
                {event.targetType} · {event.target}
              </small>
            </span>
            <span>
              {new Date(event.createdAt).toLocaleString()}
              <small>{event.outcome}</small>
            </span>
          </button>
        ))}
      </div>
      {next && (
        <button className="console-button" disabled={loading} onClick={() => void more()}>
          Load more
        </button>
      )}
      {selected && (
        <aside className="activity-detail" aria-label="Event details">
          <div className="console-section-heading">
            <h3>{eventName(selected.action)}</h3>
            <button onClick={() => setSelected(null)}>Close</button>
          </div>
          <dl>
            {Object.entries(selected).map(([key, value]) => (
              <div key={key}>
                <dt>{key}</dt>
                <dd>{String(value)}</dd>
              </div>
            ))}
          </dl>
        </aside>
      )}
    </section>
  );
}
