"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { ResponseError, type Member, type Workspace } from "@fenlow/api-client";
import { api } from "../../lib/api-client";
import { Logo } from "../logo";
import { WorkspaceAuthForm } from "./workspace-auth-form";
import { removeBrowserPush } from "../../lib/notification-settings";
import { AuthHeader } from "./auth-page";
import { LibraryContainers } from "./library-containers";
import { NotificationInbox } from "./notification-inbox";
import { WorkspaceMessages } from "./workspace-messages";
import { MediaLibrary } from "./media-library";
import { ThemeSelect } from "../theme/theme-provider";
import { WorkspaceHome, type WorkspaceSection } from "./workspace-home";
import { WorkspaceNavigation, sectionTitles } from "./workspace-navigation";
import { WorkspaceBilling } from "./workspace-billing";
import { ActivityHistory } from "./activity-history";
import { ShareManager } from "./share-manager";
import { UploadRequestManager } from "./upload-request-manager";
import type { MediaFile } from "@fenlow/api-client";

type Mode = "login" | "register";

export function WorkspaceApp({
  initialMode = "login",
  authOnly = false,
}: {
  initialMode?: Mode;
  authOnly?: boolean;
}) {
  const [workspaces, setWorkspaces] = useState<Workspace[] | null>(null);
  const [selected, setSelected] = useState("");
  const mode = initialMode;
  const [members, setMembers] = useState<Member[]>([]);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(!authOnly);
  const [notificationConversation, setNotificationConversation] = useState<string | undefined>();
  const [section, setSection] = useState<WorkspaceSection>("overview");
  const [collapsed, setCollapsed] = useState(false);
  const [deliveryFiles, setDeliveryFiles] = useState<MediaFile[]>([]);
  const [deliveryError, setDeliveryError] = useState("");
  const current = workspaces?.find((item) => item.id === selected);

  async function refresh() {
    const list = await api.listWorkspaces();
    setWorkspaces(list);
    setSelected((previous) =>
      list.some((item) => item.id === previous) ? previous : (list[0]?.id ?? ""),
    );
  }

  useEffect(() => {
    if (authOnly) return;
    api
      .listWorkspaces()
      .then((list) => {
        setWorkspaces(list);
        setSelected(list[0]?.id ?? "");
      })
      .catch((error: unknown) => {
        if (error instanceof ResponseError && error.response.status === 401) setWorkspaces(null);
        else setMessage("Could not connect to Fenlow. Check the API connection.");
      })
      .finally(() => setLoading(false));
  }, [authOnly]);

  useEffect(() => {
    if (section !== "members" || !selected) return;
    let active = true;
    api
      .listMembers({ id: selected })
      .then((list) => {
        if (active) setMembers(list);
      })
      .catch(() => {
        if (active) setMessage("Could not load workspace members.");
      });
    return () => {
      active = false;
    };
  }, [section, selected]);

  useEffect(() => {
    if (section !== "deliveries" || !selected) return;
    let active = true;
    setDeliveryFiles([]);
    setDeliveryError("");
    api
      .listMedia({ id: selected })
      .then((files) => {
        if (active) setDeliveryFiles(files);
      })
      .catch(() => {
        if (active) setDeliveryError("Could not load delivery files.");
      });
    return () => {
      active = false;
    };
  }, [section, selected]);

  async function run(action: () => Promise<void>) {
    setBusy(true);
    setMessage("");
    try {
      await action();
    } catch (error) {
      let detail = error instanceof Error ? error.message : "Could not complete the request.";
      if (error instanceof ResponseError) {
        try {
          const body = await error.response.json();
          detail = body.error ?? detail;
        } catch {}
      }
      setMessage(detail);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className={workspaces === null ? "console-shell auth-page" : "console-shell"}>
      {workspaces === null ? (
        <AuthHeader />
      ) : (
        <header className="console-header">
          <Link href="/" aria-label="Fenlow home">
            <Logo />
          </Link>
          <div className="console-account">
            {current && (
              <NotificationInbox
                key={current.id}
                workspace={current.id}
                onOpen={(conversation) => {
                  setNotificationConversation(conversation);
                  setSection("messages");
                }}
              />
            )}
            <ThemeSelect />
            <Link className="console-button" href="/account-security">
              Account security
            </Link>
            {workspaces !== null && (
              <button
                className="console-button"
                onClick={() =>
                  run(async () => {
                    await removeBrowserPush().catch(() => undefined);
                    await api.logout();
                    setWorkspaces(null);
                    setSection("overview");
                  })
                }
              >
                Sign out
              </button>
            )}
          </div>
        </header>
      )}
      {loading ? (
        <div className="console-state">Loading workspace…</div>
      ) : workspaces === null ? (
        <WorkspaceAuthForm
          mode={mode}
          authOnly={authOnly}
          busy={busy}
          message={message}
          run={run}
          refresh={refresh}
        />
      ) : (
        <div className={`console-layout workspace-layout ${collapsed ? "is-collapsed" : ""}`}>
          <WorkspaceNavigation
            section={section}
            onNavigate={(next) => {
              setSection(next);
              setMessage("");
            }}
            collapsed={collapsed}
            onCollapse={() => setCollapsed(!collapsed)}
            enabled={!!current}
          />
          <main className="console-main">
            <header className="console-page-heading">
              <div>
                <p className="console-kicker">Fenlow workspace</p>
                <h1>{sectionTitles[section]}</h1>
              </div>
              {workspaces.length > 0 && (
                <label className="console-org-picker">
                  Workspace
                  <select value={selected} onChange={(event) => setSelected(event.target.value)}>
                    {workspaces.map((item) => (
                      <option key={item.id} value={item.id}>
                        {item.name}
                      </option>
                    ))}
                  </select>
                </label>
              )}
            </header>
            {message && <p role="status">{message}</p>}
            {!current ? (
              <form
                className="console-create-org"
                onSubmit={(event) => {
                  event.preventDefault();
                  const name = String(new FormData(event.currentTarget).get("name"));
                  void run(async () => {
                    await api.createWorkspace({ workspaceRequest: { name } });
                    await refresh();
                  });
                }}
              >
                <h2>Create your workspace</h2>
                <p>Start a shared 2 GB trial for up to five members.</p>
                <label>
                  Workspace name
                  <input name="name" required minLength={2} maxLength={120} />
                </label>
                <button className="console-button" disabled={busy}>
                  Create workspace
                </button>
              </form>
            ) : section === "overview" ? (
              <WorkspaceHome
                key={current.id}
                workspaceId={current.id}
                name={current.name}
                onNavigate={setSection}
              />
            ) : section === "media" ? (
              <MediaLibrary
                key={current.id}
                workspaceId={current.id}
                canUpload={current.role !== "viewer"}
              />
            ) : section === "deliveries" ? (
              <div className="console-overview">
                {deliveryError && <p role="alert">{deliveryError}</p>}
                <ShareManager key={current.id} workspaceId={current.id} files={deliveryFiles} />
              </div>
            ) : section === "requests" ? (
              <UploadRequestManager key={current.id} workspaceId={current.id} />
            ) : section === "activity" ? (
              <ActivityHistory key={current.id} workspaceId={current.id} />
            ) : section === "billing" ? (
              <WorkspaceBilling
                key={current.id}
                workspaceId={current.id}
                owner={current.role === "owner"}
              />
            ) : section === "messages" ? (
              <WorkspaceMessages
                key={current.id + (notificationConversation ?? "")}
                workspaceId={current.id}
                initialConversation={notificationConversation}
              />
            ) : section === "folders" || section === "collections" ? (
              <LibraryContainers
                key={current.id + section}
                initialKind={section === "folders" ? "folder" : "collection"}
                workspaceId={current.id}
                canManage={["owner", "administrator", "editor"].includes(current.role)}
              />
            ) : (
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
                {(current.role === "owner" || current.role === "administrator") && (
                  <form
                    className="console-create-org"
                    onSubmit={(event) => {
                      event.preventDefault();
                      const data = new FormData(event.currentTarget);
                      void run(async () => {
                        await api.inviteMember({
                          id: current.id,
                          inviteRequest: {
                            email: String(data.get("email")),
                            role: String(data.get("role")),
                          },
                        });
                        setMessage("Invitation sent.");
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
            )}
          </main>
        </div>
      )}
    </div>
  );
}
