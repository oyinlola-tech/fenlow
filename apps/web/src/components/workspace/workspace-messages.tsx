"use client";

import { useEffect, useRef, useState } from "react";
import type { ConversationSummary, Member } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { listConversations } from "../../lib/conversations.query";
import { ConversationView } from "./conversation-view";

export function WorkspaceMessages({
  workspaceId,
  initialConversation,
}: {
  workspaceId: string;
  initialConversation?: string;
}) {
  const [conversations, setConversations] = useState<ConversationSummary[]>([]);
  const [selected, setSelected] = useState(initialConversation ?? workspaceId);
  const [members, setMembers] = useState<Member[]>([]);
  const [search, setSearch] = useState("");
  const [creating, setCreating] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const refreshTimer = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    let active = true;
    const refresh = () =>
      listConversations(workspaceId)
        .then((rows) => {
          if (active) {
            setConversations(rows);
            setError("");
          }
        })
        .catch(() => {
          if (active) setError("Could not load conversations.");
        })
        .finally(() => {
          if (active) setLoading(false);
        });
    void refresh();
    return () => {
      active = false;
      if (refreshTimer.current) clearInterval(refreshTimer.current);
    };
  }, [workspaceId]);

  async function openCreate() {
    setCreating(true);
    setError("");
    try {
      setMembers(await api.listMembers({ id: workspaceId }));
    } catch {
      setError("Could not load workspace members.");
    }
  }

  return (
    <div className="chat-layout">
      <aside className="chat-sidebar">
        <div className="chat-sidebar-heading">
          <h2>Conversations</h2>
          <button className="console-button" onClick={() => void openCreate()}>
            New
          </button>
        </div>
        <input
          aria-label="Search conversations"
          placeholder="Search conversations"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
        {loading && <p role="status">Loading…</p>}
        {error && <p role="alert">{error}</p>}
        {conversations
          .filter((item) => item.name.toLowerCase().includes(search.toLowerCase()))
          .map((item) => (
            <button
              key={item.id}
              className={selected === item.id ? "chat-conversation is-active" : "chat-conversation"}
              onClick={() => setSelected(item.id)}
            >
              <span>{item.name}</span>
              {item.unread > 0 && <small>{item.unread}</small>}
            </button>
          ))}
        {creating && (
          <form
            className="chat-create"
            onSubmit={async (event) => {
              event.preventDefault();
              const data = new FormData(event.currentTarget);
              const participants = data.getAll("participants").map(String);
              const kind = String(data.get("kind")) as "direct" | "group";
              if (!participants.length || (kind === "direct" && participants.length !== 1)) {
                setError("Select one participant for a direct conversation.");
                return;
              }
              setBusy(true);
              try {
                const created = await api.createConversation({
                  id: workspaceId,
                  createConversationRequest: {
                    kind,
                    name: String(data.get("name") ?? ""),
                    participants,
                  },
                });
                setConversations((old) => [created, ...old]);
                setSelected(created.id);
                setCreating(false);
                setError("");
              } catch {
                setError("Could not create conversation.");
              } finally {
                setBusy(false);
              }
            }}
          >
            <label>
              Type
              <select name="kind">
                <option value="direct">Direct</option>
                <option value="group">Group</option>
              </select>
            </label>
            <label>
              Group name
              <input name="name" maxLength={120} />
            </label>
            <label>
              Participants
              <select name="participants" multiple required>
                {members.map((member) => (
                  <option key={member.id} value={member.id}>
                    {member.name}
                  </option>
                ))}
              </select>
            </label>
            <button className="console-button" disabled={busy}>
              Create
            </button>
            <button type="button" onClick={() => setCreating(false)}>
              Cancel
            </button>
          </form>
        )}
      </aside>
      <ConversationView
        key={selected}
        workspace={workspaceId}
        conversation={selected}
        title={conversations.find((item) => item.id === selected)?.name ?? "Workspace"}
      />
    </div>
  );
}
