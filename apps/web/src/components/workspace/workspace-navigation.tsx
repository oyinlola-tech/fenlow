import { Icon } from "../icon";
import type { WorkspaceSection } from "./workspace-home";

const entries: { section: WorkspaceSection; label: string; icon: string }[] = [
  { section: "overview", label: "Overview", icon: "layout" },
  { section: "media", label: "Media", icon: "images" },
  { section: "folders", label: "Folders", icon: "folder" },
  { section: "collections", label: "Collections", icon: "layers" },
  { section: "messages", label: "Messages", icon: "message" },
  { section: "deliveries", label: "Client deliveries", icon: "download" },
  { section: "requests", label: "Upload requests", icon: "scan" },
  { section: "activity", label: "Activity", icon: "scroll" },
  { section: "members", label: "Team", icon: "users" },
  { section: "billing", label: "Storage & billing", icon: "receipt" },
];

export function WorkspaceNavigation({
  section,
  onNavigate,
  collapsed,
  onCollapse,
  enabled,
}: {
  section: WorkspaceSection;
  onNavigate: (section: WorkspaceSection) => void;
  collapsed: boolean;
  onCollapse: () => void;
  enabled: boolean;
}) {
  return (
    <nav className="console-sidebar workspace-nav" aria-label="Workspace">
      <button
        className="workspace-collapse"
        onClick={onCollapse}
        aria-label={collapsed ? "Expand navigation" : "Collapse navigation"}
        aria-expanded={!collapsed}
      >
        <Icon name="menu" size={19} />
        {!collapsed && "Workspace"}
      </button>
      {entries.map((item) => (
        <button
          key={item.section}
          className={section === item.section ? "console-nav is-active" : "console-nav"}
          aria-current={section === item.section ? "page" : undefined}
          aria-label={item.label}
          title={collapsed ? item.label : undefined}
          disabled={!enabled}
          onClick={() => onNavigate(item.section)}
        >
          <Icon name={item.icon} size={18} />
          {!collapsed && <span>{item.label}</span>}
        </button>
      ))}
    </nav>
  );
}

export const sectionTitles: Record<WorkspaceSection, string> = {
  overview: "Workspace overview",
  media: "Media library",
  folders: "Folders",
  collections: "Collections",
  messages: "Messages",
  deliveries: "Client deliveries",
  requests: "Upload requests",
  activity: "Activity",
  members: "Team",
  billing: "Storage & billing",
  settings: "Settings",
};
