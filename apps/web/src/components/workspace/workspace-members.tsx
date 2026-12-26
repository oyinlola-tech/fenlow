"use client";

import type { Member, Workspace } from "@fenlow/api-client";
import { api } from "../../lib/api-client";

export function WorkspaceMembers({
  members,
  workspace,
  busy,
  run,
  onMessage,
}: {
  members: Member[];
  workspace: Workspace;
  busy: boolean;
  run: (action: () => Promise<void>) => Promise<void>;
  onMessage: (message: string) => void;
}) {
  return (
    <div className="console-overview">
      <section className="console-record-section">
        <h2>Workspace members</h2>
        {members.map((member) => (
          <div className="console-record" key={member.id}>
            <div>
              <strong>{member.name}</strong>
              <p>{member.email}</p>
            </div>
            <span>{member.role}</span>
          </div>
        ))}
      </section>
      {(workspace.role === "owner" || workspace.role === "administrator") && (
        <form
          className="console-create-org"
          onSubmit={(event) => {
            event.preventDefault();
            const data = new FormData(event.currentTarget);
            void run(async () => {
              await api.inviteMember({
                id: workspace.id,
                inviteRequest: {
                  email: String(data.get("email")),
                  role: String(data.get("role")),
                },
              });
              onMessage("Invitation sent.");
            });
          }}
        >
          <h2>Invite a member</h2>
          <label>
            Email
            <input name="email" type="email" required />
          </label>
          <label>
            Role
            <select name="role">
              <option value="editor">Editor</option>
              <option value="contributor">Contributor</option>
              <option value="viewer">Viewer</option>
              <option value="administrator">Administrator</option>
            </select>
          </label>
          <button className="console-button" disabled={busy}>
            Send invitation
          </button>
        </form>
      )}
    </div>
  );
}
