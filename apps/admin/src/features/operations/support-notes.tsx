import { useEffect, useState, type FormEvent } from "react";
import type { DefaultApi, StaffSupportNote } from "@fenlow/admin-api-client";
import { staffPermissions } from "../../shared/permissions";

export function SupportNotes({
  api,
  sessionId,
  permissions,
}: {
  api: DefaultApi;
  sessionId: string;
  permissions: string[];
}) {
  const [notes, setNotes] = useState<StaffSupportNote[]>([]);
  const [error, setError] = useState("");
  const canRead = permissions.includes(staffPermissions.supportRead);
  const canRespond = permissions.includes(staffPermissions.supportRespond);

  useEffect(() => {
    if (!canRead) return;
    let active = true;
    api
      .listSupportNotes({ id: sessionId })
      .then((result) => {
        if (active) setNotes(result);
      })
      .catch(() => {
        if (active) setError("Support notes unavailable.");
      });
    return () => {
      active = false;
    };
  }, [api, sessionId, canRead]);

  async function addNote(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const body = String(new FormData(form).get("body"));
    try {
      await api.addSupportNote({
        id: sessionId,
        staffSupportNoteRequest: { body },
      });
      form.reset();
      setError("");
      if (canRead) setNotes(await api.listSupportNotes({ id: sessionId }));
    } catch {
      setError("Could not save the support note.");
    }
  }

  if (!canRead && !canRespond) return null;

  return (
    <section className="panel">
      <h2>Internal support notes</h2>
      {error && <p role="alert">{error}</p>}
      {notes.map((note) => (
        <article key={note.id}>
          <p>{note.body}</p>
          <small>
            {note.operatorId} · {note.createdAt.toLocaleString()}
          </small>
        </article>
      ))}
      {canRespond && (
        <form className="admin-form" onSubmit={addNote}>
          <label>
            Internal note
            <textarea name="body" maxLength={2000} required />
          </label>
          <button>Add note</button>
        </form>
      )}
    </section>
  );
}
