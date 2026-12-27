import type { Member, Workspace } from "@fenlow/api-client";
import { WorkspaceMembers } from "./workspace-members";
import { LibraryContainers } from "./library-containers";
import { WorkspaceMessages } from "./workspace-messages";
import { MediaLibrary } from "./media-library";
import { WorkspaceHome, type WorkspaceSection } from "./workspace-home";
import { WorkspaceBilling } from "./workspace-billing";
import { ActivityHistory } from "./activity-history";
import { ShareManager } from "./share-manager";
import { UploadRequestManager } from "./upload-request-manager";

type Props = {
  current: Workspace;
  section: WorkspaceSection;
  notificationConversation?: string;
  members: Member[];
  busy: boolean;
  run: (action: () => Promise<void>) => Promise<void>;
  setMessage: (message: string) => void;
  setSection: (section: WorkspaceSection) => void;
};

export function WorkspaceSectionView({
  current,
  section,
  notificationConversation,
  members,
  busy,
  run,
  setMessage,
  setSection,
}: Props) {
  return (
    <>
      {section === "overview" ? (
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
          <ShareManager key={current.id} workspaceId={current.id} />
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
        <WorkspaceMembers
          members={members}
          workspace={current}
          busy={busy}
          run={run}
          onMessage={setMessage}
        />
      )}
    </>
  );
}
